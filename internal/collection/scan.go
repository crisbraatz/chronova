// Package collection analyzes media below a selected directory.
package collection

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/crisbraatz/chronova/internal/mediaformat"
)

var errFileChanged = errors.New("file changed during analysis")

// Counts describes recognized media and its extra byte-identical copies.
type Counts struct {
	Total      int
	Duplicates int
}

// FormatCount gives the counts for one detected format.
type FormatCount struct {
	Format mediaformat.Format
	Counts Counts
}

// Folder identifies a subfolder containing media directly.
// Depth is the largest physical distance to a descendant that contains media.
type Folder struct {
	Path  string
	Depth int
}

// Report contains aggregate counts, format and folder details, and unreadable
// or unstable paths. A nonzero IssueCount means the report may be incomplete.
type Report struct {
	Root       string
	RootInfo   fs.FileInfo
	Photos     Counts
	Videos     Counts
	Formats    []FormatCount
	Folders    []Folder
	IssueCount int
}

type mediaFile struct {
	name        string
	info        fs.FileInfo
	format      mediaformat.Format
	duplicateOf string
}

type scanState struct {
	ctx     context.Context
	root    *os.Root
	files   []mediaFile
	issues  map[string]string
	formats map[mediaformat.Format]Counts
	folders map[string]int
}

// Scan reads eligible media and compares duplicate candidates across the
// selected directory tree. It leaves input files and directories unchanged.
func Scan(ctx context.Context, directory string) (Report, error) {
	scan, root, identity, err := inspectDirectory(ctx, directory)
	if err != nil {
		return Report{}, err
	}
	report := scan.report(root)
	report.RootInfo = identity
	return report, nil
}

func inspectDirectory(ctx context.Context, directory string) (scanState, string, fs.FileInfo, error) {
	if err := ctx.Err(); err != nil {
		return scanState{}, "", nil, err
	}

	absolute, err := filepath.Abs(directory)
	if err != nil {
		return scanState{}, "", nil, fmt.Errorf("resolve selected folder: %w", err)
	}

	root, err := os.OpenRoot(absolute)
	if err != nil {
		return scanState{}, "", nil, fmt.Errorf("open selected folder: %w", err)
	}
	defer root.Close()

	rootInfo, err := root.Stat(".")
	if err != nil {
		return scanState{}, "", nil, fmt.Errorf("verify selected folder: %w", err)
	}
	scan := scanState{
		ctx:     ctx,
		root:    root,
		issues:  make(map[string]string),
		formats: make(map[mediaformat.Format]Counts),
		folders: make(map[string]int),
	}
	if err := fs.WalkDir(root.FS(), ".", scan.visit); err != nil {
		return scanState{}, "", nil, err
	}
	slices.SortFunc(scan.files, func(first, second mediaFile) int {
		return strings.Compare(first.name, second.name)
	})
	if err := scan.countDuplicates(); err != nil {
		return scanState{}, "", nil, err
	}
	if err := ctx.Err(); err != nil {
		return scanState{}, "", nil, err
	}

	return scan, absolute, rootInfo, nil
}

func (scan *scanState) visit(name string, entry fs.DirEntry, walkError error) error {
	if err := scan.ctx.Err(); err != nil {
		return err
	}
	if walkError != nil {
		scan.markIssue(name, walkError)
		return nil
	}
	if !entry.Type().IsRegular() {
		return nil
	}

	info, err := entry.Info()
	if err != nil {
		scan.markIssue(name, err)
		return nil
	}
	if !info.Mode().IsRegular() {
		return nil
	}

	candidate := mediaFile{name: filepath.FromSlash(name), info: info}
	file, err := scan.open(candidate)
	if err != nil {
		scan.markIssue(name, err)
		return nil
	}
	defer file.Close()

	format, err := mediaformat.Detect(contextReaderAt{ctx: scan.ctx, source: file}, info.Size())
	if err != nil {
		scan.markIssue(name, err)
		return scan.ctx.Err()
	}
	if !scan.stillMatches(candidate, file) {
		scan.markIssue(name, errFileChanged)
		return nil
	}
	if format.Kind != mediaformat.Photo && format.Kind != mediaformat.Video {
		return nil
	}

	candidate.format = format
	scan.files = append(scan.files, candidate)
	counts := scan.formats[format]
	counts.Total++
	scan.formats[format] = counts
	if parent := path.Dir(name); parent != "." {
		scan.folders[parent] = 0
	}
	return nil
}

func (scan *scanState) markIssue(name string, err error) {
	name = filepath.FromSlash(name)
	if _, recorded := scan.issues[name]; recorded {
		return
	}
	var pathError *fs.PathError
	if errors.As(err, &pathError) {
		err = pathError.Err
	}
	scan.issues[name] = err.Error()
}

func (scan *scanState) open(candidate mediaFile) (*os.File, error) {
	name := candidate.name
	info, err := scan.root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !sameSnapshot(info, candidate.info) {
		return nil, errFileChanged
	}

	file, err := openRegular(scan.root, name)
	if err != nil {
		return nil, err
	}
	if !matchesSnapshot(file, info) {
		file.Close()
		return nil, errFileChanged
	}
	return file, nil
}

func matchesSnapshot(file *os.File, expected fs.FileInfo) bool {
	info, err := file.Stat()
	return err == nil && sameSnapshot(info, expected)
}

func (scan *scanState) stillMatches(candidate mediaFile, file *os.File) bool {
	info, err := scan.root.Lstat(candidate.name)
	return err == nil && sameSnapshot(info, candidate.info) && matchesSnapshot(file, candidate.info)
}

func sameSnapshot(info, expected fs.FileInfo) bool {
	return info.Mode().IsRegular() && os.SameFile(info, expected) &&
		info.Size() == expected.Size() && info.ModTime().Equal(expected.ModTime())
}

func (scan *scanState) report(directory string) Report {
	report := Report{Root: directory, IssueCount: len(scan.issues)}
	for format, counts := range scan.formats {
		report.Formats = append(report.Formats, FormatCount{Format: format, Counts: counts})
		if format.Kind == mediaformat.Photo {
			report.Photos.Total += counts.Total
			report.Photos.Duplicates += counts.Duplicates
		} else {
			report.Videos.Total += counts.Total
			report.Videos.Duplicates += counts.Duplicates
		}
	}
	slices.SortFunc(report.Formats, func(first, second FormatCount) int {
		if first.Format.Kind != second.Format.Kind {
			if first.Format.Kind == mediaformat.Photo {
				return -1
			}
			return 1
		}
		return strings.Compare(first.Format.Name, second.Format.Name)
	})

	for name := range scan.folders {
		depth := 1
		for parent := path.Dir(name); parent != "."; parent = path.Dir(parent) {
			if previous, included := scan.folders[parent]; included && previous < depth {
				scan.folders[parent] = depth
			}
			depth++
		}
	}
	for name, depth := range scan.folders {
		report.Folders = append(report.Folders, Folder{Path: filepath.FromSlash(name), Depth: depth})
	}
	slices.SortFunc(report.Folders, func(first, second Folder) int {
		return strings.Compare(first.Path, second.Path)
	})
	return report
}
