package collection

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/crisbraatz/chronova/internal/mediaformat"
)

func TestScanReportsOnlyMediaAndMatchingBytes(t *testing.T) {
	root := t.TempDir()
	first := makePNG(t, color.Black)
	second := makePNG(t, color.White)
	if len(first) != len(second) {
		t.Fatal("fixtures must be equal size to exercise candidate grouping")
	}

	fixtures := map[string][]byte{
		"original":                          first,
		"unrelated.jpg":                     []byte("This is not an image."),
		"album/photo.bin":                   first,
		"album/between/inside/photoAgain":   first,
		"album/between/inside/another.png":  second,
		"album/between/readme.md":           []byte("Skip this folder."),
		"unrelated/document.mp4":            []byte("Text document."),
		"documents-only/work/miscellaneous": []byte("Work notes."),
	}
	for name, content := range fixtures {
		writeFixture(t, root, name, content)
	}
	if err := os.Mkdir(filepath.Join(root, "empty"), 0o700); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, root)

	report, err := Scan(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	expected := Report{
		Root:   root,
		Photos: Counts{Total: 4, Duplicates: 2},
		Formats: []FormatCount{
			{Format: mediaformat.Format{Kind: mediaformat.Photo, Name: "PNG"}, Counts: Counts{Total: 4, Duplicates: 2}},
		},
		Folders: []Folder{
			{Path: "album", Depth: 2},
			{Path: filepath.Join("album", "between", "inside"), Depth: 0},
		},
	}
	identity, err := os.Stat(root)
	if err != nil || report.RootInfo == nil || !os.SameFile(identity, report.RootInfo) {
		t.Fatalf("analysis lost the identity of the selected folder: %v", err)
	}
	report.RootInfo = nil
	if !reflect.DeepEqual(report, expected) {
		t.Fatalf("report = %#v; want %#v", report, expected)
	}
	if after := snapshot(t, root); !reflect.DeepEqual(before, after) {
		t.Fatal("analysis changed the input tree")
	}
}

