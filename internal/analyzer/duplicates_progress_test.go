package analyzer

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestScanHashProgress(t *testing.T) {
	root := t.TempDir()
	data := bytes.Repeat([]byte("A"), 8192)
	for _, name := range []string{"a.bin", "b.bin", "c.bin"} {
		if err := os.WriteFile(filepath.Join(root, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	opts := DefaultOptions(root)
	opts.ProgressInterval = 0
	var progress []Progress
	res, err := Scan(context.Background(), opts, func(p Progress) {
		progress = append(progress, p)
	})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(res.Groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(res.Groups))
	}
	foundTotal := false
	var lastDone, lastTotal int64
	for _, p := range progress {
		if p.Phase == PhaseHash && p.HashTotal > 0 {
			foundTotal = true
			lastDone, lastTotal = p.HashDone, p.HashTotal
		}
	}
	if !foundTotal {
		t.Fatal("no hashing progress with HashTotal > 0")
	}
	if lastDone != lastTotal {
		t.Errorf("final hashing progress done=%d total=%d, want equal", lastDone, lastTotal)
	}
}
