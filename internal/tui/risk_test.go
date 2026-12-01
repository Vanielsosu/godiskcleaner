package tui

import (
	"strings"
	"testing"

	"godiskcleaner/internal/analyzer"
)

func riskFixture() *analyzer.Result {
	return &analyzer.Result{
		Root:  "/home/u",
		Stats: analyzer.ScanStats{Files: 4, Dirs: 2, Bytes: 4096},
		Entries: []analyzer.Entry{
			{Path: "/home/u/.config/Code/crash.tmp", Size: 10, Category: analyzer.CategoryJunk},
		},
		CacheDirs: []analyzer.CacheDir{{Path: "/home/u/.cache/pip", Size: 100}},
		Groups: []analyzer.DuplicateGroup{{
			ID:   "dup-0001",
			Size: 4096,
			Paths: []string{
				"/home/u/Documents/a.bin",
				"/home/u/project/a.bin",
				"/home/u/project/node_modules/a.bin",
			},
			KeepPath: "/home/u/project/node_modules/a.bin",
			Wasted:   8192,
		}},
		WastedBytes: 8192,
	}
}

func TestRowsExposeAppAndRisk(t *testing.T) {
	m := New("/home/u", analyzer.DefaultOptions("/home/u"))
	m.result = riskFixture()

	m.tab = TabCache
	rows := m.Rows()
	if len(rows) != 1 {
		t.Fatalf("cache rows = %d, want 1", len(rows))
	}
	if rows[0].App != "pip" {
		t.Errorf("cache app = %q, want pip", rows[0].App)
	}
	if rows[0].Risk != analyzer.RiskLow {
		t.Errorf("cache risk = %v, want low", rows[0].Risk)
	}

	m.tab = TabJunk
	rows = m.Rows()
	if len(rows) != 1 {
		t.Fatalf("junk rows = %d, want 1", len(rows))
	}
	if rows[0].App != "VS Code" {
		t.Errorf("junk app = %q, want VS Code", rows[0].App)
	}
	if rows[0].Risk != analyzer.RiskLow {
		t.Errorf("junk risk = %v, want low", rows[0].Risk)
	}

	m.tab = TabDuplicates
	rows = m.Rows()
	if len(rows) != 4 {
		t.Fatalf("duplicate rows = %d, want 4", len(rows))
	}
	if rows[0].Kind != RowGroup || rows[0].Risk != analyzer.RiskHigh {
		t.Errorf("group risk = %v, want high", rows[0].Risk)
	}
	if rows[1].App != "User files" || rows[1].Risk != analyzer.RiskHigh {
		t.Errorf("Documents duplicate: app=%q risk=%v, want User files/high", rows[1].App, rows[1].Risk)
	}
	if rows[2].Risk != analyzer.RiskMedium {
		t.Errorf("project duplicate risk = %v, want medium", rows[2].Risk)
	}
	if rows[3].App != "Node.js (node_modules)" || rows[3].Risk != analyzer.RiskLow {
		t.Errorf("node_modules duplicate: app=%q risk=%v, want Node.js/low", rows[3].App, rows[3].Risk)
	}
}

func TestViewShowsOriginAndRiskBadges(t *testing.T) {
	m := New("/home/u", analyzer.DefaultOptions("/home/u"))
	m.result = riskFixture()
	m.width, m.height = 120, 30

	m.tab = TabJunk
	view := m.View()
	for _, want := range []string{"LOW", "VS Code", "crash.tmp"} {
		if !strings.Contains(view, want) {
			t.Errorf("junk view missing %q:\n%s", want, view)
		}
	}

	m.tab = TabCache
	view = m.View()
	for _, want := range []string{"LOW", "pip"} {
		if !strings.Contains(view, want) {
			t.Errorf("cache view missing %q:\n%s", want, view)
		}
	}

	m.tab = TabDuplicates
	view = m.View()
	for _, want := range []string{"HIGH", "MED", "LOW"} {
		if !strings.Contains(view, want) {
			t.Errorf("duplicates view missing %q:\n%s", want, view)
		}
	}

	m.tab = TabOverview
	view = m.View()
	for _, want := range []string{"Deletion risk", "LOW", "MED", "HIGH"} {
		if !strings.Contains(view, want) {
			t.Errorf("overview view missing %q:\n%s", want, view)
		}
	}
}
