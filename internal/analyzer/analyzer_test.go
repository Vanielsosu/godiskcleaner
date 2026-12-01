package analyzer

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScanClassifies(t *testing.T) {
	root := t.TempDir()
	// cache dir
	cacheDir := filepath.Join(root, "cache")
	if err := os.Mkdir(cacheDir, 0o755); err != nil {
		t.Fatalf("mkdir cache: %v", err)
	}
	if err := os.WriteFile(filepath.Join(cacheDir, "data.bin"), make([]byte, 4096), 0o644); err != nil {
		t.Fatalf("write cache file: %v", err)
	}
	// sub dir
	subDir := filepath.Join(root, "sub")
	if err := os.Mkdir(subDir, 0o755); err != nil {
		t.Fatalf("mkdir sub: %v", err)
	}
	aPath := filepath.Join(subDir, "a.bin")
	if err := os.WriteFile(aPath, bytes.Repeat([]byte("A"), 8192), 0o644); err != nil {
		t.Fatalf("write a.bin: %v", err)
	}
	bPath := filepath.Join(subDir, "b.bin")
	if err := os.WriteFile(bPath, bytes.Repeat([]byte("A"), 8192), 0o644); err != nil {
		t.Fatalf("write b.bin: %v", err)
	}
	// junk
	if err := os.WriteFile(filepath.Join(root, "old.tmp"), []byte("junk"), 0o644); err != nil {
		t.Fatalf("write old.tmp: %v", err)
	}
	// empty files
	if err := os.WriteFile(filepath.Join(root, "zero1"), nil, 0o644); err != nil {
		t.Fatalf("write zero1: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "zero2"), nil, 0o644); err != nil {
		t.Fatalf("write zero2: %v", err)
	}
	// symlink
	if err := os.Symlink(aPath, filepath.Join(root, "link.bin")); err != nil {
		t.Fatalf("symlink link.bin: %v", err)
	}

	opts := DefaultOptions(root)

	opts.ProgressInterval = time.Millisecond
	res, err := Scan(context.Background(), opts, nil)
	if err != nil {
		t.Fatalf("Scan error: %v", err)
	}
	if res.Root != root {
		t.Fatalf("Root mismatch: %s vs %s", res.Root, root)
	}
	if len(res.Groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(res.Groups))
	}
	g := res.Groups[0]
	if len(g.Paths) != 2 {
		t.Fatalf("group paths expected 2, got %d", len(g.Paths))
	}
	if g.Size != 8192 {
		t.Fatalf("group size expected 8192, got %d", g.Size)
	}
	if g.Wasted != 8192 {
		t.Fatalf("group wasted expected 8192, got %d", g.Wasted)
	}
	if g.KeepPath != aPath && g.KeepPath != bPath {
		t.Fatalf("keep path not one of the two: %s", g.KeepPath)
	}
	if res.WastedBytes != 8192 {
		t.Fatalf("wasted bytes expected 8192, got %d", res.WastedBytes)
	}
	var cacheDirFound bool
	for _, c := range res.CacheDirs {
		if filepath.Base(c.Path) == "cache" {
			cacheDirFound = true
			if c.Size != 4096 {
				t.Fatalf("cache size expected 4096, got %d", c.Size)
			}
		}
	}
	if !cacheDirFound {
		t.Fatalf("cache dir not found in result")
	}
	var junkFound bool
	var emptyCount int
	for _, e := range res.Entries {
		if filepath.Base(e.Path) == "old.tmp" {
			junkFound = true
			if e.Category != CategoryJunk {
				t.Fatalf("old.tmp category expected Junk, got %v", e.Category)
			}
		}
		if e.Category == CategoryEmpty {
			emptyCount++
		}
	}
	if !junkFound {
		t.Fatalf("old.tmp entry not found")
	}
	if emptyCount != 2 {
		t.Fatalf("expected 2 empty entries, got %d", emptyCount)
	}
	if res.Stats.SkippedSymlinks != 1 {
		t.Fatalf("skipped symlinks expected 1, got %d", res.Stats.SkippedSymlinks)
	}
}

func TestScanEmptyRoot(t *testing.T) {
	res, err := Scan(context.Background(), DefaultOptions(t.TempDir()), nil)
	if err != nil {
		t.Fatalf("Scan error: %v", err)
	}
	if len(res.Groups) != 0 || len(res.Entries) != 0 || len(res.CacheDirs) != 0 {
		t.Fatalf("expected all zero slices, got groups %d entries %d cache %d", len(res.Groups), len(res.Entries), len(res.CacheDirs))
	}
}

func TestDelete(t *testing.T) {
	root := t.TempDir()
	junk := filepath.Join(root, "junk.tmp")
	if err := os.WriteFile(junk, []byte{0x00}, 0o644); err != nil {
		t.Fatalf("write junk: %v", err)
	}
	cacheDir := filepath.Join(root, "cache")
	if err := os.Mkdir(cacheDir, 0o755); err != nil {
		t.Fatalf("mkdir cache: %v", err)
	}
	data := filepath.Join(cacheDir, "data.bin")
	if err := os.WriteFile(data, []byte("0123456789"), 0o644); err != nil {
		t.Fatalf("write data: %v", err)
	}
	rep := Delete(context.Background(), root, DeleteRequest{Files: []string{junk, data}, Dirs: []string{cacheDir}})
	if rep.FilesDeleted != 2 || rep.DirsDeleted != 1 || rep.BytesFreed != 11 {
		t.Fatalf("unexpected delete result: %+v", rep)
	}
	if _, err := os.Stat(junk); !os.IsNotExist(err) {
		t.Fatalf("junk still exists")
	}
	if _, err := os.Stat(data); !os.IsNotExist(err) {
		t.Fatalf("data still exists")
	}
	if _, err := os.Stat(cacheDir); !os.IsNotExist(err) {
		t.Fatalf("cache dir still exists")
	}
}

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions("/tmp")
	if opts.MinDuplicateSize != 4096 {
		t.Fatalf("MinDuplicateSize expected 4096, got %d", opts.MinDuplicateSize)
	}
	if len(opts.CacheDirNames) == 0 {
		t.Fatalf("CacheDirNames empty")
	}
	if len(opts.JunkGlobs) == 0 {
		t.Fatalf("JunkGlobs empty")
	}
}

func TestDeleteRefusesDirWithSymlink(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "node_modules")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "real.js")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(file, filepath.Join(dir, "link.js")); err != nil {
		t.Fatal(err)
	}
	rep := Delete(context.Background(), root, DeleteRequest{Dirs: []string{dir}})
	if rep.DirsDeleted != 0 {
		t.Fatalf("DirsDeleted = %d, want 0", rep.DirsDeleted)
	}
	if len(rep.Failures) == 0 {
		t.Fatal("expected a failure for a directory containing symlinks")
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("regular file inside the refused directory was deleted: %v", err)
	}
}