func TestScanSkipsSymbolicLinks(t *testing.T) {
	source := t.TempDir()
	external := t.TempDir()
	writeFixture(t, external, "image.png", makePNG(t, color.Black))
	if err := os.Symlink(external, filepath.Join(source, "link")); err != nil {
		t.Skipf("symbolic links are unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join(external, "image.png"), filepath.Join(source, "image.png")); err != nil {
		t.Fatal(err)
	}

	report, err := Scan(t.Context(), source)
	if err != nil {
		t.Fatal(err)
	}
	if report.Photos.Total != 0 || len(report.Folders) != 0 || report.IssueCount != 0 {
		t.Fatalf("unexpected report: %#v", report)
	}
}

func TestScanSeparatesPhotoAndVideoCounts(t *testing.T) {
	root := t.TempDir()
	still := makePNG(t, color.Black)
	video := webmTrackFixture(1)
	audio := webmTrackFixture(2)
	writeFixture(t, root, "video.png", video)
	writeFixture(t, root, "archive/copy", video)
	writeFixture(t, root, "image.webm", still)
	writeFixture(t, root, "audio-only.webm", audio)

	report, err := Scan(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	if report.Photos != (Counts{Total: 1}) || report.Videos != (Counts{Total: 2, Duplicates: 1}) || report.IssueCount != 0 {
		t.Fatalf("unexpected totals: %#v", report)
	}
	wantFormats := []FormatCount{
		{Format: mediaformat.Format{Kind: mediaformat.Photo, Name: "PNG"}, Counts: Counts{Total: 1}},
		{Format: mediaformat.Format{Kind: mediaformat.Video, Name: "WebM"}, Counts: Counts{Total: 2, Duplicates: 1}},
	}
	if !reflect.DeepEqual(report.Formats, wantFormats) {
		t.Fatalf("Formats = %#v; want %#v", report.Formats, wantFormats)
	}
}

func TestScanReportsUnreadableFiles(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("chmod cannot deny read access on Windows")
	}
	root := t.TempDir()
	writeFixture(t, root, "readable.png", makePNG(t, color.Black))
	writeFixture(t, root, "restricted.png", makePNG(t, color.White))
	restricted := filepath.Join(root, "restricted.png")
	if err := os.Chmod(restricted, 0); err != nil {
		t.Fatal(err)
	}
	if file, err := os.Open(restricted); err == nil {
		file.Close()
		t.Skip("current account can read otherwise restricted files")
	}

	report, err := Scan(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	if report.Photos.Total != 1 || report.IssueCount != 1 {
		t.Fatalf("unexpected report: %#v", report)
	}
}

func TestScanDistinguishesCancellationAndEmptyCollection(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := Scan(ctx, root)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled Scan returned %v", err)
	}
	report, err := Scan(t.Context(), root)
	if err != nil || report.Photos.Total != 0 || report.Videos.Total != 0 || report.IssueCount != 0 {
		t.Fatalf("empty Scan returned %#v, %v", report, err)
	}
}

func TestScanTenThousandMediaFiles(t *testing.T) {
	if testing.Short() {
		t.Skip("10,000-file filesystem exercise")
	}
	root := t.TempDir()
	fixture := makePNG(t, color.Black)
	for folder := range 100 {
		directory := fmt.Sprintf("album-%02d", folder)
		for file := range 100 {
			writeFixture(t, root, fmt.Sprintf("%s/image-%02d", directory, file), fixture)
		}
	}
	report, err := Scan(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	if report.Photos.Total != 10000 || report.Photos.Duplicates != 9999 || len(report.Folders) != 100 || report.IssueCount != 0 {
		t.Fatalf("counts=%#v, folders=%d, issues=%d", report.Photos, len(report.Folders), report.IssueCount)
	}
}

func TestDuplicateComparisonChecksBytes(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "first", []byte("abc"))
	writeFixture(t, dir, "second", []byte("123"))
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	firstInfo, err := root.Lstat("first")
	if err != nil {
		t.Fatal(err)
	}
	secondInfo, err := root.Lstat("second")
	if err != nil {
		t.Fatal(err)
	}
	scan := scanState{ctx: t.Context(), root: root}
	first := mediaFile{name: "first", info: firstInfo}
	second := mediaFile{name: "second", info: secondInfo}
	same, firstError, secondError := scan.equalFiles(first, second, make([]byte, 2*chunkSize))
	if same || firstError != nil || secondError != nil {
		t.Fatalf("equalFiles = %v, %v, %v; want false, nil, nil", same, firstError, secondError)
	}
}

func TestScanRejectsChangedSnapshot(t *testing.T) {
	directory := t.TempDir()
	writeFixture(t, directory, "contents", []byte("abc"))
	root, err := os.OpenRoot(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	info, err := root.Lstat("contents")
	if err != nil {
		t.Fatal(err)
	}
	scan := scanState{ctx: t.Context(), root: root}
	candidate := mediaFile{name: "contents", info: info}
	file, err := scan.open(candidate)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	writeFixture(t, directory, "contents", []byte("123"))
	earlier := info.ModTime().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(directory, "contents"), earlier, earlier); err != nil {
		t.Fatal(err)
	}
	if scan.stillMatches(candidate, file) {
		t.Fatal("scan accepted a changed file of the same size")
	}
}

func makePNG(t *testing.T, ink color.Color) []byte {
	t.Helper()
	pixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
	pixels.Set(0, 0, ink)
	var output bytes.Buffer
	encoding := png.Encoder{CompressionLevel: png.NoCompression}
	if err := encoding.Encode(&output, pixels); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func webmTrackFixture(trackType byte) []byte {
	return []byte{
		0x1a, 0x45, 0xdf, 0xa3, 0x87, // EBML header
		0x42, 0x82, 0x84, 'w', 'e', 'b', 'm', // DocType
		0x18, 0x53, 0x80, 0x67, 0x8a, // Segment
		0x16, 0x54, 0xae, 0x6b, 0x85, // Tracks
		0xae, 0x83, 0x83, 0x81, trackType, // TrackEntry / TrackType
	}
}

func writeFixture(t *testing.T, root, name string, content []byte) {
	t.Helper()
	destination := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(destination), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destination, content, 0o600); err != nil {
		t.Fatal(err)
	}
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	result := make(map[string]string)
	err := fs.WalkDir(os.DirFS(root), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			result[name] = ""
			return nil
		}
		contents, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			return err
		}
		result[name] = string(contents)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}
