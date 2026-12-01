package analyzer

import "testing"

func TestAppFor(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"/home/u/.cache/mozilla/firefox/abc/cache2", "Firefox"},
		{"/home/u/project/node_modules/react/index.js", "Node.js (node_modules)"},
		{"/home/u/.cache/pip/http", "pip"},
		{"/home/u/.config/Code/Cache", "VS Code"},
		{"/home/u/.cache/thumbnails/large/a.png", "System thumbnails"},
		{"/home/u/Downloads/report.pdf", "User files"},
	}
	for _, c := range cases {
		if got := AppFor(c.path); got != c.want {
			t.Errorf("AppFor(%q) = %q, want %q", c.path, got, c.want)
		}
	}
}

func TestRiskForEntry(t *testing.T) {
	cases := []struct {
		path string
		cat  Category
		want Risk
	}{
		{"/home/u/Documents/a.pdf", CategoryDuplicate, RiskHigh},
		{"/home/u/project/node_modules/a.js", CategoryDuplicate, RiskLow},
		{"/home/u/project/dup.bin", CategoryDuplicate, RiskMedium},
		{"/tmp/x.tmp", CategoryJunk, RiskLow},
		{"/home/u/.cache/pip/x", CategoryJunk, RiskLow},
	}
	for _, c := range cases {
		if got := RiskForEntry(c.path, c.cat); got != c.want {
			t.Errorf("RiskForEntry(%q, %v) = %v, want %v", c.path, c.cat, got, c.want)
		}
	}
}

func TestRiskForCacheDir(t *testing.T) {
	cases := []struct {
		path string
		want Risk
	}{
		{"/home/u/.cache/mozilla/firefox/abc", RiskLow},
		{"/home/u/.cache/pip", RiskLow},
		{"/home/u/project/node_modules", RiskHigh},
		{"/home/u/.dsh/profiles/desktop/node_modules", RiskHigh},
		{"/home/u/project/.pnpm-store/v3", RiskHigh},
		{"/home/u/projects/unknown/cache", RiskMedium},
		{"/home/u/.local/share/Trash/files", RiskMedium},
	}
	for _, c := range cases {
		if got := RiskForCacheDir(c.path); got != c.want {
			t.Errorf("RiskForCacheDir(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}
