package tui

import (
	"context"
	"sort"
	"sync"

	"godiskcleaner/internal/analyzer"
)

// Tab represents the current view in the TUI.
type Tab int

const (
	TabOverview Tab = iota
	TabCache
	TabDuplicates
	TabJunk
	TabErrors
)

// String returns the string representation of a Tab.
func (t Tab) String() string {
	switch t {
	case TabOverview:
		return "overview"
	case TabCache:
		return "cache"
	case TabDuplicates:
		return "duplicates"
	case TabJunk:
		return "junk"
	case TabErrors:
		return "errors"
	default:
		return "overview"
	}
}

// RowKind identifies the type of row in the TUI table.
type RowKind int

const (
	RowGroup RowKind = iota
	RowDuplicate
	RowCache
	RowJunk
	RowEmpty
	RowError
)

// String returns the string representation of a RowKind.
func (k RowKind) String() string {
	switch k {
	case RowGroup:
		return "group"
	case RowDuplicate:
		return "duplicate"
	case RowCache:
		return "cache"
	case RowJunk:
		return "junk"
	case RowEmpty:
		return "empty"
	case RowError:
		return "error"
	default:
		return "group"
	}
}

// Row represents a single row in the TUI table.
type Row struct {
	Label      string
	Path       string
	App        string
	Size       int64
	Risk       analyzer.Risk
	Selectable bool
	Selected   bool
	Keep       bool
	Kind       RowKind
	GroupID    string
}

// ScanDoneMsg is sent when a scan completes successfully.
type ScanDoneMsg struct{ Result *analyzer.Result }

// ScanErrMsg is sent when a scan fails with an error.
type ScanErrMsg struct{ Err error }

// DeleteDoneMsg is sent when a deletion operation finishes.
type DeleteDoneMsg struct{ Report analyzer.DeleteReport }

// ProgressMsg is sent to update the progress bar and status line.
type ProgressMsg struct{ Progress analyzer.Progress }

// progressState holds the current progress with a mutex for thread safety.
type progressState struct {
	mu sync.Mutex
	p  analyzer.Progress
}

// set stores the new progress value.
func (s *progressState) set(p analyzer.Progress) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.p = p
}

// get returns the current progress value.
func (s *progressState) get() analyzer.Progress {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.p
}

// Model represents the application state for the Bubble Tea TUI.
type Model struct {
	root           string
	opts           analyzer.Options
	width, height  int
	tab            Tab
	cursor         int
	scanning       bool
	deleting       bool
	confirming     bool
	dirDeleteArmed bool
	help           bool
	result         *analyzer.Result
	status         string
	progress       analyzer.Progress
	prog           *progressState
	cancel         context.CancelFunc
	selectedFiles  map[string]bool
	selectedDirs   map[string]bool
	spin           int
	picking        bool
	pickPath       string
	pickEntries    []pickerEntry
	pickCursor     int
	pickErr        error
}

// New initializes a new Model instance.
func New(root string, opts analyzer.Options) *Model {
	if opts.Root == "" {
		opts.Root = root
	}
	return &Model{
		root:          opts.Root,
		opts:          opts,
		tab:           TabOverview,
		prog:          &progressState{},
		selectedFiles: make(map[string]bool),
		selectedDirs:  make(map[string]bool),
		status:        "",
	}
}

// ActiveTab returns the current active tab.
func (m *Model) ActiveTab() Tab {
	return m.tab
}

// SetActiveTab sets the active tab and resets the cursor.
func (m *Model) SetActiveTab(t Tab) {
	if t < TabOverview || t > TabErrors {
		t = TabOverview
	}
	m.tab = t
	m.cursor = 0
}

// Cursor returns the current cursor position.
func (m *Model) Cursor() int {
	return m.cursor
}

// SelectedCount returns the number of selected files and directories.
func (m *Model) SelectedCount() int {
	return len(m.selectedFiles) + len(m.selectedDirs)
}

// SelectedPaths returns a sorted list of all selected paths.
func (m *Model) SelectedPaths() []string {
	paths := make([]string, 0, len(m.selectedFiles)+len(m.selectedDirs))
	for p := range m.selectedFiles {
		paths = append(paths, p)
	}
	for p := range m.selectedDirs {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	return paths
}

// Scanning returns whether the model is scanning.
func (m *Model) Scanning() bool {
	return m.scanning
}

// Deleting returns whether the model is deleting.
func (m *Model) Deleting() bool {
	return m.deleting
}

// Confirming returns whether the model is confirming a deletion.
func (m *Model) Confirming() bool {
	return m.confirming
}

// StatusLine returns the current status line.
func (m *Model) StatusLine() string {
	return m.status
}

// Result returns the scan result.
func (m *Model) Result() *analyzer.Result {
	return m.result
}

// Progress returns the current progress.
func (m *Model) Progress() analyzer.Progress {
	return m.progress
}

// HelpVisible returns whether help is visible.
func (m *Model) HelpVisible() bool {
	return m.help
}
