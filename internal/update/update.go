// Package update checks and stages stable releases for installer-managed copies.
package update

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const releaseURL = "https://github.com/crisbraatz/chronova/releases"

const (
	checkInterval   = 24 * time.Hour
	maxManifestSize = 64 << 10
	maxArchiveSize  = 64 << 20
	maxBinarySize   = 64 << 20
)

var stableVersion = regexp.MustCompile(`^v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})$`)

type release struct {
	version, archive, checksum string
}

// Check stages a newer release in the managed installation, if one is available.
func Check(ctx context.Context, version string) (bool, error) {
	if !stableVersion.MatchString(version) {
		return false, nil
	}
	target, binary, ok := releaseTarget(runtime.GOOS, runtime.GOARCH)
	if !ok {
		return false, nil
	}

	var root string
	if runtime.GOOS == "windows" {
		if localAppData := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(localAppData) {
			root = filepath.Join(localAppData, "Chronova")
		}
	} else if home, err := os.UserHomeDir(); err == nil && filepath.IsAbs(home) {
		root = filepath.Join(home, ".chronova")
	}
	if root == "" || currentVersion(root) != version {
		return false, nil
	}
	executable, err := os.Executable()
	if err != nil {
		return false, err
	}
	running, err := os.Stat(executable)
	if err != nil {
		return false, err
	}
	managed, err := os.Stat(filepath.Join(root, "versions", version, binary))
	if err != nil || !os.SameFile(running, managed) {
		return false, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	client := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) >= 10 {
			return errors.New("invalid release download redirect")
		}
		return nil
	}}
	return check(ctx, client, releaseURL, root, version, target, binary, time.Now())
}

func releaseTarget(goos, arch string) (target, binary string, ok bool) {
	switch goos + "/" + arch {
	case "darwin/arm64", "darwin/amd64", "linux/amd64":
		return goos + "-" + arch + ".tar.gz", "chronova", true
	case "windows/amd64":
		return goos + "-" + arch + ".zip", "chronova.exe", true
	}
	return "", "", false
}

func check(ctx context.Context, client *http.Client, baseURL, root, version, target, binary string, now time.Time) (bool, error) {
	stamp, err := os.OpenFile(filepath.Join(root, "update-check"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return false, err
	}
	defer stamp.Close()
	if err := tryLock(stamp); err != nil {
		return false, err
	}
	if currentVersion(root) != version {
		return false, nil
	}
	lastCheck, err := io.ReadAll(io.LimitReader(stamp, 32))
	if err != nil {
		return false, err
	}
	last, _ := strconv.ParseInt(string(lastCheck), 10, 64)
	age := now.Sub(time.Unix(last, 0))
	if last > 0 && age >= 0 && age < checkInterval {
		return false, nil
	}
	if err := stamp.Truncate(0); err != nil {
		return false, err
	}
	if _, err := stamp.WriteAt([]byte(strconv.FormatInt(now.Unix(), 10)), 0); err != nil {
		return false, err
	}

	manifest, err := fetch(ctx, client, baseURL+"/latest/download/SHA256SUMS")
	if err != nil {
		return false, err
	}
	defer manifest.Close()
	next, err := findRelease(manifest, target)
	if err != nil || !newerVersion(next.version, version) {
		return false, err
	}

	work, err := os.MkdirTemp(root, ".update-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(work)
	archive := filepath.Join(work, next.archive)
	if err := download(ctx, client, baseURL, next, archive); err != nil {
		return false, err
	}

	stagedDir := filepath.Join(work, "version")
	if err := os.Mkdir(stagedDir, 0o700); err != nil {
		return false, err
	}
	stagedBinary := filepath.Join(stagedDir, binary)
	if err := extract(archive, strings.TrimSuffix(next.archive, "."+archiveExtension(target))+"/"+binary, stagedBinary); err != nil {
		return false, err
	}
	// Keep the verified archive alongside the executable for its license notices.
	if err := os.Rename(archive, filepath.Join(stagedDir, next.archive)); err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if currentVersion(root) != version {
		return false, nil
	}
	targetDir := filepath.Join(root, "versions", next.version)
	if err := os.Rename(stagedDir, targetDir); err != nil {
		// A previous attempt may have placed the same verified binary before updating current.
		stagedHash, stagedErr := binaryHash(stagedBinary)
		targetHash, targetErr := binaryHash(filepath.Join(targetDir, binary))
		if stagedErr != nil || targetErr != nil || stagedHash != targetHash {
			return false, err
		}
	}
	marker := filepath.Join(work, "current")
	lineEnding := "\n"
	if runtime.GOOS == "windows" {
		lineEnding = "\r\n"
	}
	if err := os.WriteFile(marker, []byte(next.version+lineEnding), 0o600); err != nil {
		return false, err
	}
	if err := os.Rename(marker, filepath.Join(root, "current")); err != nil {
		return false, err
	}
	return true, nil
}

func currentVersion(root string) string {
	f, err := os.Open(filepath.Join(root, "current"))
	if err != nil {
		return ""
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 32))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func findRelease(manifest io.Reader, target string) (release, error) {
	scanner := bufio.NewScanner(io.LimitReader(manifest, maxManifestSize))
	suffix := "-" + target
	var result release
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 2 || !strings.HasPrefix(fields[1], "chronova-") || !strings.HasSuffix(fields[1], suffix) {
			continue
		}
		version := strings.TrimSuffix(strings.TrimPrefix(fields[1], "chronova-"), suffix)
		checksum, err := hex.DecodeString(fields[0])
		if !stableVersion.MatchString(version) || err != nil || len(checksum) != sha256.Size || result.version != "" {
			return release{}, errors.New("invalid checksum manifest")
		}
		result = release{version, fields[1], strings.ToLower(fields[0])}
	}
	if err := scanner.Err(); err != nil {
		return release{}, err
	}
	if result.version == "" {
		return release{}, errors.New("no release for this platform")
	}
	return result, nil
}

func newerVersion(candidate, installed string) bool {
	oldParts := strings.Split(installed[1:], ".")
	for index, part := range strings.Split(candidate[1:], ".") {
		next, _ := strconv.Atoi(part)
		previous, _ := strconv.Atoi(oldParts[index])
		if next != previous {
			return next > previous
		}
	}
	return false
}

func fetch(ctx context.Context, client *http.Client, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("release download returned HTTP %d", res.StatusCode)
	}
	return res.Body, nil
}

func download(ctx context.Context, client *http.Client, baseURL string, next release, path string) error {
	body, err := fetch(ctx, client, baseURL+"/download/"+next.version+"/"+next.archive)
	if err != nil {
		return err
	}
	defer body.Close()
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	sum := sha256.New()
	n, err := io.Copy(io.MultiWriter(file, sum), io.LimitReader(body, maxArchiveSize+1))
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	if n > maxArchiveSize || hex.EncodeToString(sum.Sum(nil)) != next.checksum {
		return errors.New("release archive checksum mismatch")
	}
	return nil
}
