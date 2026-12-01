package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"godiskcleaner/internal/analyzer"
)

var (
	mainBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("8")).
			Padding(0, 1)
	hintBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("8")).
			Padding(0, 1)
	dimStyle          = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	progressFillStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
)

// View renders the current state of the model as a string.
func (m *Model) View() string {
	w, h := m.width, m.height
	if w <= 0 {
		w = 100
	}
	if h <= 0 {
		h = 30
	}
	if w < 24 {
		w = 24
	}
	if h < 12 {
		h = 12
	}
	const hintOuterH = 4
	mainH := h - hintOuterH
	if mainH < 8 {
		mainH = 8
	}
	innerW := w - 4
	if innerW < 8 {
		innerW = 8
	}
	contentW := innerW - 2
	if contentW < 6 {
		contentW = 6
	}
	mainInnerH := mainH - 2
	bodyH := mainInnerH - 5
	if bodyH < 1 {
		bodyH = 1
	}
	var body, headerBlock string
	var hintLines []string
	if m.picking {
		headerBlock = m.pickerHeaderView(contentW)
		body = m.pickerView(contentW, bodyH)
		hintLines = m.pickerHintLines(contentW)
	} else {
		switch {
		case m.help:
			body = m.helpView(contentW)
		case m.confirming:
			body = m.confirmView(contentW)
		case m.deleting:
			body = "  Deleting selected items, please wait..."
		default:
			body = m.bodyView(contentW, bodyH)
		}
		headerBlock = m.headerView(contentW) + "\n" + m.tabBarView(contentW)
		hintLines = m.hintLines(contentW)
	}
	lines := fitLines(headerBlock, contentW, 3)
	lines = append(lines, fitLines(body, contentW, bodyH)...)
	lines = append(lines, "", m.statusLine(contentW))
	mainBox := mainBoxStyle.Width(innerW).Render(strings.Join(lines, "\n"))
	hintBox := hintBoxStyle.Width(innerW).Render(strings.Join(hintLines, "\n"))
	return mainBox + "\n" + hintBox
}

// helpView renders the help overlay.
func (m *Model) helpView(w int) string {
	lines := []string{
		lipgloss.NewStyle().Bold(true).Render("Help"),
		"q   quit", "? / esc   close help", "tab / l / right   next tab", "shift+tab / h / left   previous tab",
		"1 2 3 4 5   switch tabs", "up / down   move", "pgup / pgdown   page", "home / end   jump", "space   toggle selection",
		"a   select all", "A   clear selection", "L   select all low-risk items", "x   toggle group", "d   delete", "r   rescan",
		"risk colors: " + riskBadge(analyzer.RiskLow) + " low · " + riskBadge(analyzer.RiskMedium) + " medium · " + riskBadge(analyzer.RiskHigh) + " high",
		"press ? or esc to close",
	}
	return strings.Join(lines, "\n")
}

// headerView renders the title line and the scan progress bar.
func (m *Model) headerView(w int) string {
	title := lipgloss.NewStyle().Bold(true).Render("godiskcleaner")
	return title + "  " + dimStyle.Render(m.root) + "\n" + m.progressBar(w)
}

// progressBar renders scan progress: determinate while hashing, an animated
// sliding segment while walking, and full once the scan is complete.
func (m *Model) progressBar(w int) string {
	barW := w - 20
	if barW < 8 {
		barW = 8
	}
	if barW > 60 {
		barW = 60
	}
	empty := func(n int) string {
		return dimStyle.Render(strings.Repeat("░", n))
	}
	filled := func(n int) string {
		return progressFillStyle.Render(strings.Repeat("█", n))
	}
	switch {
	case m.scanning && m.progress.Phase == analyzer.PhaseHash && m.progress.HashTotal > 0:
		f := int(int64(barW) * m.progress.HashDone / m.progress.HashTotal)
		if f < 0 {
			f = 0
		}
		if f > barW {
			f = barW
		}
		pct := m.progress.HashDone * 100 / m.progress.HashTotal
		return "[" + filled(f) + empty(barW-f) + "] " + dimStyle.Render(fmt.Sprintf("hashing %d%%", pct))
	case m.scanning:
		seg := barW / 4
		if seg < 2 {
			seg = 2
		}
		pos := 0
		if barW > seg {
			pos = m.spin % (barW - seg + 1)
		}
		return "[" + empty(pos) + filled(seg) + empty(barW-pos-seg) + "] " + dimStyle.Render("scanning · "+string(m.progress.Phase))
	case m.result != nil:
		return "[" + filled(barW) + "] " + dimStyle.Render("scan complete")
	default:
		return "[" + empty(barW) + "] " + dimStyle.Render("ready")
	}
}

