// Package organize plans and executes a confirmed media organization operation.
package organize

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/crisbraatz/chronova/internal/capturetime"
	"github.com/crisbraatz/chronova/internal/collection"
)

// Options controls the confirmed operations and identifies the analyzed root.
type Options struct {
	RemoveDuplicates, Consolidate bool
	ExpectedRoot                  fs.FileInfo
}

// Result describes completed changes and the items that still need attention.
type Result struct {
	Renamed, Moved, DuplicatesRemoved, FoldersRemoved int
	Failures                                          []Failure
}

// Failure records the original and last known paths for one item that needed review.
type Failure struct {
	OriginalPath, CurrentPath, Reason string
	Restored                          bool
	original, staged                  string
	info, rootInfo                    fs.FileInfo
}

// CanRestore reports whether the failed item's original location can be requested.
func (f Failure) CanRestore() bool {
	return f.info != nil && f.rootInfo != nil && f.CurrentPath != f.OriginalPath && f.OriginalPath == f.original && f.CurrentPath == f.staged
}

const stagePrefix = ".chronova-stage-"

var errChanged = errors.New("file changed since inspection")

type item struct {
	collection.Entry
	current, target  string
	date             time.Time
	err              error
	stage, duplicate bool
}

// Run inspects the confirmed folder, plans the work, and applies its media changes.
func Run(ctx context.Context, directory string, options Options, progress func(int, int)) (Result, error) {
	inv, err := collection.Inspect(ctx, directory)
	if err != nil {
		return Result{}, err
	}
	if options.ExpectedRoot != nil && !os.SameFile(inv.RootInfo, options.ExpectedRoot) {
		return Result{}, errors.New("the selected folder has changed; analyze it again before organizing")
	}
	root, err := openRoot(inv.Root, inv.RootInfo)
	if err != nil {
		return Result{}, err
	}
	defer root.Close()
	for _, entry := range inv.Entries {
		if isStaged(entry.Path) {
			return Result{}, fmt.Errorf("recover the staged media at %s before organizing again", entry.Path)
		}
	}
	for _, i := range inv.Issues {
		if isStaged(i.Path) {
			return Result{}, fmt.Errorf("inspect the staged path %s before organizing again", i.Path)
		}
	}
	items := make([]*item, 0, len(inv.Entries))
	byName := make(map[string]*item)
	foldedNames := make(map[string][]*item)
	groups := make(map[string][]*item)
	dirs := make(map[string]fs.FileInfo)
	for _, entry := range inv.Entries {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		it := &item{Entry: entry, current: entry.Path, duplicate: options.RemoveDuplicates && entry.DuplicateOf != ""}
		items = append(items, it)
		byName[it.Path] = it
		key := strings.ToLower(it.Path)
		foldedNames[key] = append(foldedNames[key], it)
		dir := filepath.Dir(it.Path)
		if options.Consolidate && dir != "." && dirs[dir] == nil {
			f, e := openDir(root, dir)
			if e == nil {
				dirs[dir], _ = f.Stat()
				f.Close()
			}
		}
		if it.duplicate {
			continue
		}
		file, e := openVerified(root, it.Path, it.Info)
		if e == nil {
			it.date, e = capturetime.Read(file, it.Info, it.Format)
			file.Close()
		}
		it.err = e
		if options.Consolidate {
			dir = "."
		}
		groups[dir] = append(groups[dir], it)
	}
	for dir, group := range groups {
		slices.SortFunc(group, func(a, b *item) int {
			if a.date.IsZero() != b.date.IsZero() {
				if a.date.IsZero() {
					return 1
				}
				return -1
			}
			if n := a.date.Compare(b.date); n != 0 {
				return n
			}
			return strings.Compare(a.Path, b.Path)
		})
		width := len(strconv.Itoa(len(group)))
		for i, it := range group {
			it.target = filepath.Join(dir, fmt.Sprintf("%0*d%s", width, i+1, filepath.Ext(it.Path)))
		}
	}
	// Only sources blocking a destination need temporary names. All other
	// media stay at their original paths until their final move.
	for _, it := range items {
		if it.duplicate || it.err != nil || it.target == it.Path {
			continue
		}
		occupant, e := root.Lstat(it.target)
		if errors.Is(e, fs.ErrNotExist) {
			continue
		}
		if e != nil {
			it.err = e
			continue
		}
		source := byName[it.target]
		if source == nil {
			// A case-folded lookup can resolve to the same entry on a
			// case-insensitive volume. Only accept an unambiguous snapshot.
			candidates := foldedNames[strings.ToLower(it.target)]
			if len(candidates) == 1 && strings.EqualFold(it.target, candidates[0].Path) {
				source = candidates[0]
			}
		}
		if source == nil || !matches(occupant, source.Info) || source.target == source.Path {
			it.err = fmt.Errorf("destination %s is occupied", it.target)
			continue
		}
		source.stage = true
	}
	total := len(items) + len(inv.Issues)
	done := 0
	if progress != nil {
		progress(0, total)
	}
	tick := func() {
		done++
		if progress != nil && done < total {
			progress(done, total)
		}
	}
	var result Result
	for _, issue := range inv.Issues {
		result.Failures = append(result.Failures, Failure{OriginalPath: issue.Path, CurrentPath: issue.Path, Reason: issue.Reason})
		tick()
	}
	for _, it := range items {
		if !it.stage || it.err != nil {
			continue
		}
		var id [16]byte
		if _, it.err = rand.Read(id[:]); it.err != nil {
			continue
		}
		tmp := filepath.Join(filepath.Dir(it.Path), fmt.Sprintf("%s%x", stagePrefix, id))
		if it.err = ctx.Err(); it.err == nil {
			it.current, it.err = move(root, it.current, tmp, it.Info)
		}
	}
	failure := func(it *item) {
		f := Failure{OriginalPath: it.Path, CurrentPath: it.current, Reason: it.err.Error()}
		if it.current != it.Path {
			f.original, f.staged, f.info, f.rootInfo = it.Path, it.current, it.Info, inv.RootInfo
		}
		result.Failures = append(result.Failures, f)
	}
	emptied := make(map[string]bool)
	for _, it := range items {
		if it.duplicate {
			continue
		}
		if it.err == nil {
			it.err = ctx.Err()
		}
		if it.err == nil {
			it.current, it.err = move(root, it.current, it.target, it.Info)
		}
		if it.err != nil {
			failure(it)
		} else {
			it.current = it.target
			if filepath.Base(it.Path) != filepath.Base(it.target) {
				result.Renamed++
			}
			if filepath.Dir(it.Path) != filepath.Dir(it.target) {
				result.Moved++
				emptied[filepath.Dir(it.Path)] = true
			}
		}
		tick()
	}
	for _, it := range items {
		if !it.duplicate {
			continue
		}
		if it.err == nil {
			it.err = ctx.Err()
		}
		keeper := byName[it.DuplicateOf]
		if it.err == nil {
			if keeper == nil || keeper.err != nil || keeper.current != keeper.target {
				it.err = errors.New("duplicate kept because its retained file did not reach its destination")
			} else {
				it.err = removeDuplicate(ctx, root, it, keeper)
			}
		}
		if it.err != nil {
			failure(it)
		} else {
			result.DuplicatesRemoved++
			emptied[filepath.Dir(it.Path)] = true
		}
		tick()
	}
	if options.Consolidate {
		var names []string
		for dir := range emptied {
			if dir != "." && dirs[dir] != nil {
				names = append(names, dir)
			}
		}
		slices.SortFunc(names, func(a, b string) int { return strings.Compare(b, a) })
		for _, dir := range names {
			if ctx.Err() != nil {
				break
			}
			if err := removeChecked(root, dir, dirs[dir], true); err == nil {
				result.FoldersRemoved++
			} else if !isNonempty(err) {
				result.Failures = append(result.Failures, Failure{OriginalPath: dir, CurrentPath: dir, Reason: err.Error()})
			}
		}
	}
	if progress != nil && total > 0 {
		progress(done, total)
	}
	return result, nil
}

