//go:build linux

package analyzer

import (
	"io/fs"
	"syscall"
)

// inodeKey identifies a file by (device, inode) for hard-link dedupe.
type inodeKey struct {
	dev uint64
	ino uint64
}

// inodeKeyOf extracts the (dev, ino) identity from a file's stat info.
// It returns ok=false when the stat info is not a syscall.Stat_t.
func inodeKeyOf(info fs.FileInfo) (inodeKey, bool) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return inodeKey{}, false
	}
	return inodeKey{dev: uint64(st.Dev), ino: uint64(st.Ino)}, true
}
