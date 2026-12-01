package tui

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbletea"
	"godiskcleaner/internal/analyzer"
)

type progressTickMsg struct{}

func (m *Model) Init() tea.Cmd {
	if m.picking {
		return m.pickerInit()
	}
	return tea.Batch(m.startScan(), m.tickCmd())
}

func (m *Model) startScan() tea.Cmd {
	m.scanning = true
	m.status = "Scanning..."
	m.result = nil
	m.prog = &progressState{}
	m.cursor = 0
	m.clearSelection()
	m.dirDeleteArmed = false

	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel

	opts := m.opts
	prog := m.prog

	return func() tea.Msg {
		res, err := analyzer.Scan(ctx, opts, prog.set)
		if err != nil {
			return ScanErrMsg{Err: err}
		}
		return ScanDoneMsg{Result: res}
	}
}

func (m *Model) tickCmd() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg {
		return progressTickMsg{}
	})
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 {
			m.width = msg.Width
		}
		if msg.Height > 0 {
			m.height = msg.Height
		}
		return m, nil

	case dirsMsg:
		return m.handleDirsMsg(msg)

	case progressTickMsg:
		m.progress = m.prog.get()
		if m.scanning {
			m.spin++
			return m, m.tickCmd()
		}
		return m, nil

	case ScanDoneMsg:
		m.scanning = false
		if msg.Result != nil {
			m.result = msg.Result
			m.progress = analyzer.Progress{
				Phase: analyzer.PhaseDone,
				Files: m.result.Stats.Files,
				Dirs:  m.result.Stats.Dirs,
				Bytes: m.result.Stats.Bytes,
			}
			m.status = fmt.Sprintf("Scan complete: %d files, %d dirs, %d bytes", m.result.Stats.Files, m.result.Stats.Dirs, m.result.Stats.Bytes)
		} else {
			m.status = "Scan complete"
		}
		m.cursor = 0
		m.clearSelection()
		m.dirDeleteArmed = false
		return m, nil

	case ScanErrMsg:
		m.scanning = false
		if errors.Is(msg.Err, context.Canceled) {
			return m, nil
		}
		m.status = "Scan failed: " + msg.Err.Error()
		return m, nil

	case DeleteDoneMsg:
		m.deleting = false
		m.dirDeleteArmed = false
		m.applyDeletion(msg.Report)
		m.status = fmt.Sprintf("Deleted %d files, %d dirs; freed %s; failures: %d", msg.Report.FilesDeleted, msg.Report.DirsDeleted, formatBytes(msg.Report.BytesFreed), len(msg.Report.Failures))
		return m, nil

	case tea.MouseMsg:
		switch msg.Action {
		case tea.MouseActionPress:
			switch msg.Button {
			case tea.MouseButtonWheelUp:
				m.moveCursor(-3)
			case tea.MouseButtonWheelDown:
				m.moveCursor(3)
			}
		}
		return m, nil

	case tea.KeyMsg:
		key := msg.String()
		if m.picking {
			return m.updatePicker(key)
		}
		if m.help {
			if key == "?" || key == "esc" {
				m.help = false
			}
			if key == "q" || key == "ctrl+c" {
				return m, tea.Quit
			}
			m.help = false
			return m, nil
		}

		if m.confirming {
			switch key {
			case "y":
				if len(m.selectedDirs) > 0 && !m.dirDeleteArmed {
					m.dirDeleteArmed = true
					m.status = fmt.Sprintf("Recursive directory deletion: press y again to delete %d dir(s)", len(m.selectedDirs))
					return m, nil
				}
				m.confirming = false
				m.dirDeleteArmed = false
				m.deleting = true
				m.status = "Deleting..."
				return m, m.deleteCmd()
			case "n", "esc":
				m.confirming = false
				m.dirDeleteArmed = false
				m.status = "Delete cancelled"
			case "q", "ctrl+c":
				return m, tea.Quit
			}
			return m, nil
		}

		if m.deleting {
			if key == "q" || key == "ctrl+c" {
				return m, tea.Quit
			}
			return m, nil
		}

		// Normal mode: navigation, selection and deletion shortcuts.
		if key == "q" || key == "ctrl+c" {
			if m.cancel != nil {
				m.cancel()
			}
			return m, tea.Quit
		}
		if key == "?" {
			m.help = true
			return m, nil
		}
		if key == "esc" {
			m.status = ""
			return m, nil
		}

		switch key {
		case "tab":
			m.SetActiveTab(Tab((int(m.tab) + 1) % 5))
		case "right", "l":
			m.SetActiveTab(Tab((int(m.tab) + 1) % 5))
		case "shift+tab", "left", "h":
			m.SetActiveTab(Tab((int(m.tab) + 4) % 5))
		}

		if len(key) > 0 {
			if key[0] >= '1' && key[0] <= '5' {
				m.SetActiveTab(Tab(int(key[0] - '1')))
			}
		}

		switch key {
		case "up", "k":
			m.moveCursor(-1)
		case "down", "j":
			m.moveCursor(1)
		case "pgup":
			m.moveCursor(-10)
		case "pgdown":
			m.moveCursor(10)
		case "home":
			m.moveCursor(-len(m.Rows()))
		case "end":
			m.moveCursor(len(m.Rows()))
		case " ":
			m.toggleSelected()
		case "a":
			m.selectAll()
		case "A":
			m.clearSelection()
		case "L":
			m.selectLowRisk()
		case "x":
			m.toggleGroupAtCursor()
		case "d", "delete":
			if m.SelectedCount() > 0 {
				m.confirming = true
				m.dirDeleteArmed = false
				if len(m.selectedDirs) > 0 {
					m.status = fmt.Sprintf("Confirm deletion: %d file(s) + %d cache dir(s)", len(m.selectedFiles), len(m.selectedDirs))
				} else {
					m.status = "Confirm deletion"
				}
			} else {
				m.status = "Nothing selected"
			}
		case "r":
			if m.scanning {
				m.status = "Scan already running"
			} else {
				return m, m.startScan()
			}
		}

		return m, nil

	default:
		return m, nil
	}
}
