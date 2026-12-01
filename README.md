# godiskcleaner

## Description

Go terminal UI that finds **reclaimable disk space** — junk files, cache directories, empty files and **duplicate files**; **hardlinks are counted once** and **symlinks are never followed, hashed or deleted**.

## Features

- Disk scan with live progress
- Tabs: Overview / Cache / Duplicates / Junk / Errors
- Duplicate detection: size prefilter then SHA‑256, keeper suggestion (oldest mtime)
- Junk detection by glob patterns
- Cache directory detection by basename (node_modules, .cache, __pycache__, .gradle, .m2, .npm, .yarn, .pnpm-store, Trash, etc.)
- Empty‑file detection
- Interactive selection and safe deletion with confirmation
- Configurable minimum duplicate size
- Color-coded deletion-risk level per item (green = low, yellow = medium, red = high)
- Originating application/program shown for every file and cache directory

## Requirements

- **Linux** (any Go-supported Linux architecture). The scanner deduplicates hardlinks
  through `syscall.Stat_t`, so `internal/analyzer/inode_linux.go` is Linux-only.
- **Go 1.24+** to build from source. The compiled binary is self-contained and has
  no runtime dependencies.
- An ANSI-capable terminal (256 colors recommended) for the TUI.

## Dependencies

Direct Go dependencies (all vendored in `vendor/`, so the build works offline):

| Module | Version | Purpose |
| --- | --- | --- |
| [`github.com/charmbracelet/bubbletea`](https://github.com/charmbracelet/bubbletea) | v1.3.10 | TUI runtime: Elm-style model/update/view, keyboard and mouse input, alternate screen |
| [`github.com/charmbracelet/lipgloss`](https://github.com/charmbracelet/lipgloss) | v1.1.0 | layout, rounded borders and colors |
| [`github.com/charmbracelet/x/ansi`](https://github.com/charmbracelet/x/ansi) | v0.10.1 | ANSI-aware string width measurement and truncation |

The remaining modules in `go.mod` (`charmbracelet/x/term`, `charmbracelet/x/cellbuf`,
`charmbracelet/colorprofile`, `muesli/termenv`, `mattn/go-runewidth`,
`golang.org/x/sys`, `golang.org/x/text`, …) are indirect transitive dependencies of
the Charmbracelet packages and are vendored as well.

## Build

```bash
go build -o godiskcleaner .
```

## Run

```bash
./godiskcleaner
./godiskcleaner -path ~ -min-size 1048576
./godiskcleaner /some/dir
```

By default the scan root is your home directory. `-path` sets it explicitly and a
positional argument works too; `-min-size` is the minimum size (bytes) for a file
to be considered as a duplicate candidate (default 4096).

## Keys

- q quit
- ? help
- tab/l/right next tab
- shift+tab/h/left prev tab
- 1‑5 tabs
- up/k down/j move
- pgup/pgdown page
- space toggle selection
- a select all
- A clear selection
- L select all low-risk items (media duplicates and keepers are skipped)
- x toggle duplicate group
- d delete selected (y confirm, n/esc cancel)
- r rescan

## Safety

- Symlinks ignored
- Deletion only inside scanned root, requires confirmation
- `L` selects low-risk **files only**; cache directories are never selected automatically
- `node_modules` and `.pnpm-store` are treated as HIGH risk: deleting them breaks installed
  projects and plugins until they are reinstalled
- Deleting cache directories requires a second confirmation (`y` twice)
- Directories containing symlinks or special files are refused by the deleter, so a
  dependency tree cannot be left half-destroyed
- Cache directories removed bottom‑up
- Failed deletions reported in status

## Risk levels

Deletion risk is inferred from the item kind and its path:

- **LOW** (green) — junk and empty files, duplicates inside cache/build directories (reinstallable), known cache directories (browser, package manager, build caches, node_modules)
- **MEDIUM** (yellow) — duplicate files in regular project/user directories, unrecognized cache directories, system Trash
- **HIGH** (red) — duplicate files inside Documents / Desktop / Pictures / Videos / Music / Downloads

The originating application is inferred from path segments (e.g. `~/.cache/mozilla/...` → Firefox, `.../node_modules/...` → Node.js, `~/.config/Code/...` → VS Code, `~/.cache/pip` → pip). Unknown locations are reported as `User files`.

## Layout and mouse

- Main panel and hint panel are drawn with rounded borders; hints sit at the very bottom.
- The title line shows a scan progress bar (animated while walking, determinate while hashing).
- The scan status / result line is shown at the bottom of the main panel.
- Mouse wheel scrolls the list with the same cursor movement as the arrow keys.

## Tests

```bash
go test ./...
```

## License

MIT — see [LICENSE](LICENSE).
