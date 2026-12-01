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
- Interactive directory picker on startup when no path is given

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

Without arguments the app opens an interactive directory picker (starting at your
home directory): `↑/↓` to move, `enter` to open a folder, `backspace`/`h` to go up,
`s` to start scanning the folder shown.

```bash
./godiskcleaner                      # directory picker
./godiskcleaner -path ~/Downloads    # scan a folder directly
./godiskcleaner /some/dir            # same, positional argument
./godiskcleaner -pick -path ~/work   # force the picker, starting at ~/work
./godiskcleaner -min-size 1048576 ~  # only consider duplicates >= 1 MiB
```

`-path` sets the scan root and skips the picker; `-pick` always shows the picker;
`-min-size` is the minimum size (bytes) for a file to be considered as a duplicate
candidate (default 4096).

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

## Recommendations

- Point the scan at concrete directories (`~/Downloads`, `~/.cache`, a project
  folder) instead of your whole home directory; scanning `/` or `~` can take a
  long time and surfaces files you probably should not touch.
- Read the risk colours before deleting. `LOW` means "usually safe to regenerate",
  not "a backup is unnecessary": caches belong to running applications.
- `L` selects low-risk **files** only. Cache directories must be selected manually
  and are deleted recursively only after a second confirmation.
- Never delete other applications' config/state directories to free space; use the
  application's own cache-clearing command where possible.
- Deletions are permanent (no trash). Make a backup first if the folder contains
  anything you cannot recreate.
- Start with a higher `-min-size` (e.g. `1048576`) to cut duplicate noise, then
  lower it once the results look sane.
- Do not run the cleaner on a directory that is being actively written to
  (package installs, builds, database files); results may be inconsistent.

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

## Credits

Vibecoded with DeepSeek API and gpt-oss-20b.
