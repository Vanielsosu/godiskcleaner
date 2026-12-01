package analyzer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// prefixHashBytes is how many leading bytes are hashed in the cheap first
// stage of duplicate detection.
const prefixHashBytes = 64 * 1024

// hashGroupKey identifies a set of files by size and content hash.
type hashGroupKey struct {
	size int64
	hash string
}

// findDuplicates buckets candidates by size, hashes contents, and groups
// identical files. Hashing is staged for speed: first only the leading 64 KiB
// of every candidate is hashed, then files whose prefixes collide are fully
// hashed. Both stages run on a bounded worker pool. emit reports byte
// progress (done/total) so the UI can render a progress bar.
func findDuplicates(ctx context.Context, cands []candidate, emit func(current string, done, total int64)) ([]DuplicateGroup, []Entry, []ScanError) {
	bySize := make(map[int64][]candidate)
	for _, c := range cands {
		bySize[c.size] = append(bySize[c.size], c)
	}

	var jobs []candidate
	var prefixTotal int64
	for size, bucket := range bySize {
		if len(bucket) < 2 {
			continue
		}
		jobs = append(jobs, bucket...)
		if size < prefixHashBytes {
			prefixTotal += size * int64(len(bucket))
		} else {
			prefixTotal += prefixHashBytes * int64(len(bucket))
		}
	}

	var done int64
	var errs []ScanError

	emitProgress := func(current string, total int64) {
		if emit != nil {
			emit(current, atomic.LoadInt64(&done), total)
		}
	}
	if emit != nil {
		emit("", 0, prefixTotal)
	}

	workers := runtime.GOMAXPROCS(0)
	if workers > 8 {
		workers = 8
	}
	if workers < 1 {
		workers = 1
	}

	hashStage := func(items []candidate, hashFn func(candidate) (string, int64, error), total int64) map[hashGroupKey][]candidate {
		out := make(map[hashGroupKey][]candidate, len(items))
		type result struct {
			c    candidate
			hash string
			n    int64
			err  error
		}
		jobsCh := make(chan candidate)
		resCh := make(chan result)
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for c := range jobsCh {
					if err := ctx.Err(); err != nil {
						resCh <- result{c: c, err: err}
						continue
					}
					h, n, err := hashFn(c)
					resCh <- result{c: c, hash: h, n: n, err: err}
				}
			}()
		}
		go func() {
			for _, c := range items {
				jobsCh <- c
			}
			close(jobsCh)
		}()
		go func() {
			wg.Wait()
			close(resCh)
		}()
		for r := range resCh {
			if r.err != nil {
				errs = append(errs, ScanError{Path: r.c.path, Err: r.err.Error()})
				continue
			}
			atomic.AddInt64(&done, r.n)
			key := hashGroupKey{size: r.c.size, hash: r.hash}
			out[key] = append(out[key], r.c)
			emitProgress(r.c.path, total)
		}
		return out
	}

	prefixGroups := hashStage(jobs, func(c candidate) (string, int64, error) {
		n := c.size
		if n > prefixHashBytes {
			n = prefixHashBytes
		}
		h, err := hashPrefixFile(c.path, n)
		return h, n, err
	}, prefixTotal)

	finalGroups := make(map[hashGroupKey][]candidate)
	var fullJobs []candidate
	var fullTotal int64
	for key, members := range prefixGroups {
		if key.size <= prefixHashBytes {
			// For small files the prefix hash covers the whole content.
			finalGroups[key] = members
			continue
		}
		if len(members) < 2 {
			continue
		}
		fullJobs = append(fullJobs, members...)
		fullTotal += key.size * int64(len(members))
	}

	if len(fullJobs) > 0 {
		if emit != nil {
			emit("", atomic.LoadInt64(&done), prefixTotal+fullTotal)
		}
		fullGroups := hashStage(fullJobs, func(c candidate) (string, int64, error) {
			h, err := hashFile(c.path)
			return h, c.size, err
		}, prefixTotal+fullTotal)
		for key, members := range fullGroups {
			if len(members) >= 2 {
				finalGroups[key] = members
			}
		}
	}

	var groups []DuplicateGroup
	for key, members := range finalGroups {
		if len(members) < 2 {
			continue
		}
		paths := make([]string, 0, len(members))
		for _, c := range members {
			paths = append(paths, c.path)
		}
		sort.Strings(paths)
		keep := members[0]
		for _, c := range members[1:] {
			if c.modTime.Before(keep.modTime) {
				keep = c
			} else if c.modTime.Equal(keep.modTime) && c.path < keep.path {
				keep = c
			}
		}
		groups = append(groups, DuplicateGroup{
			Size:     key.size,
			Paths:    paths,
			KeepPath: keep.path,
			Wasted:   key.size * int64(len(paths)-1),
		})
	}

	sort.Slice(groups, func(i, j int) bool {
		a, b := groups[i], groups[j]
		if a.Wasted != b.Wasted {
			return a.Wasted > b.Wasted
		}
		if a.KeepPath != b.KeepPath {
			return a.KeepPath < b.KeepPath
		}
		return a.Paths[0] < b.Paths[0]
	})
	for i := range groups {
		groups[i].ID = fmt.Sprintf("dup-%04d", i+1)
	}

	modByPath := make(map[string]time.Time, len(cands))
	for _, c := range cands {
		modByPath[c.path] = c.modTime
	}
	var entries []Entry
	for _, g := range groups {
		for _, p := range g.Paths {
			entries = append(entries, Entry{
				Path:     p,
				Size:     g.Size,
				ModTime:  modByPath[p],
				Category: CategoryDuplicate,
				GroupID:  g.ID,
				Keep:     p == g.KeepPath,
			})
		}
	}

	return groups, entries, errs
}

// hashPrefixFile hashes at most n leading bytes of path.
func hashPrefixFile(path string, n int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	buf := make([]byte, 32*1024)
	if _, err := io.CopyBuffer(h, io.LimitReader(f, n), buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// hashFile streams a file through sha256 using a 128 KiB buffer.
func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	buf := make([]byte, 128*1024)
	if _, err := io.CopyBuffer(h, f, buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
