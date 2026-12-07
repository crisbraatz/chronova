package collection

import (
	"context"
	"errors"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/crisbraatz/chronova/internal/mediaformat"
)

func TestInspectKeepsTheLexicalOriginal(t *testing.T) {
	root := t.TempDir()
	image := makePNG(t, color.Black)
	copyPath := filepath.Join("album", "copy.jpg")

	// WalkDir visits the album directory before album.png, even though the
	// lexical order of the complete relative paths puts album.png first.
	writeFixture(t, root, copyPath, image)
	writeFixture(t, root, "album.png", image)
	writeFixture(t, root, "notes.png", []byte("document"))
	writeFixture(t, root, "unrelated.PNG", makePNG(t, color.White))

	inventory, err := Inspect(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	if inventory.Root != root || len(inventory.Issues) != 0 {
		t.Fatalf("unexpected root or issues: %#v", inventory)
	}
	rootInfo, err := os.Stat(root)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(inventory.RootInfo, rootInfo) {
		t.Fatal("the inventory must identify the analyzed root")
	}

	wantPaths := []string{"album.png", copyPath, "unrelated.PNG"}
	wantKeepers := []string{"", "album.png", ""}
	if len(inventory.Entries) != len(wantPaths) {
		t.Fatalf("entries = %#v", inventory.Entries)
	}
	for index, entry := range inventory.Entries {
		if entry.Path != wantPaths[index] || entry.DuplicateOf != wantKeepers[index] {
			t.Errorf("entry %d = %#v; want %q with keeper %q", index, entry, wantPaths[index], wantKeepers[index])
		}
		if entry.Format != (mediaformat.Format{Kind: mediaformat.Photo, Name: "PNG"}) {
			t.Errorf("entry %q has format %#v; want PNG", entry.Path, entry.Format)
		}
		info, err := os.Stat(filepath.Join(root, entry.Path))
		if err != nil || !os.SameFile(info, entry.Info) || info.Size() != entry.Info.Size() {
			t.Errorf("entry %q has invalid filesystem snapshot: %v", entry.Path, err)
		}
	}
}

func TestInspectListsUnreadablePaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("chmod cannot deny read access on Windows")
	}
	root := t.TempDir()
	path := filepath.Join("archive", "restricted")
	writeFixture(t, root, path, makePNG(t, color.Black))
	absolute := filepath.Join(root, path)
	if err := os.Chmod(absolute, 0); err != nil {
		t.Fatal(err)
	}
	if file, err := os.Open(absolute); err == nil {
		file.Close()
		t.Skip("current account can read otherwise restricted files")
	}

	inventory, err := Inspect(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(inventory.Entries) != 0 || len(inventory.Issues) != 1 || inventory.Issues[0].Path != path || inventory.Issues[0].Reason == "" {
		t.Fatalf("inventory = %#v", inventory)
	}
}

func TestInspectDoesNotReturnAnInventoryWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	inventory, err := Inspect(ctx, t.TempDir())
	if !errors.Is(err, context.Canceled) || inventory.RootInfo != nil || len(inventory.Entries) != 0 {
		t.Fatalf("canceled Inspect = %#v, %v", inventory, err)
	}
}
