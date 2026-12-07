package organize

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/crisbraatz/chronova/internal/collection"
)

// Create a real 1x1 PNG with a small EXIF DateTimeOriginal. The extension is
// deliberately supplied by the caller, independently of its contents.
func photo(t *testing.T, year int) []byte {
	t.Helper()
	var imageData bytes.Buffer
	if err := png.Encode(&imageData, image.NewGray(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	var metadata bytes.Buffer
	metadata.WriteString("II")
	for _, field := range []any{uint16(42), uint32(8), uint16(1), uint16(36867), uint16(2), uint32(20), uint32(26), uint32(0)} {
		if err := binary.Write(&metadata, binary.LittleEndian, field); err != nil {
			t.Fatal(err)
		}
	}
	fmt.Fprintf(&metadata, "%04d:01:01 00:00:00%c", year, 0)
	chunk := append([]byte("eXIf"), metadata.Bytes()...)
	var result bytes.Buffer
	file := imageData.Bytes()
	result.Write(file[:len(file)-12])
	binary.Write(&result, binary.BigEndian, uint32(metadata.Len()))
	result.Write(chunk)
	binary.Write(&result, binary.BigEndian, crc32.ChecksumIEEE(chunk))
	result.Write(file[len(file)-12:])
	return result.Bytes()
}

func write(t *testing.T, root, name string, data []byte) {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data, 0600); err != nil {
		t.Fatal(err)
	}
}
func assertBytes(t *testing.T, root, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(root, path))
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("unexpected contents at %s: %v", path, err)
	}
}

func TestCyclePreservesIdentityAndDates(t *testing.T) {
	root := t.TempDir()
	early, late := photo(t, 2001), photo(t, 2021)
	write(t, root, "1.PNG", late)
	write(t, root, "2.PNG", early)
	var updates []int
	got, err := Run(t.Context(), root, Options{}, func(done, total int) {
		if total != 2 {
			t.Fatal(total)
		}
		updates = append(updates, done)
	})
	if err != nil || got.Renamed != 2 || len(got.Failures) != 0 || !slices.Equal(updates, []int{0, 1, 2}) {
		t.Fatalf("%+v %v %v", got, updates, err)
	}
	assertBytes(t, root, "1.PNG", early)
	assertBytes(t, root, "2.PNG", late)
}

func TestOrganizationRejectsReplacementRoot(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "selected")
	data := photo(t, 2010)
	write(t, root, "original.png", data)
	report, err := collection.Scan(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	oldRoot := filepath.Join(base, "previous")
	if err := os.Rename(root, oldRoot); err != nil {
		t.Fatal(err)
	}
	write(t, root, "replacement.png", data)
	if _, err := Run(t.Context(), root, Options{ExpectedRoot: report.RootInfo}, nil); err == nil {
		t.Fatal("organized a folder other than the one analyzed")
	}
	assertBytes(t, oldRoot, "original.png", data)
	assertBytes(t, root, "replacement.png", data)
}

func TestConflictsAndDuplicateReverification(t *testing.T) {
	root := t.TempDir()
	a, b, c := photo(t, 2000), photo(t, 2010), photo(t, 2020)
	write(t, root, "a.png", a)
	write(t, root, "b.png", b)
	write(t, root, "c.png", c)
	write(t, root, "copy-a.png", a)
	write(t, root, "copy-b.png", b)
	write(t, root, "copy-c.png", c)
	write(t, root, "1.png", []byte("occupied"))
	got, err := Run(t.Context(), root, Options{RemoveDuplicates: true}, func(done, total int) {
		if done == 3 {
			write(t, root, "copy-b.png", a)
		}
	})
	if err != nil || got.Renamed != 2 || got.DuplicatesRemoved != 1 || len(got.Failures) != 3 {
		t.Fatalf("%+v %v", got, err)
	}
	assertBytes(t, root, "1.png", []byte("occupied"))
	assertBytes(t, root, "a.png", a)
	assertBytes(t, root, "2.png", b)
	assertBytes(t, root, "3.png", c)
	assertBytes(t, root, "copy-a.png", a)
	assertBytes(t, root, "copy-b.png", a)
	if _, err := os.Stat(filepath.Join(root, "copy-c.png")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
}

func TestConsolidationOnlyRemovesAffectedMediaFolders(t *testing.T) {
	root := t.TempDir()
	write(t, root, "album/part/photo.JPG", photo(t, 2010))
	write(t, root, "mixed/photo", photo(t, 2000))
	write(t, root, "mixed/license", []byte("text"))
	write(t, root, "other/note", []byte("notes"))
	if err := os.Mkdir(filepath.Join(root, "empty"), 0755); err != nil {
		t.Fatal(err)
	}
	got, err := Run(t.Context(), root, Options{Consolidate: true}, func(done, total int) {
		if done == total {
			if _, err := os.Stat(filepath.Join(root, "album", "part")); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("100%% before cleanup: %v", err)
			}
		}
	})
	if err != nil || len(got.Failures) != 0 || got.Moved != 2 || got.Renamed != 2 || got.FoldersRemoved != 1 {
		t.Fatalf("%+v %v", got, err)
	}
	for _, dir := range []string{"album", "mixed", "empty", "other"} {
		if _, err := os.Stat(filepath.Join(root, dir)); err != nil {
			t.Fatal(err)
		}
	}
	assertBytes(t, root, "other/note", []byte("notes"))
	assertBytes(t, root, "mixed/license", []byte("text"))
	assertBytes(t, root, "2.JPG", photo(t, 2010))
	assertBytes(t, root, "1", photo(t, 2000))
}

