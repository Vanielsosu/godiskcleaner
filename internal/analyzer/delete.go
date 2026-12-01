package analyzer

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// delete removes requested files and directories. It refuses anything outside
// root, any symlink, and the root itself. Symlinks inside cache directories
// are skipped silently and never removed.
func delete(ctx context.Context, root string, req DeleteRequest) DeleteReport {
	var report DeleteReport

	rootAbs, err := filepath.Abs(root)
	if err != nil {
		report.Failures = append(report.Failures, DeleteFailure{Path: root, Err: err.Error()})
		return report
	}
	rootAbs = filepath.Clean(rootAbs)

	// De-duplicate requested paths (same absolute path processed once).
	seen := make(map[string]bool)
	files := make([]string, 0, len(req.Files))
	for _, f := range req.Files {
		p, ok := contain(rootAbs, f)
		if !ok {
			report.Failures = append(report.Failures, DeleteFailure{Path: f, Err: "outside root or invalid"})
			continue
		}
		if seen[p] {
			continue
		}
		seen[p] = true
		files = append(files, p)
	}
	dirs := make([]string, 0, len(req.Dirs))
	for _, d := range req.Dirs {
		p, ok := contain(rootAbs, d)
		if !ok {
			report.Failures = append(report.Failures, DeleteFailure{Path: d, Err: "outside root or invalid"})
			continue
		}
		if seen[p] {
			continue
		}
		seen[p] = true
		dirs = append(dirs, p)
	}

	for _, p := range files {
		if err := ctx.Err(); err != nil {
			report.Failures = append(report.Failures, DeleteFailure{Path: p, Err: err.Error()})
			return report
		}
		info, err := os.Lstat(p)
		if err != nil {
			report.Failures = append(report.Failures, DeleteFailure{Path: p, Err: err.Error()})
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			report.Failures = append(report.Failures, DeleteFailure{Path: p, Err: "refusing to delete symlink"})
			continue
		}
		if !info.Mode().IsRegular() {
			report.Failures = append(report.Failures, DeleteFailure{Path: p, Err: "not a regular file"})
			continue
		}
		if err := os.Remove(p); err != nil {
			report.Failures = append(report.Failures, DeleteFailure{Path: p, Err: err.Error()})
			continue
		}
		report.FilesDeleted++
		report.BytesFreed += info.Size()
	}

	for _, p := range dirs {
		if err := ctx.Err(); err != nil {
			report.Failures = append(report.Failures, DeleteFailure{Path: p, Err: err.Error()})
			return report
		}
		info, err := os.Lstat(p)
		if err != nil {
			report.Failures = append(report.Failures, DeleteFailure{Path: p, Err: err.Error()})
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			report.Failures = append(report.Failures, DeleteFailure{Path: p, Err: "refusing to delete symlink"})
			continue
		}
		if !info.IsDir() {
			report.Failures = append(report.Failures, DeleteFailure{Path: p, Err: "not a directory"})
			continue
		}
		if bad, found := findSymlink(p); found {
			report.Failures = append(report.Failures, DeleteFailure{Path: p, Err: "refusing to delete directory: contains symlink or special file " + bad})
			continue
		}
		deleteDir(p, &report)
		// Count DirsDeleted only if the top directory is actually gone.
		if _, err := os.Lstat(p); os.IsNotExist(err) {
			report.DirsDeleted++
		} else if err == nil {
			report.Failures = append(report.Failures, DeleteFailure{Path: p, Err: "directory not fully removed (skipped symlinks or errors)"})
		}
	}

	return report
}

// contain makes p absolute and verifies it is strictly inside rootAbs.
// Returns the cleaned absolute path and ok=false when rejected.
func contain(rootAbs, p string) (string, bool) {
	if p == "" {
		return "", false
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", false
	}
	abs = filepath.Clean(abs)
	rel, err := filepath.Rel(rootAbs, abs)
	if err != nil {
		return "", false
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}
	return abs, true
}

// findSymlink returns the first symlink or special file inside root, if any.
// Delete refuses such directories: removing only the regular files would leave
// a half-destroyed tree behind, which is worse than refusing the operation.
func findSymlink(root string) (string, bool) {
	var found string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || found != "" {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			found = p
			return fs.SkipAll
		}
		if !d.IsDir() && !d.Type().IsRegular() {
			found = p
			return fs.SkipAll
		}
		return nil
	})
	return found, found != ""
}

// deleteDir removes a directory tree bottom-up without following symlinks.
// Symlinks and special files are skipped silently; regular files are removed
// and counted. Directories are removed deepest-first; a directory that is
// not empty because of skipped symlinks is left in place and reported.
func deleteDir(root string, report *DeleteReport) {
	var dirs []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			report.Failures = append(report.Failures, DeleteFailure{Path: p, Err: err.Error()})
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			// Never follow or delete symlinks.
			return nil
		}
		if d.IsDir() {
			dirs = append(dirs, p)
			return nil
		}
		if !d.Type().IsRegular() {
			// Special files: skip silently.
			return nil
		}
		info, err := d.Info()
		if err != nil {
			report.Failures = append(report.Failures, DeleteFailure{Path: p, Err: err.Error()})
			return nil
		}
		if err := os.Remove(p); err != nil {
			report.Failures = append(report.Failures, DeleteFailure{Path: p, Err: err.Error()})
			return nil
		}
		report.FilesDeleted++
		report.BytesFreed += info.Size()
		return nil
	})
	// Remove directories deepest-first.
	for i := len(dirs) - 1; i >= 0; i-- {
		d := dirs[i]
		if err := os.Remove(d); err != nil {
			// Not empty (skipped symlinks) or other error: record and leave.
			report.Failures = append(report.Failures, DeleteFailure{Path: d, Err: err.Error()})
		}
	}
}
