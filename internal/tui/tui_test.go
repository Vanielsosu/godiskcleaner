package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"godiskcleaner/internal/analyzer"
)

// res is a shared scan result used by the rendering tests.
var res = &analyzer.Result{
	Root:        "/tmp/x",
	Stats:       analyzer.ScanStats{Files: 5, Dirs: 3, Bytes: 20000, SkippedSymlinks: 1},
	Entries:     []analyzer.Entry{{Path: "/tmp/x/j.tmp", Size: 5, Category: analyzer.CategoryJunk}, {Path: "/tmp/x/e1", Category: analyzer.CategoryEmpty}},
	CacheDirs:   []analyzer.CacheDir{{Path: "/tmp/x/cache", Size: 4096, Files: 1}},
	Groups:      []analyzer.DuplicateGroup{{ID: "dup-0001", Size: 8192, Paths: []string{"/tmp/x/a", "/tmp/x/b"}, KeepPath: "/tmp/x/a", Wasted: 8192}},
	Errors:      []analyzer.ScanError{{Path: "/tmp/x/bad", Err: "permission"}},
	WastedBytes: 8192,
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		in  int64
		out string
	}{
		{0, "0 B"},
		{1023, "1023 B"},
		{1024, "1.0 KiB"},
		{20485, "20.0 KiB"},
		{1048576, "1.0 MiB"},
	}
	for _, tc := range tests {
		if got := formatBytes(tc.in); got != tc.out {
			t.Fatalf("formatBytes(%d)=%s want %s", tc.in, got, tc.out)
		}
	}
}

func TestRowsPerTab(t *testing.T) {
	m := New("/tmp/x", analyzer.DefaultOptions("/tmp/x"))
	m.result = res
	m.width = 100
	m.height = 30

	m.tab = TabCache
	rows := m.Rows()
	if len(rows) != 1 || rows[0].Kind != RowCache || !rows[0].Selectable || !strings.Contains(rows[0].Label, "cache") {
		t.Fatalf("cache rows incorrect: %+v", rows)
	}

	m.tab = TabDuplicates
	rows = m.Rows()
	if len(rows) != 3 || rows[0].Kind != RowGroup || rows[0].Selectable {
		t.Fatalf("dup rows incorrect: %+v", rows)
	}
	if rows[1].Keep != true || !rows[1].Selectable {
		t.Fatalf("dup keep row incorrect: %+v", rows[1])
	}
	if rows[2].Keep != false {
		t.Fatalf("dup non-keep row incorrect: %+v", rows[2])
	}

	m.tab = TabJunk
	rows = m.Rows()
	if len(rows) != 2 || rows[0].Kind != RowJunk || rows[1].Kind != RowEmpty {
		t.Fatalf("junk rows incorrect: %+v", rows)
	}
	if !rows[0].Selectable || !rows[1].Selectable {
		t.Fatalf("junk rows not selectable")
	}

	m.tab = TabErrors
	rows = m.Rows()
	if len(rows) != 1 || rows[0].Kind != RowError || rows[0].Selectable {
		t.Fatalf("error rows incorrect: %+v", rows)
	}
}

func TestSelectionAndBytes(t *testing.T) {
	m := New("/tmp/x", analyzer.DefaultOptions("/tmp/x"))
	m.result = res
	m.tab = TabDuplicates
	m.cursor = 2
	m.toggleSelected()
	if !m.selectedFiles["/tmp/x/b"] {
		t.Fatalf("selection not set for /tmp/x/b")
	}
	if m.SelectedCount() != 1 {
		t.Fatalf("selected count %d want 1", m.SelectedCount())
	}
	if got := m.SelectedPaths(); !equalSlices(got, []string{"/tmp/x/b"}) {
		t.Fatalf("selected paths %v want [\"/tmp/x/b\"]", got)
	}
	if m.selectedBytes() != 8192 {
		t.Fatalf("selected bytes %d want 8192", m.selectedBytes())
	}
	m.toggleSelected()
	if m.SelectedCount() != 0 {
		t.Fatalf("selected count after toggle %d want 0", m.SelectedCount())
	}

	m.tab = TabCache
	m.cursor = 0
	m.toggleSelected()
	if !m.selectedDirs["/tmp/x/cache"] {
		t.Fatalf("cache dir selection not set")
	}
	if m.SelectedCount() != 1 {
		t.Fatalf("selected count %d want 1", m.SelectedCount())
	}
	if m.selectedBytes() != 4096 {
		t.Fatalf("selected bytes %d want 4096", m.selectedBytes())
	}
}

func TestApplyDeletion(t *testing.T) {
	m := New("/tmp/x", analyzer.DefaultOptions("/tmp/x"))
	m.result = res
	m.selectedFiles["/tmp/x/a"] = true
	m.selectedFiles["/tmp/x/b"] = true
	m.applyDeletion(analyzer.DeleteReport{FilesDeleted: 2, BytesFreed: 16384})
	if len(m.result.Groups) != 0 || len(m.result.Entries) != 2 || len(m.selectedFiles) != 0 {
		t.Fatalf("post deletion state incorrect: groups %d entries %d selected %d", len(m.result.Groups), len(m.result.Entries), len(m.selectedFiles))
	}
}

func TestUpdateKeys(t *testing.T) {
	m := New("/tmp/x", analyzer.DefaultOptions("/tmp/x"))
	m.width = 100
	m.height = 30
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	if m.ActiveTab() != TabDuplicates {
		t.Fatalf("active tab %d want %d", m.ActiveTab(), TabDuplicates)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	if !m.help {
		t.Fatalf("help not shown")
	}
	m.help = false
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	if m.status == "" {
		t.Fatalf("status empty after delete key")
	}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatalf("quit command nil")
	}
}

func TestViewSmoke(t *testing.T) {
	m := New("/tmp/x", analyzer.DefaultOptions("/tmp/x"))
	m.width = 80
	m.height = 24
	m.result = &analyzer.Result{Root: "/tmp/x"}
	v := m.View()
	if v == "" || !strings.Contains(v, "godiskcleaner") {
		t.Fatalf("view empty or missing godiskcleaner: %q", v)
	}
}

func equalSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
