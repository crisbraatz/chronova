package collection

import (
	"context"
	"io/fs"
	"slices"
	"strings"

	"github.com/crisbraatz/chronova/internal/mediaformat"
)

// Inventory describes the media and unavailable paths observed during one scan.
// RootInfo identifies the selected directory at the time of the scan.
type Inventory struct {
	Root     string
	RootInfo fs.FileInfo
	Entries  []Entry
	Issues   []Issue
}

// Entry describes a recognized file. Path and DuplicateOf are native paths
// relative to the root. DuplicateOf is empty unless the scan verified identical
// bytes in an earlier entry.
type Entry struct {
	Path        string
	Info        fs.FileInfo
	Format      mediaformat.Format
	DuplicateOf string
}

// Issue records a path that could not be read or verified during inspection.
type Issue struct {
	Path   string
	Reason string
}

// Inspect takes read-only snapshots of eligible files and identifies duplicate
// groups. Entries and issues are returned in lexical path order.
func Inspect(ctx context.Context, directory string) (Inventory, error) {
	scan, root, rootInfo, err := inspectDirectory(ctx, directory)
	if err != nil {
		return Inventory{}, err
	}

	inventory := Inventory{Root: root, RootInfo: rootInfo}
	for _, file := range scan.files {
		inventory.Entries = append(inventory.Entries, Entry{
			Path:        file.name,
			Info:        file.info,
			Format:      file.format,
			DuplicateOf: file.duplicateOf,
		})
	}
	for name, reason := range scan.issues {
		inventory.Issues = append(inventory.Issues, Issue{Path: name, Reason: reason})
	}
	slices.SortFunc(inventory.Issues, func(first, second Issue) int {
		return strings.Compare(first.Path, second.Path)
	})
	if err := ctx.Err(); err != nil {
		return Inventory{}, err
	}
	return inventory, nil
}
