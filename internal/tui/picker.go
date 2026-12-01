package tui

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"godiskcleaner/internal/analyzer"
)

// pickerEntry is one directory row in the startup picker.
type pickerEntry struct {
	name string
	path string
	up   bool
}

// dirsMsg delivers the contents of a directory to the picker.
type dirsMsg struct {
	path    string
	entries []pickerEntry
	err     error
}

// NewPicker returns a model that starts with an interactive directory picker
// instead of scanning immediately.
func NewPicker(startDir string, opts analyzer.Options) *Model {
	abs, err := filepath.Abs(startDir)
	if err != nil {
		abs = startDir
	}
	m := New(abs, opts)
	m.picking = true
	m.pickPath = abs
	return m
}

// pickerInit loads the initial directory listing.
func (m *Model) pickerInit() tea.Cmd {
	return readDirCmd(m.pickPath)
}

// readDirCmd lists the subdirectories of path. Files and symlinks are ignored
// so the user can only pick a real directory as the scan root.
func readDirCmd(path string) tea.Cmd {
	return func() tea.Msg {
		entries, err := os.ReadDir(path)
		if err != nil {
			return dirsMsg{path: path, err: err}
		}
		var dirs []pickerEntry
		if parent := filepath.Dir(path); parent != path {
			dirs = append(dirs, pickerEntry{name: "..", path: parent, up: true})
		}
		var sub []pickerEntry
		for _, e := range entries {
			if !e.IsDir() || e.Type()&os.ModeSymlink != 0 {
				continue
			}
			sub = append(sub, pickerEntry{name: e.Name(), path: filepath.Join(path, e.Name())})
		}
		sort.Slice(sub, func(i, j int) bool {
			return strings.ToLower(sub[i].name) < strings.ToLower(sub[j].name)
		})
		dirs = append(dirs, sub...)
		return dirsMsg{path: path, entries: dirs}
	}
}

// handleDirsMsg stores a directory listing in the picker.
func (m *Model) handleDirsMsg(msg dirsMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.pickErr = msg.err
		return m, nil
	}
	m.pickPath = msg.path
	m.pickEntries = msg.entries
	m.pickCursor = 0
	m.pickErr = nil
	return m, nil
}

// startPickedScan starts scanning the directory currently shown in the picker.
func (m *Model) startPickedScan() tea.Cmd {
	m.picking = false
	m.root = m.pickPath
	m.opts.Root = m.pickPath
	return tea.Batch(m.startScan(), m.tickCmd())
}

// updatePicker handles a key press while the directory picker is active.
func (m *Model) updatePicker(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q", "ctrl+c", "esc":
		return m, tea.Quit
	case "up", "k":
		m.pickMove(-1)
	case "down", "j":
		m.pickMove(1)
	case "enter":
		if len(m.pickEntries) == 0 {
			return m, nil
		}
		return m, readDirCmd(m.pickEntries[m.pickCursor].path)
	case "backspace", "left", "h":
		if parent := filepath.Dir(m.pickPath); parent != m.pickPath {
			return m, readDirCmd(parent)
		}
	case "s", " ":
		return m, m.startPickedScan()
	}
	return m, nil
}

// pickMove moves the picker cursor by delta, clamped to the entry range.
func (m *Model) pickMove(delta int) {
	if len(m.pickEntries) == 0 {
		return
	}
	m.pickCursor += delta
	if m.pickCursor < 0 {
		m.pickCursor = 0
	}
	if m.pickCursor >= len(m.pickEntries) {
		m.pickCursor = len(m.pickEntries) - 1
	}
}

// pickerHeaderView renders the picker title and the current directory path.
func (m *Model) pickerHeaderView(w int) string {
	title := lipgloss.NewStyle().Bold(true).Render("godiskcleaner")
	return title + "\n" + dimStyle.Render(truncLine(m.pickPath, maxInt(w-2, 4)))
}

// pickerView renders the list of subdirectories for the picker.
func (m *Model) pickerView(w, h int) string {
	var lines []string
	if m.pickErr != nil {
		lines = append(lines, "  error: "+m.pickErr.Error())
	}
	if len(m.pickEntries) == 0 && len(lines) == 0 {
		lines = append(lines, "  (no subdirectories)")
	}
	start := 0
	if m.pickCursor >= h {
		start = m.pickCursor - h + 1
	}
	for i := start; i < len(m.pickEntries) && len(lines) < h; i++ {
		e := m.pickEntries[i]
		prefix := "  "
		if i == m.pickCursor {
			prefix = "> "
		}
		label := e.name
		if !e.up {
			label += "/"
		}
		lines = append(lines, truncLine(prefix+label, w))
	}
	return strings.Join(lines, "\n")
}

// pickerHintLines renders the key hints shown under the picker.
func (m *Model) pickerHintLines(w int) []string {
	line1 := "↑/↓ move · enter open folder · backspace/h up · s scan this folder · q quit"
	line2 := "Only real directories are listed; symlinks are never followed."
	return []string{truncLine(line1, w), truncLine(line2, w)}
}