// tabBarView renders the tab bar.
func (m *Model) tabBarView(w int) string {
	labels := []string{"1 overview", "2 cache", "3 duplicates", "4 junk", "5 errors"}
	counts := []int{0, 0, 0, 0, 0}
	if m.result != nil {
		counts[1] = len(m.result.CacheDirs)
		counts[2] = len(m.result.Groups)
		for _, e := range m.result.Entries {
			if e.Category == analyzer.CategoryJunk {
				counts[3]++
			}
		}
		counts[4] = len(m.result.Errors)
	}
	for i, l := range labels {
		if counts[i] > 0 {
			l += fmt.Sprintf(" (%d)", counts[i])
		}
		if m.ActiveTab() == Tab(i) {
			l = lipgloss.NewStyle().Bold(true).Underline(true).Render(l)
		} else {
			l = lipgloss.NewStyle().Faint(true).Render(l)
		}
		labels[i] = l
	}
	return strings.Join(labels, " | ")
}

// bodyView renders the main body.
func (m *Model) bodyView(w, h int) string {
	if m.result == nil {
		if m.scanning {
			return "Scanning, please wait..."
		}
		return "No scan results yet. Press r to rescan."
	}
	if m.ActiveTab() == TabOverview {
		lines := []string{
			fmt.Sprintf("Files: %d", m.result.Stats.Files),
			fmt.Sprintf("Dirs: %d", m.result.Stats.Dirs),
			fmt.Sprintf("Total size: %s", formatBytes(m.result.Stats.Bytes)),
			fmt.Sprintf("Skipped symlinks: %d", m.result.Stats.SkippedSymlinks),
			fmt.Sprintf("Reclaimable: %s", formatBytes(m.result.WastedBytes)),
			fmt.Sprintf("Junk: %d files %s", m.countJunk(), formatBytes(m.junkBytes())),
			fmt.Sprintf("Empty: %d", m.emptyCount()),
			fmt.Sprintf("Cache dirs: %d %s", len(m.result.CacheDirs), formatBytes(m.cacheBytes())),
			fmt.Sprintf("Duplicate groups: %d %s", len(m.result.Groups), formatBytes(m.wastedDuplicateBytes())),
			fmt.Sprintf("Errors: %d", len(m.result.Errors)),
			"",
			"Deletion risk: " + m.riskLegend(),
		}
		return strings.Join(lines, "\n")
	}
	rows := m.Rows()
	maxBody := h
	if maxBody < 3 {
		maxBody = 3
	}
	start := 0
	if m.cursor > maxBody-1 {
		start = m.cursor - maxBody + 1
	}
	end := start + maxBody
	if end > len(rows) {
		end = len(rows)
	}
	var sb strings.Builder
	for i := start; i < end; i++ {
		r := rows[i]
		prefix := "  "
		if i == m.cursor {
			prefix = "> "
		}
		sel := ""
		if r.Selectable {
			if r.Selected {
				sel = "[x] "
			} else {
				sel = "[ ] "
			}
		}
		badge := ""
		if r.Kind != RowError {
			badge = riskBadge(r.Risk) + " "
		}
		app := ""
		if r.App != "" {
			app = r.App + "  "
		}
		size := ""
		if m.ActiveTab() == TabJunk {
			size = fmt.Sprintf("%s  ", formatBytes(r.Size))
		}
		keep := ""
		if r.Keep {
			keep = " (keep)"
		}
		line := fmt.Sprintf("%s%s%s%s%s%s%s", prefix, sel, badge, app, size, r.Label, keep)
		sb.WriteString(truncLine(line, w))
		sb.WriteByte('\n')
	}
	return sb.String()
}

// hintLines returns the key hints shown in the bottom panel.
func (m *Model) hintLines(w int) []string {
	line1 := "q quit · ? help · tab/l → next · shift+tab/h ← prev · 1-5 tabs · r rescan"
	line2 := "↑/↓ scroll · space select · a all · A none · L low-risk files · x group · d delete"
	return []string{truncLine(line1, w), truncLine(line2, w)}
}

