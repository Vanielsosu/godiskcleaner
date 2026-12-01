package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"godiskcleaner/internal/analyzer"
)

// pickerFixture creates a directory tree with three real subdirectories, a
// regular file and a symlink to another directory.
func pickerFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, d := range []string{"alpha", "beta", "gamma"} {
		if err := os.Mkdir(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "file.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "alpha"), filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestReadDirCmdListsRealDirsOnly(t *testing.T) {
	root := pickerFixture(t)
	msg := readDirCmd(root)()
	dm, ok := msg.(dirsMsg)
	if !ok {
		t.Fatalf("unexpected message type %T", msg)
	}
	if dm.err != nil {
		t.Fatal(dm.err)
	}
	names := make(map[string]bool)
	for _, e := range dm.entries {
		names[e.name] = true
	}
	for _, want := range []string{"..", "alpha", "beta", "gamma"} {
		if !names[want] {
			t.Errorf("entry %q missing from picker listing: %+v", want, dm.entries)
		}
	}
	for _, unwanted := range []string{"file.txt", "linked"} {
		if names[unwanted] {
			t.Errorf("file or symlink %q must not be listed as a directory", unwanted)
		}
	}
}

func TestPickerNavigationAndSelect(t *testing.T) {
	root := pickerFixture(t)
	m := NewPicker(root, analyzer.DefaultOptions(root))
	m.width, m.height = 100, 30
	m.handleDirsMsg(readDirCmd(root)().(dirsMsg))

	if m.pickCursor != 0 {
		t.Fatalf("initial cursor = %d, want 0", m.pickCursor)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.pickCursor != 1 {
		t.Fatalf("cursor after down = %d, want 1", m.pickCursor)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.pickCursor != 0 {
		t.Fatalf("cursor after up = %d, want 0", m.pickCursor)
	}
	if _, cmd := m.updatePicker("enter"); cmd == nil {
		t.Fatal("enter must return a directory listing command")
	}
	if _, cmd := m.updatePicker("s"); cmd == nil {
		t.Fatal("s must return a scan command")
	}
	if m.picking || !m.scanning {
		t.Fatalf("picking=%v scanning=%v, want picker closed and scanning started", m.picking, m.scanning)
	}
	if m.root != root {
		t.Fatalf("scan root = %q, want %q", m.root, root)
	}
}

func TestPickerViewRenders(t *testing.T) {
	root := pickerFixture(t)
	m := NewPicker(root, analyzer.DefaultOptions(root))
	m.width, m.height = 100, 30
	m.handleDirsMsg(readDirCmd(root)().(dirsMsg))
	view := m.View()
	for _, want := range []string{"godiskcleaner", "alpha/", "scan this folder"} {
		if !strings.Contains(view, want) {
			t.Fatalf("picker view missing %q:\n%s", want, view)
		}
	}
}
