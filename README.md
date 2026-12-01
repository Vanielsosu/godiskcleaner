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
