package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestCheckStagesVerifiedReleaseAndThrottlesFailures(t *testing.T) {
	const installed = "v1.9.0"
	const latest = "v1.10.0"
	const target = "windows-amd64.zip"
	const binary = "chronova.exe"
	archiveName := "chronova-" + latest + "-" + target
	archive := zipRelease(t, strings.TrimSuffix(archiveName, ".zip")+"/"+binary)
	manifest := []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(archive), archiveName))

	for _, tc := range []struct {
		name   string
		body   []byte
		status int
		want   bool
	}{
		{"verified archive", archive, http.StatusOK, true},
		{"checksum mismatch", []byte("corrupted"), http.StatusOK, false},
		{"unavailable archive", nil, http.StatusNotFound, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "current"), installed+"\n")
			writeFile(t, filepath.Join(root, "versions", installed, binary), "current binary")

			var requests int
			client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				requests++
				switch req.URL.Path {
				case "/latest/download/SHA256SUMS":
					return response(http.StatusOK, manifest), nil
				case "/download/" + latest + "/" + archiveName:
					return response(tc.status, tc.body), nil
				default:
					t.Fatalf("unexpected request: %s", req.URL)
					return nil, nil
				}
			})}
			checkAt := func(now time.Time) (bool, error) {
				return check(context.Background(), client, "https://example.test", root, installed, target, binary, now)
			}
			now := time.Now()
			ready, err := checkAt(now)
			if ready != tc.want || (err == nil) != tc.want {
				t.Fatalf("ready = %v, err = %v, want ready = %v", ready, err, tc.want)
			}
			assertFile(t, filepath.Join(root, "versions", installed, binary), "current binary")
			if tc.want {
				if got := currentVersion(root); got != latest {
					t.Fatalf("current version = %q, want %s", got, latest)
				}
				assertFile(t, filepath.Join(root, "versions", latest, binary), "new binary")
				assertFile(t, filepath.Join(root, "versions", latest, archiveName), string(archive))
				return
			}
			if got := currentVersion(root); got != installed {
				t.Fatalf("failure changed current version to %s", got)
			}
			if ready, err := checkAt(now.Add(23 * time.Hour)); ready || err != nil || requests != 2 {
				t.Fatalf("failed attempt was not throttled: ready = %v, err = %v, requests = %d", ready, err, requests)
			}
			if ready, err := checkAt(now.Add(24 * time.Hour)); ready || err == nil || requests != 4 {
				t.Fatalf("check was not retried after 24 hours: ready = %v, err = %v, requests = %d", ready, err, requests)
			}
		})
	}
}

func TestCheckSkipsSameAndOlderReleases(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "current"), "v2.0.0\n")

	for index, release := range []string{"v1.10.0", "v2.0.0"} {
		requests := 0
		client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			requests++
			if req.URL.Path != "/latest/download/SHA256SUMS" {
				t.Fatalf("requested archive for %s", release)
			}
			return response(http.StatusOK, fmt.Appendf(nil, "%064d  chronova-%s-linux-amd64.tar.gz\n", 0, release)), nil
		})}
		now := time.Now().Add(time.Duration(index) * checkInterval)
		ready, err := check(t.Context(), client, "https://example.test", root, "v2.0.0", "linux-amd64.tar.gz", "chronova", now)
		if ready || err != nil || requests != 1 || currentVersion(root) != "v2.0.0" {
			t.Fatalf("check for %s: ready = %v, err = %v, requests = %d", release, ready, err, requests)
		}
	}
}

func zipRelease(t *testing.T, member string) []byte {
	t.Helper()
	var data bytes.Buffer
	z := zip.NewWriter(&data)
	f, err := z.Create(member)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(f, "new binary"); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func response(status int, body []byte) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(body))}
}

func writeFile(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if string(data) != want || err != nil {
		t.Fatalf("read %s: content did not match, err = %v", path, err)
	}
}
