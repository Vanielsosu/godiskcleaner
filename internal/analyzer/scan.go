package analyzer

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type candidate struct {
	path    string
	size    int64
	modTime time.Time
}

type scanState struct {
	opts      Options
	rootAbs   string
	result    *Result
	seen      map[inodeKey]bool
	cands     []candidate
	entries   []Entry // junk + empty
	cacheDirs []CacheDir
	progress  func(Progress)
	lastEmit  time.Time
	visited   int
}

func scan(ctx context.Context, opts Options, progress func(Progress)) (*Result, error) {
	if opts.Root == "" {
		opts.Root = "."
	}
	if opts.ProgressInterval < 0 {
		opts.ProgressInterval = 0
	}

	rootAbs, err := filepath.Abs(opts.Root)
	if err != nil {
		return nil, fmt.Errorf("resolve root: %w", err)
	}
	rootAbs = filepath.Clean(rootAbs)

	info, err := os.Lstat(rootAbs)
	if err != nil {
		return nil, fmt.Errorf("root %s: %w", rootAbs, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		// Root itself being a symlink: resolve it for the walk but never follow
		// symlinks inside the tree.
		target, err := filepath.EvalSymlinks(rootAbs)
		if err != nil {
			return nil, fmt.Errorf("root %s: %w", rootAbs, err)
		}
		rootAbs = filepath.Clean(target)
		info, err = os.Stat(rootAbs)
		if err != nil {
			return nil, fmt.Errorf("root %s: %w", rootAbs, err)
		}
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("root %s is not a directory", rootAbs)
	}

	st := &scanState{
		opts:    opts,
		rootAbs: rootAbs,
		result: &Result{
			Root:    rootAbs,
			Started: time.Now(),
			Stats:   ScanStats{},
		},
		seen:     make(map[inodeKey]bool),
		progress: progress,
	}
	st.result.Root = rootAbs

	st.emit(PhaseWalk, "", true)

	err = filepath.WalkDir(rootAbs, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			st.result.Errors = append(st.result.Errors, ScanError{Path: p, Err: err.Error()})
			if p == rootAbs {
				return err
			}
			return nil
		}

		st.visited++
		if st.visited%512 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}

		// Symlinks are never followed, hashed, listed or deleted.
		if d.Type()&fs.ModeSymlink != 0 {
			st.result.Stats.SkippedSymlinks++
			return nil
		}

		if d.IsDir() {
			if p == rootAbs {
				st.result.Stats.Dirs++
				return nil
			}
			if isIgnoredDir(p, opts.IgnoreDirs) {
				return filepath.SkipDir
			}
			if isCacheDirName(d.Name(), opts.CacheDirNames) {
				cd, errs, skipped := measureCacheDir(p, ctx)
				if err := ctx.Err(); err != nil {
					return err
				}
				st.result.Errors = append(st.result.Errors, errs...)
				st.result.Stats.SkippedSymlinks += skipped
				st.result.Stats.Files += cd.Files
				st.result.Stats.Bytes += cd.Size
				st.result.Stats.Dirs += cd.Dirs + 1
				st.cacheDirs = append(st.cacheDirs, CacheDir{
					Path:    p,
					Size:    cd.Size,
					Files:   cd.Files,
					ModTime: cd.ModTime,
				})
				st.emit(PhaseWalk, p, false)
				return filepath.SkipDir
			}
			st.result.Stats.Dirs++
			st.emit(PhaseWalk, p, false)
			return nil
		}

		if !d.Type().IsRegular() {
			// Devices, sockets, pipes: skip silently.
			return nil
		}

		info, err := d.Info()
		if err != nil {
			st.result.Errors = append(st.result.Errors, ScanError{Path: p, Err: err.Error()})
			return nil
		}

		// Hard-link dedupe: count each inode only once.
		key, ok := inodeKeyOf(info)
		if ok {
			if st.seen[key] {
				return nil
			}
			st.seen[key] = true
		}

		st.result.Stats.Files++
		st.result.Stats.Bytes += info.Size()

		base := filepath.Base(p)
		if isJunk(base, opts.JunkGlobs) {
			st.entries = append(st.entries, Entry{
				Path:     p,
				Size:     info.Size(),
				ModTime:  info.ModTime(),
				Category: CategoryJunk,
			})
			st.emit(PhaseWalk, p, false)
			return nil
		}
		if info.Size() == 0 {
			st.entries = append(st.entries, Entry{
				Path:     p,
				Size:     0,
				ModTime:  info.ModTime(),
				Category: CategoryEmpty,
			})
			st.emit(PhaseWalk, p, false)
			return nil
		}
		if info.Size() >= opts.MinDuplicateSize {
			st.cands = append(st.cands, candidate{path: p, size: info.Size(), modTime: info.ModTime()})
		}
		st.emit(PhaseWalk, p, false)
		return nil
	})

	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, err
		}
		// Root failure: propagate.
		if errors.Is(err, fs.ErrNotExist) || err != nil {
			// WalkDir returns the callback error; if it was the root error, return it.
			return nil, fmt.Errorf("walk root: %w", err)
		}
	}

	st.result.Finished = time.Now()

	// Duplicate detection.
	st.emitHash(PhaseHash, "", 0, 0, true)
	groups, dupEntries, hashErrs := findDuplicates(ctx, st.cands, func(current string, hashDone, hashTotal int64) {
		st.emitHash(PhaseHash, current, hashDone, hashTotal, false)
	})
	st.result.Errors = append(st.result.Errors, hashErrs...)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	st.result.Groups = groups
	st.result.Entries = append(st.entries, dupEntries...)
	for _, g := range groups {
		st.result.WastedBytes += g.Wasted
	}

	st.result.CacheDirs = st.cacheDirs

	// Sort.
	sortEntries(st.result.Entries)
	sortCacheDirs(st.result.CacheDirs)

	st.result.Finished = time.Now()
	st.emit(PhaseDone, "", true)
	return st.result, nil
}

