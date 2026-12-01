package analyzer

import (
	"context"
	"time"
)

// Category identifies the reclaimable class of a regular file.
type Category int

const (
	CategoryDuplicate Category = iota
	CategoryJunk
	CategoryEmpty
)

func (c Category) String() string {
	switch c {
	case CategoryDuplicate:
		return "duplicate"
	case CategoryJunk:
		return "junk"
	case CategoryEmpty:
		return "empty"
	}
	return "unknown"
}

// Entry is one reclaimable regular file.
type Entry struct {
	Path     string
	Size     int64
	ModTime  time.Time
	Category Category
	GroupID  string // set only for CategoryDuplicate, matches DuplicateGroup.ID
	Keep     bool   // suggested keeper inside its duplicate group
}

// CacheDir is one cache directory aggregated as a single item. The scanner
// does not descend into it to produce per-file entries.
type CacheDir struct {
	Path    string
	Size    int64
	Files   int64
	ModTime time.Time
}

// DuplicateGroup is a set of regular files with identical contents.
type DuplicateGroup struct {
	ID       string // "dup-0001", "dup-0002", ... assigned after sorting
	Size     int64
	Paths    []string // sorted lexicographically
	KeepPath string   // suggested keeper
	Wasted   int64    // Size * (len(Paths)-1)
}

// ScanStats aggregates counters collected during the walk.
type ScanStats struct {
	Files           int64
	Dirs            int64
	Bytes           int64
	SkippedSymlinks int64
}

// ScanError records a non-fatal error encountered during the walk or hashing.
type ScanError struct {
	Path string
	Err  string
}

// Result is the full analysis output.
type Result struct {
	Root        string
	Started     time.Time
	Finished    time.Time
	Stats       ScanStats
	Entries     []Entry
	CacheDirs   []CacheDir
	Groups      []DuplicateGroup
	WastedBytes int64 // sum of DuplicateGroup.Wasted
	Errors      []ScanError
}

// Phase identifies the current scan phase.
type Phase string

const (
	PhaseWalk Phase = "walking"
	PhaseHash Phase = "hashing"
	PhaseDone Phase = "done"
)

// Progress is emitted through the callback during Scan.
type Progress struct {
	Phase   Phase
	Files   int64
	Dirs    int64
	Bytes   int64
	Current string

	// HashDone and HashTotal report hashing work in bytes (done vs planned).
	HashDone  int64
	HashTotal int64
}

// Options controls a Scan.
type Options struct {
	Root             string
	MinDuplicateSize int64         // duplicates smaller than this are not grouped; default 4096
	CacheDirNames    []string      // directory basenames treated as cache roots
	JunkGlobs        []string      // basename globs treated as junk (case-insensitive)
	IgnoreDirs       []string      // absolute paths to skip entirely
	ProgressInterval time.Duration // throttle for the callback; 0 disables throttling, default 100ms
}

// DefaultOptions returns Options with all default lists filled in.
func DefaultOptions(root string) Options {
	return Options{
		Root:             root,
		MinDuplicateSize: 4096,
		CacheDirNames:    append([]string(nil), defaultCacheDirNames...),
		JunkGlobs:        append([]string(nil), defaultJunkGlobs...),
		IgnoreDirs:       append([]string(nil), defaultIgnoreDirs...),
		ProgressInterval: 100 * time.Millisecond,
	}
}

// Scan walks opts.Root and returns the analysis. It is synchronous; progress
// may be nil. It must respect ctx cancellation and return ctx.Err().
func Scan(ctx context.Context, opts Options, progress func(Progress)) (*Result, error) {
	return scan(ctx, opts, progress)
}

// DeleteRequest describes files and directories to remove.
type DeleteRequest struct {
	Files []string // regular files to unlink
	Dirs  []string // cache directories to remove recursively
}

// DeleteFailure records a path that could not be removed.
type DeleteFailure struct {
	Path string
	Err  string
}

// DeleteReport summarizes a Delete call.
type DeleteReport struct {
	FilesDeleted int
	DirsDeleted  int
	BytesFreed   int64
	Failures     []DeleteFailure
}

// Delete removes requested files/dirs, refusing anything outside root or any
// symlink. It never follows symlinks (including inside cache directories).
func Delete(ctx context.Context, root string, req DeleteRequest) DeleteReport {
	return delete(ctx, root, req)
}
