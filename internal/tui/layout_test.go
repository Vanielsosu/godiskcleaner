package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"godiskcleaner/internal/analyzer"
)

func layoutFixture() *analyzer.Result {
	return &analyzer.Result{
		Root:  "/home/u",
		Stats: analyzer.ScanStats{Files: 4, Dirs: 2, Bytes: 8192},
		Entries: []analyzer.Entry{
			{Path: "/home/u/a.tmp", Size: 10, Category: analyzer.CategoryJunk},
			{Path: "/home/u/b.tmp", Size: 10, Category: analyzer.CategoryJunk},
		},
		CacheDirs: []analyzer.CacheDir{{Path: "/home/u/.cache/pip", Size: 100}},
		Groups: []analyzer.DuplicateGroup{
			{ID: "dup-0001", Size: 4096, Paths: []string{"/home/u/Documents/cat.jpg", "/home/u/Documents/cat-copy.jpg"}, KeepPath: "/home/u/Documents/cat.jpg", Wasted: 4096},
			{ID: "dup-0002", Size: 8192, Paths: []string{"/home/u/project/node_modules/x.bin", "/home/u/project/node_modules/x-copy.bin"}, KeepPath: "/home/u/project/node_modules/x.bin", Wasted: 8192},
		},
		WastedBytes: 12288,
	}
}

func TestSelectLowRiskSkipsMediaDuplicates(t *testing.T) {
	m := New("/home/u", analyzer.DefaultOptions("/home/u"))
	m.result = layoutFixture()

	m.tab = TabJunk
	m.selectLowRisk()
	if m.SelectedCount() != 2 {
		t.Fatalf("selected = %d, want 2 junk files", m.SelectedCount())
	}

	m.clearSelection()
	m.tab = TabDuplicates
	m.selectLowRisk()
	if m.selectedFiles["/home/u/Documents/cat.jpg"] || m.selectedFiles["/home/u/Documents/cat-copy.jpg"] {
		t.Fatalf("media duplicates were selected: %+v", m.selectedFiles)
	}
	if !m.selectedFiles["/home/u/project/node_modules/x-copy.bin"] {
		t.Fatalf("low-risk duplicate copy was not selected: %+v", m.selectedFiles)
	}
	if m.selectedFiles["/home/u/project/node_modules/x.bin"] {
		t.Fatalf("keeper copy must not be selected: %+v", m.selectedFiles)
	}
}

func TestMouseWheelScrolls(t *testing.T) {
	m := New("/home/u", analyzer.DefaultOptions("/home/u"))
	m.result = layoutFixture()
	m.width, m.height = 100, 30
	m.tab = TabJunk
	_, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown})
	if m.cursor == 0 {
		t.Fatalf("wheel down did not move the cursor")
	}
	_, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp})
	if m.cursor != 0 {
		t.Fatalf("wheel up did not return cursor to 0, got %d", m.cursor)
	}
}

func TestViewBorderedLayout(t *testing.T) {
	m := New("/home/u", analyzer.DefaultOptions("/home/u"))
	m.result = layoutFixture()
	m.width, m.height = 100, 30
	view := m.View()
	for _, want := range []string{"╭", "╰", "q quit", "L low-risk", "scan complete"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view missing %q:\n%s", want, view)
		}
	}
	lines := strings.Split(view, "\n")
	if len(lines) != 30 {
		t.Fatalf("view lines = %d, want 30", len(lines))
	}
	if !strings.Contains(lines[len(lines)-1], "╰") {
		t.Fatalf("hints panel is not at the bottom: %q", lines[len(lines)-1])
	}
}

func TestSelectLowRiskSkipsCacheDirectories(t *testing.T) {
	m := New("/home/u", analyzer.DefaultOptions("/home/u"))
	m.result = layoutFixture()

	m.tab = TabJunk
	m.selectLowRisk()
	if m.SelectedCount() != 2 {
		t.Fatalf("selected = %d, want 2 junk files", m.SelectedCount())
	}
	if len(m.selectedDirs) != 0 {
		t.Fatalf("cache dirs must not be selected through L: %v", m.selectedDirs)
	}

	m.clearSelection()
	m.tab = TabCache
	m.selectLowRisk()
	if len(m.selectedDirs) != 0 || m.SelectedCount() != 0 {
		t.Fatalf("cache tab: dirs=%v selected=%d, want nothing", m.selectedDirs, m.SelectedCount())
	}
}

func TestDirectoryDeletionNeedsSecondConfirm(t *testing.T) {
	m := New("/home/u", analyzer.DefaultOptions("/home/u"))
	m.result = layoutFixture()
	m.selectedDirs["/home/u/.cache/pip"] = true

	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	if !m.confirming {
		t.Fatal("expected confirmation dialog")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if !m.confirming || !m.dirDeleteArmed {
		t.Fatal("first y must only arm recursive directory deletion")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if m.confirming || !m.deleting {
		t.Fatal("second y must start the deletion")
	}
}