func (st *scanState) emit(phase Phase, current string, force bool) {
	st.emitHash(phase, current, 0, 0, force)
}

func (st *scanState) emitHash(phase Phase, current string, hashDone, hashTotal int64, force bool) {
	if st.progress == nil {
		return
	}
	now := time.Now()
	if !force && now.Sub(st.lastEmit) < st.opts.ProgressInterval {
		return
	}
	st.lastEmit = now
	st.progress(Progress{
		Phase:     phase,
		Files:     st.result.Stats.Files,
		Dirs:      st.result.Stats.Dirs,
		Bytes:     st.result.Stats.Bytes,
		Current:   current,
		HashDone:  hashDone,
		HashTotal: hashTotal,
	})
}

// cacheMeasure is the internal result of measuring a cache directory.
type cacheMeasure struct {
	Size    int64
	Files   int64
	Dirs    int64
	ModTime time.Time
}

// measureCacheDir walks a cache directory, counting regular files only.
// Symlinks are skipped and counted. Errors are recorded.
func measureCacheDir(root string, ctx context.Context) (cacheMeasure, []ScanError, int64) {
	var m cacheMeasure
	var errs []ScanError
	var skipped int64
	var visited int
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		visited++
		if visited%256 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if err != nil {
			errs = append(errs, ScanError{Path: p, Err: err.Error()})
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			skipped++
			return nil
		}
		if d.IsDir() {
			if p != root {
				m.Dirs++
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			errs = append(errs, ScanError{Path: p, Err: err.Error()})
			return nil
		}
		m.Files++
		m.Size += info.Size()
		return nil
	})
	// The cache directory's own mtime.
	if info, err := os.Lstat(root); err == nil {
		m.ModTime = info.ModTime()
	}
	return m, errs, skipped
}

func sortEntries(entries []Entry) {
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if a.Category != b.Category {
			return a.Category < b.Category
		}
		if a.Size != b.Size {
			return a.Size > b.Size
		}
		return a.Path < b.Path
	})
}

func sortCacheDirs(dirs []CacheDir) {
	sort.Slice(dirs, func(i, j int) bool {
		a, b := dirs[i], dirs[j]
		if a.Size != b.Size {
			return a.Size > b.Size
		}
		return a.Path < b.Path
	})
}
