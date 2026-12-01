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
	pathFlag := flag.String("path", "", "root directory to scan")
	minSizeFlag := flag.Int64("min-size", -1, "minimum duplicate size in bytes")
	flag.Parse()

	if *pathFlag == "" {
		if home, err := os.UserHomeDir(); err == nil {
			*pathFlag = home
		} else {
			*pathFlag = "."
		}
	}

	args := flag.Args()
	if len(args) > 1 {
		fmt.Fprintln(os.Stderr, "usage: godiskcleaner [-path DIR] [-min-size BYTES] [DIR]")
		os.Exit(2)
	}
	if len(args) == 1 {
		*pathFlag = args[0]
	}

	root := *pathFlag
	fi, err := os.Stat(root)
	if err != nil || !fi.IsDir() {
		fmt.Fprintf(os.Stderr, "godiskcleaner: %s: not a directory\n", root)
		os.Exit(2)
	}

	opts := analyzer.DefaultOptions(root)
	if *minSizeFlag >= 0 {
		opts.MinDuplicateSize = *minSizeFlag
	}

	p := tea.NewProgram(tui.New(root, opts), tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