// Restore moves a staged item back to its original folder and returns its last known path.
// If the original name is occupied, it tries a free name with a restore suffix.
func Restore(directory string, f Failure) (string, error) {
	if !f.CanRestore() {
		return f.CurrentPath, errors.New("this item has no staged file to restore")
	}
	root, err := openRoot(directory, f.rootInfo)
	if err != nil {
		return f.CurrentPath, err
	}
	defer root.Close()

	ext := filepath.Ext(f.OriginalPath)
	stem := strings.TrimSuffix(f.OriginalPath, ext)
	target := f.OriginalPath
	for attempt := 1; ; attempt++ {
		current, err := move(root, f.CurrentPath, target, f.info)
		if err == nil {
			cleanQuarantine(root, filepath.Dir(f.CurrentPath))
			return current, nil
		}
		if current != f.CurrentPath || !errors.Is(err, fs.ErrExist) {
			return current, err
		}

		suffix := "-restored"
		if attempt > 1 {
			suffix += "-" + strconv.Itoa(attempt)
		}
		target = stem + suffix + ext
	}
}

func isStaged(path string) bool {
	for _, component := range strings.Split(path, string(filepath.Separator)) {
		if strings.HasPrefix(component, stagePrefix) {
			return true
		}
	}
	return false
}

func openRoot(directory string, want fs.FileInfo) (*os.Root, error) {
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, err
	}
	info, err := root.Stat(".")
	if err != nil || !os.SameFile(info, want) {
		root.Close()
		return nil, errors.New("selected folder changed since inspection")
	}
	return root, nil
}
func matches(got, want fs.FileInfo) bool {
	if got == nil || want == nil || !os.SameFile(got, want) {
		return false
	}
	if want.IsDir() {
		return got.IsDir()
	}
	return got.Mode().IsRegular() && got.Size() == want.Size() && got.ModTime().Equal(want.ModTime())
}
func openDir(root *os.Root, path string) (*os.File, error) {
	dir, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	if path == "." {
		return dir, nil
	}
	if !filepath.IsLocal(path) {
		dir.Close()
		return nil, fs.ErrInvalid
	}
	for _, part := range strings.Split(path, string(filepath.Separator)) {
		next, e := openChild(dir, part, true, false)
		dir.Close()
		if e != nil {
			return nil, e
		}
		dir = next
	}
	return dir, nil
}
func openVerified(root *os.Root, path string, info fs.FileInfo) (*os.File, error) {
	parent, err := openDir(root, filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	return verified(parent, filepath.Base(path), info, false)
}
func verified(parent *os.File, name string, want fs.FileInfo, mutation bool) (*os.File, error) {
	f, err := openChild(parent, name, want.IsDir(), mutation)
	if err != nil {
		return nil, err
	}
	got, err := f.Stat()
	if err != nil || !matches(got, want) {
		f.Close()
		return nil, errChanged
	}
	return f, nil
}
func move(root *os.Root, from, to string, info fs.FileInfo) (string, error) {
	src, err := openDir(root, filepath.Dir(from))
	if err != nil {
		return from, err
	}
	defer src.Close()
	f, err := verified(src, filepath.Base(from), info, from != to)
	if err != nil {
		return from, err
	}
	defer f.Close()
	if from == to {
		return from, nil
	}
	dst, err := openDir(root, filepath.Dir(to))
	if err != nil {
		return from, err
	}
	defer dst.Close()
	if err := renameExclusive(src, filepath.Base(from), dst, filepath.Base(to), f); err != nil {
		return from, err
	}
	current, err := verified(dst, filepath.Base(to), info, false)
	if err == nil {
		current.Close()
		return to, nil
	}
	if errors.Is(err, errChanged) {
		if restoreErr := renameExclusive(dst, filepath.Base(to), src, filepath.Base(from), f); restoreErr == nil {
			return from, errChanged
		}
	}
	return to, fmt.Errorf("verify moved file: %w", err)
}
func removeChecked(root *os.Root, name string, info fs.FileInfo, dir bool) error {
	p, err := openDir(root, filepath.Dir(name))
	if err != nil {
		return err
	}
	defer p.Close()
	f, err := verified(p, filepath.Base(name), info, true)
	if err != nil {
		return err
	}
	defer f.Close()
	return unlink(p, filepath.Base(name), dir, f)
}
func removeDuplicate(ctx context.Context, root *os.Root, dupe, keeper *item) error {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return err
	}
	vault := filepath.Join(filepath.Dir(dupe.current), fmt.Sprintf("%s%x", stagePrefix, id))
	if err := root.Mkdir(vault, 0o700); err != nil {
		return err
	}
	defer cleanQuarantine(root, vault)

	// Unlink from a private directory only after verifying the staged identity
	// and bytes. Never delete through the name exposed to collection writers.
	staged, err := move(root, dupe.current, filepath.Join(vault, "media"), dupe.Info)
	dupe.current = staged
	if err != nil {
		return err
	}
	a, err := openVerified(root, dupe.current, dupe.Info)
	if err != nil {
		return err
	}
	defer a.Close()
	b, err := openVerified(root, keeper.target, keeper.Info)
	if err != nil {
		return err
	}
	defer b.Close()
	var x, y [64 * 1024]byte
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, e := io.ReadFull(a, x[:])
		m, g := io.ReadFull(b, y[:])
		if n != m || !bytes.Equal(x[:n], y[:m]) {
			return errors.New("duplicate contents no longer match")
		}
		if e != nil || g != nil {
			if e == g && (e == io.EOF || e == io.ErrUnexpectedEOF) {
				break
			}
			return errors.New("could not verify complete duplicate contents")
		}
	}
	retained, err := openVerified(root, keeper.target, keeper.Info)
	if err != nil {
		return err
	}
	defer retained.Close()
	return removeChecked(root, dupe.current, dupe.Info, false)
}

func cleanQuarantine(root *os.Root, directory string) {
	if !strings.HasPrefix(filepath.Base(directory), stagePrefix) {
		return
	}
	info, err := root.Lstat(directory)
	if err == nil && info.IsDir() {
		_ = removeChecked(root, directory, info, true)
	}
}