// confirmView renders the deletion confirmation body.
func (m *Model) confirmView(w int) string {
	lines := []string{
		lipgloss.NewStyle().Bold(true).Render("Delete selected items?"),
		fmt.Sprintf("%d file(s) · %d cache dir(s) · %s", len(m.selectedFiles), len(m.selectedDirs), formatBytes(m.selectedBytes())),
		"",
	}
	if len(m.selectedDirs) > 0 {
		warn := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("3"))
		lines = append(lines, warn.Render(fmt.Sprintf("Warning: %d cache directories will be removed recursively.", len(m.selectedDirs))))
		if m.dirDeleteArmed {
			lines = append(lines, "Directory deletion is armed: press y again to confirm.")
		} else {
			lines = append(lines, "You will have to press y twice to confirm.")
		}
		lines = append(lines, "")
	}
	lines = append(lines, "y = confirm    n / esc = cancel")
	return strings.Join(lines, "\n")
}

// statusLine renders the status text shown at the bottom of the main panel.
func (m *Model) statusLine(w int) string {
	if m.picking {
		return " " + dimStyle.Render(truncLine("Choose a directory: enter to open, s to scan", maxInt(w-2, 4)))
	}
	var text string
	switch {
	case m.status != "":
		text = m.status
	case m.scanning:
		text = "Scanning..."
	case m.result != nil:
		text = fmt.Sprintf("Scan complete · %d files · %d dirs · %s", m.result.Stats.Files, m.result.Stats.Dirs, formatBytes(m.result.Stats.Bytes))
	default:
		text = "ready"
	}
	style := dimStyle
	if strings.Contains(strings.ToLower(text), "fail") {
		style = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	}
	return " " + style.Render(truncLine(text, maxInt(w-2, 4)))
}

// riskBadge renders the colored risk label (green low, yellow medium, red high).
func riskBadge(r analyzer.Risk) string {
	color := "2"
	switch r {
	case analyzer.RiskMedium:
		color = "3"
	case analyzer.RiskHigh:
		color = "1"
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Bold(true).Render(r.Label())
}

// riskLegend explains the color coding used for deletion risk.
func (m *Model) riskLegend() string {
	return riskBadge(analyzer.RiskLow) + " low · " + riskBadge(analyzer.RiskMedium) + " medium · " + riskBadge(analyzer.RiskHigh) + " high"
}

// truncLine truncates an ANSI-styled line to width w, adding an ellipsis.
func truncLine(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if ansi.StringWidth(s) <= w {
		return s
	}
	return ansi.Truncate(s, w, "…")
}

// fitLines splits s into exactly h lines of at most w columns, padding with
// empty lines.
func fitLines(s string, w, h int) []string {
	raw := strings.Split(s, "\n")
	out := make([]string, 0, h)
	for i := 0; i < h; i++ {
		if i < len(raw) {
			out = append(out, truncLine(raw[i], w))
		} else {
			out = append(out, "")
		}
	}
	return out
}

// maxInt returns the larger of a and b.
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// countJunk returns the number of junk entries in the scan result.
func (m *Model) countJunk() int {
	if m.result == nil {
		return 0
	}
	c := 0
	for _, e := range m.result.Entries {
		if e.Category == analyzer.CategoryJunk {
			c++
		}
	}
	return c
}

// junkBytes returns the total size of junk entries in bytes.
func (m *Model) junkBytes() int64 {
	if m.result == nil {
		return 0
	}
	var b int64
	for _, e := range m.result.Entries {
		if e.Category == analyzer.CategoryJunk {
			b += e.Size
		}
	}
	return b
}

// emptyCount returns the number of zero-sized entries.
func (m *Model) emptyCount() int {
	if m.result == nil {
		return 0
	}
	c := 0
	for _, e := range m.result.Entries {
		if e.Size == 0 {
			c++
		}
	}
	return c
}

// cacheBytes returns the total size of aggregated cache directories in bytes.
func (m *Model) cacheBytes() int64 {
	if m.result == nil {
		return 0
	}
	var b int64
	for _, d := range m.result.CacheDirs {
		b += d.Size
	}
	return b
}

// wastedDuplicateBytes returns the total space wasted by duplicate groups.
func (m *Model) wastedDuplicateBytes() int64 {
	if m.result == nil {
		return 0
	}
	var b int64
	for _, g := range m.result.Groups {
		b += g.Wasted
	}
	return b
}
