package analyzer

import (
	"path"
	"path/filepath"
	"strings"
)

// Package-level default lists. They are never mutated; DefaultOptions copies
// them so callers cannot corrupt the defaults.
var (
	defaultCacheDirNames = []string{
		".cache", "Cache", "cache", "Caches", "caches", "node_modules", "__pycache__",
		".thumbnails", ".thumbnails-normal", ".npm", ".yarn", ".pnpm-store", "yarn-cache",
		".gradle", ".m2", ".pub-cache", ".pytest_cache", ".mypy_cache", ".ruff_cache", ".tox",
		"GPUCache", "Code Cache", "ShaderCache", "GrShaderCache", "DawnCache",
		".Trash-1000", "Trash",
	}
	defaultIgnoreDirs = []string{
		"/proc", "/sys", "/dev", "/run", "/lost+found",
	}
	defaultJunkGlobs = []string{
		"*.tmp", "*.temp", "*.bak", "*.orig", "*.old", "*~", "*.swp", "*.swo", "*.swn",
		".DS_Store", "Thumbs.db", "desktop.ini", "*.crdownload", "*.part", "*.partial",
		"*.pyc", "*.pyo", "*.class",
	}
)

// isCacheDirName reports whether basename matches a cache-dir name exactly.
func isCacheDirName(name string, names []string) bool {
	for _, n := range names {
		if name == n {
			return true
		}
	}
	return false
}

// isJunk reports whether the basename matches any junk glob (case-insensitive).
func isJunk(basename string, globs []string) bool {
	lower := strings.ToLower(basename)
	for _, g := range globs {
		if ok, err := path.Match(strings.ToLower(g), lower); err == nil && ok {
			return true
		}
	}
	return false
}

// isIgnoredDir reports whether absPath exactly matches an ignore path.
func isIgnoredDir(absPath string, ignores []string) bool {
	clean := filepath.Clean(absPath)
	for _, ig := range ignores {
		if clean == filepath.Clean(ig) {
			return true
		}
	}
	return false
}