func TestRestoreOnlyOneStagedFile(t *testing.T) {
	for _, tc := range []struct {
		name     string
		occupied []string
		want     string
	}{
		{"original path free", nil, "album/1.png"},
		{"original path occupied", []string{"album/1.png"}, "album/1-restored.png"},
		{"both names occupied", []string{"album/1.png", "album/1-restored.png"}, "album/1-restored-2.png"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			early, late := photo(t, 2000), photo(t, 2010)
			write(t, root, "album/1.png", late)
			write(t, root, "album/a.png", early)
			write(t, root, "other/completed.png", early)
			got, err := Run(t.Context(), root, Options{}, func(done, total int) {
				if done == 0 {
					write(t, root, "album/2.png", []byte("racing destination"))
					if err := os.Rename(filepath.Join(root, "album/a.png"), filepath.Join(root, "album/manual.png")); err != nil {
						t.Fatal(err)
					}
				}
			})
			if err != nil || len(got.Failures) != 2 || got.Renamed != 1 {
				t.Fatalf("%+v %v", got, err)
			}
			f := got.Failures[0]
			if !f.CanRestore() || got.Failures[1].CanRestore() {
				t.Fatalf("%+v", got.Failures)
			}
			assertBytes(t, root, f.CurrentPath, late)
			assertBytes(t, root, "album/2.png", []byte("racing destination"))
			if _, err := Run(t.Context(), root, Options{}, nil); err == nil {
				t.Fatal("reran over unresolved staged file")
			}
			if path, err := Restore(t.TempDir(), f); err == nil || path != f.CurrentPath {
				t.Fatal("accepted a different root or changed the current path")
			}
			for _, path := range tc.occupied {
				write(t, root, path, []byte("new occupant"))
			}
			path, err := Restore(root, f)
			if err != nil || path != filepath.FromSlash(tc.want) {
				t.Fatalf("restored to %q, want %q: %v", path, tc.want, err)
			}
			for _, occupied := range tc.occupied {
				assertBytes(t, root, occupied, []byte("new occupant"))
			}
			assertBytes(t, root, tc.want, late)
			assertBytes(t, root, "other/1.png", early)
			if _, err := os.Lstat(filepath.Join(root, f.CurrentPath)); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("temporary path still present or inaccessible: %v", err)
			}
			if _, err := Restore(root, f); err == nil {
				t.Fatal("restored twice")
			}
		})
	}
}

func TestNumberingUsesRetainedCountInEachScope(t *testing.T) {
	for _, flatten := range []bool{false, true} {
		t.Run(fmt.Sprint(flatten), func(t *testing.T) {
			root := t.TempDir()
			for index := 0; index < 9; index++ {
				write(t, root, fmt.Sprintf("x%d", index), photo(t, 2000+index))
			}
			write(t, root, "z-copy", photo(t, 2000))
			write(t, root, "folder/child", photo(t, 2020))
			got, err := Run(t.Context(), root, Options{RemoveDuplicates: true, Consolidate: flatten}, nil)
			if err != nil || len(got.Failures) != 0 || got.DuplicatesRemoved != 1 {
				t.Fatalf("%+v %v", got, err)
			}
			if flatten {
				assertBytes(t, root, "01", photo(t, 2000))
				assertBytes(t, root, "10", photo(t, 2020))
			} else {
				assertBytes(t, root, "1", photo(t, 2000))
				assertBytes(t, root, "folder/1", photo(t, 2020))
			}
		})
	}
}
