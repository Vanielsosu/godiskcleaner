package tui

import (
	"context"
	"fmt"
	"sort"

	"github.com/charmbracelet/bubbletea"
	"godiskcleaner/internal/analyzer"
)

// Rows returns the rows of the active tab, rebuilt on every call.
func (m *Model) Rows() []Row {
	if m.tab == TabOverview {
		return nil
	}

	if m.result == nil {
		return nil
	}

	switch m.tab {
	case TabCache:
		var rows []Row
		for _, c := range m.result.CacheDirs {
			rows = append(rows, Row{
				Label:      fmt.Sprintf("%s  %s", formatBytes(c.Size), c.Path),
				Path:       c.Path,
				App:        analyzer.AppFor(c.Path),
				Size:       c.Size,
				Risk:       analyzer.RiskForCacheDir(c.Path),
				Selectable: true,
				Selected:   m.selectedDirs[c.Path],
				Kind:       RowCache,
			})
		}
		return rows

	case TabDuplicates:
		var rows []Row
		for _, g := range m.result.Groups {
			rows = append(rows, Row{
				Label:   fmt.Sprintf("%s · %d copies · %s each · wasted %s", g.ID, len(g.Paths), formatBytes(g.Size), formatBytes(g.Wasted)),
				Risk:    groupRisk(g),
				Kind:    RowGroup,
				GroupID: g.ID,
			})
			for _, path := range g.Paths {
				rows = append(rows, Row{
					Label:      path,
					Path:       path,
					App:        analyzer.AppFor(path),
					Size:       g.Size,
					Risk:       analyzer.RiskForEntry(path, analyzer.CategoryDuplicate),
					Selectable: true,
					Selected:   m.selectedFiles[path],
					Keep:       path == g.KeepPath,
					Kind:       RowDuplicate,
					GroupID:    g.ID,
				})
			}
		}
		return rows

	case TabJunk:
		var rows []Row
		for _, e := range m.result.Entries {
			if e.Category != analyzer.CategoryDuplicate {
				kind := RowJunk
				if e.Category != analyzer.CategoryJunk {
					kind = RowEmpty
				}
				rows = append(rows, Row{
					Label:      e.Path,
					Path:       e.Path,
					App:        analyzer.AppFor(e.Path),
					Size:       e.Size,
					Risk:       analyzer.RiskForEntry(e.Path, e.Category),
					Selectable: true,
					Selected:   m.selectedFiles[e.Path],
					Kind:       kind,
				})
			}
		}
		return rows

	case TabErrors:
		var rows []Row
		for _, e := range m.result.Errors {
			rows = append(rows, Row{
				Label: e.Path + ": " + e.Err,
				Path:  e.Path,
				Kind:  RowError,
			})
		}
		return rows

	default:
		return nil
	}
}

func groupRisk(g analyzer.DuplicateGroup) analyzer.Risk {
	risk := analyzer.RiskLow
	for _, p := range g.Paths {
		if r := analyzer.RiskForEntry(p, analyzer.CategoryDuplicate); r > risk {
			risk = r
		}
	}
	return risk
}

func (m *Model) resetCursor() {
	rows := m.Rows()
	idx := -1
	for i, r := range rows {
		if r.Selectable {
			idx = i
			break
		}
	}
	if idx == -1 {
		m.cursor = 0
	} else {
		m.cursor = idx
	}
}

func (m *Model) clampCursor() {
	rows := m.Rows()
	if len(rows) == 0 {
		m.cursor = 0
		return
	}

	if m.cursor < 0 {
		m.cursor = 0
	} else if m.cursor >= len(rows) {
		m.cursor = len(rows) - 1
	}

	currentRow := rows[m.cursor]
	if !currentRow.Selectable {
		idx := -1
		// search forward
		for i := m.cursor; i < len(rows); i++ {
			if rows[i].Selectable {
				idx = i
				break
			}
		}
		if idx != -1 {
			m.cursor = idx
			return
		}
		// search backward
		for i := m.cursor; i >= 0; i-- {
			if rows[i].Selectable {
				idx = i
				break
			}
		}
		if idx != -1 {
			m.cursor = idx
			return
		}
		m.cursor = 0
	}
}

func (m *Model) moveCursor(delta int) {
	rows := m.Rows()
	if len(rows) == 0 {
		return
	}

	if delta > 0 {
		for i := 0; i < delta; i++ {
			next := m.cursor + 1
			if next < len(rows) && rows[next].Selectable {
				m.cursor = next
			} else if next >= len(rows) {
				break
			}
		}
	} else if delta < 0 {
		for i := 0; i > delta; i-- {
			prev := m.cursor - 1
			if prev >= 0 && rows[prev].Selectable {
				m.cursor = prev
			} else if prev < 0 {
				break
			}
		}
	}
}

func (m *Model) toggleSelected() {
	rows := m.Rows()
	if m.cursor < 0 || m.cursor >= len(rows) {
		return
	}
	row := rows[m.cursor]
	if row.Selectable {
		if row.Kind == RowCache {
			if m.selectedDirs[row.Path] {
				delete(m.selectedDirs, row.Path)
			} else {
				m.selectedDirs[row.Path] = true
			}
		} else {
			if m.selectedFiles[row.Path] {
				delete(m.selectedFiles, row.Path)
			} else {
				m.selectedFiles[row.Path] = true
			}
		}
	}
}

