package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"godiskcleaner/internal/analyzer"
	"godiskcleaner/internal/tui"
)

func main() {
	pathFlag := flag.String("path", "", "root directory to scan (interactive picker is shown when omitted)")
	pickFlag := flag.Bool("pick", false, "always show the interactive directory picker")
	minSizeFlag := flag.Int64("min-size", -1, "minimum duplicate size in bytes")
	flag.Parse()

	args := flag.Args()
	if len(args) > 1 {
		fmt.Fprintln(os.Stderr, "usage: godiskcleaner [-path DIR] [-min-size BYTES] [-pick] [DIR]")
		os.Exit(2)
	}
	if len(args) == 1 {
		*pathFlag = args[0]
	}

	startDir := *pathFlag
	if startDir == "" {
		if home, err := os.UserHomeDir(); err == nil {
			startDir = home
		} else {
			startDir = "."
		}
	}

	fi, err := os.Stat(startDir)
	if err != nil || !fi.IsDir() {
		fmt.Fprintf(os.Stderr, "godiskcleaner: %s: not a directory\n", startDir)
		os.Exit(2)
	}

	opts := analyzer.DefaultOptions(startDir)
	if *minSizeFlag >= 0 {
		opts.MinDuplicateSize = *minSizeFlag
	}

	var model tea.Model
	if *pathFlag == "" || *pickFlag {
		model = tui.NewPicker(startDir, opts)
	} else {
		model = tui.New(startDir, opts)
	}

	p := tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