func (m *Model) selectAll() {
	rows := m.Rows()
	for _, r := range rows {
		if r.Selectable {
			if r.Kind == RowCache {
				m.selectedDirs[r.Path] = true
			} else {
				m.selectedFiles[r.Path] = true
			}
		}
	}
}

// selectLowRisk selects every LOW-risk regular file on the current tab.
// Cache directories are never selected automatically: they are removed
// recursively and can break installed applications or project dependencies.
// Media-format duplicates and keeper copies are skipped as well.
func (m *Model) selectLowRisk() {
	rows := m.Rows()
	for _, r := range rows {
		if !r.Selectable || r.Risk != analyzer.RiskLow || r.Kind == RowCache {
			continue
		}
		if r.Kind == RowDuplicate && (r.Keep || analyzer.IsMedia(r.Path)) {
			continue
		}
		m.selectedFiles[r.Path] = true
	}
	m.status = fmt.Sprintf("Selected %d low-risk file(s); cache dirs need manual selection", m.SelectedCount())
}

func (m *Model) clearSelection() {
	m.selectedFiles = make(map[string]bool)
	m.selectedDirs = make(map[string]bool)
}

func (m *Model) toggleGroupAtCursor() {
	rows := m.Rows()
	if m.cursor < 0 || m.cursor >= len(rows) {
		return
	}
	row := rows[m.cursor]
	if row.GroupID == "" {
		return
	}

	var group *analyzer.DuplicateGroup
	for _, g := range m.result.Groups {
		if g.ID == row.GroupID {
			group = &g
			break
		}
	}

	if group != nil {
		allSelected := true
		for _, p := range group.Paths {
			if p == group.KeepPath {
				continue
			}
			if !m.selectedFiles[p] {
				allSelected = false
				break
			}
		}

		for _, p := range group.Paths {
			if p == group.KeepPath {
				continue
			}
			if allSelected {
				delete(m.selectedFiles, p)
			} else {
				m.selectedFiles[p] = true
			}
		}
	}
}

func (m *Model) selectedBytes() int64 {
	if m.result == nil {
		return 0
	}
	var total int64
	for _, c := range m.result.CacheDirs {
		if m.selectedDirs[c.Path] {
			total += c.Size
		}
	}
	for _, e := range m.result.Entries {
		if e.Category != analyzer.CategoryDuplicate && m.selectedFiles[e.Path] {
			total += e.Size
		}
	}
	for _, g := range m.result.Groups {
		for _, p := range g.Paths {
			if m.selectedFiles[p] {
				total += g.Size
			}
		}
	}
	return total
}

func (m *Model) deleteCmd() tea.Cmd {
	var sortedFiles []string
	for p := range m.selectedFiles {
		sortedFiles = append(sortedFiles, p)
	}
	sort.Strings(sortedFiles)

	var sortedDirs []string
	for p := range m.selectedDirs {
		sortedDirs = append(sortedDirs, p)
	}
	sort.Strings(sortedDirs)

	req := analyzer.DeleteRequest{
		Files: sortedFiles,
		Dirs:  sortedDirs,
	}

	root := m.root
	if m.result != nil {
		root = m.result.Root
	}

	return func() tea.Msg {
		report := analyzer.Delete(context.Background(), root, req)
		return DeleteDoneMsg{Report: report}
	}
}

func (m *Model) applyDeletion(report analyzer.DeleteReport) {
	failed := make(map[string]bool)
	for _, f := range report.Failures {
		failed[f.Path] = true
	}

	removed := make(map[string]bool)
	for p := range m.selectedFiles {
		if !failed[p] {
			removed[p] = true
		}
	}
	for p := range m.selectedDirs {
		if !failed[p] {
			removed[p] = true
		}
	}

	if m.result == nil {
		for p := range removed {
			delete(m.selectedFiles, p)
			delete(m.selectedDirs, p)
		}
		m.clampCursor()
		return
	}

	newEntries := make([]analyzer.Entry, 0)
	for _, e := range m.result.Entries {
		if !removed[e.Path] {
			newEntries = append(newEntries, e)
		}
	}
	m.result.Entries = newEntries

	newCacheDirs := make([]analyzer.CacheDir, 0)
	for _, c := range m.result.CacheDirs {
		if !removed[c.Path] {
			newCacheDirs = append(newCacheDirs, c)
		}
	}
	m.result.CacheDirs = newCacheDirs

	var newGroups []analyzer.DuplicateGroup
	for _, g := range m.result.Groups {
		newPaths := make([]string, 0)
		for _, p := range g.Paths {
			if !removed[p] {
				newPaths = append(newPaths, p)
			}
		}

		if len(newPaths) >= 2 {
			g.Paths = newPaths
			if removed[g.KeepPath] {
				sort.Strings(g.Paths)
				g.KeepPath = g.Paths[0]
			}
			g.Wasted = g.Size * int64(len(g.Paths)-1)
			newGroups = append(newGroups, g)
		}
	}
	m.result.Groups = newGroups

	var totalWasted int64
	for _, g := range m.result.Groups {
		totalWasted += g.Wasted
	}
	m.result.WastedBytes = totalWasted

	for p := range removed {
		delete(m.selectedFiles, p)
		delete(m.selectedDirs, p)
	}
	m.clampCursor()
}
