package analyzer

import (
	"path/filepath"
	"strings"
)

// Risk estimates how dangerous it is to delete a reclaimable item.
type Risk int

const (
	RiskLow Risk = iota
	RiskMedium
	RiskHigh
)

// String returns the lower-case name of the risk level.
func (r Risk) String() string {
	switch r {
	case RiskLow:
		return "low"
	case RiskMedium:
		return "medium"
	case RiskHigh:
		return "high"
	}
	return "unknown"
}

// Label returns a short upper-case badge used by the TUI.
func (r Risk) Label() string {
	switch r {
	case RiskLow:
		return "LOW"
	case RiskMedium:
		return "MED"
	case RiskHigh:
		return "HIGH"
	}
	return "?"
}

// friendlyCacheNames maps cache directory names to human readable owners.
var friendlyCacheNames = map[string]string{
	"mozilla":           "Firefox",
	"google-chrome":     "Google Chrome",
	"chromium":          "Chromium",
	"microsoft-edge":    "Microsoft Edge",
	"brave":             "Brave",
	"opera":             "Opera",
	"thorium":           "Thorium",
	"pip":               "pip",
	"go-build":          "Go build cache",
	"thumbnails":        "System thumbnails",
	"fontconfig":        "fontconfig",
	"electron":          "Electron",
	"jetbrains":         "JetBrains IDE",
	"mesa_shader_cache": "Mesa shader cache",
	"nv":                "NVIDIA shader cache",
	"gpu_shader_cache":  "GPU shader cache",
}

// friendlyConfigNames maps ~/.config/<dir> names to applications.
var friendlyConfigNames = map[string]string{
	"code":            "VS Code",
	"code - oss":      "VS Code",
	"vscode":          "VS Code",
	"discord":         "Discord",
	"discordcanary":   "Discord",
	"slack":           "Slack",
	"spotify":         "Spotify",
	"telegramdesktop": "Telegram",
	"telegram":        "Telegram",
	"mozilla":         "Firefox",
	"google-chrome":   "Google Chrome",
	"chromium":        "Chromium",
}

func norm(path string) string { return strings.ToLower(filepath.ToSlash(path)) }

func hasSegment(p, seg string) bool {
	for _, part := range strings.Split(p, "/") {
		if part == seg {
			return true
		}
	}
	return false
}

// AppFor returns the application or program a file/directory most likely
// belongs to. It never touches the filesystem.
func AppFor(path string) string {
	p := norm(path)

	switch {
	case strings.Contains(p, "/.mozilla/") || strings.Contains(p, "/.cache/mozilla/"):
		return "Firefox"
	case strings.Contains(p, "/.cache/google-chrome/") || strings.Contains(p, "/.config/google-chrome/"):
		return "Google Chrome"
	case strings.Contains(p, "/.cache/chromium/") || strings.Contains(p, "/.config/chromium/"):
		return "Chromium"
	case strings.Contains(p, "/.cache/microsoft-edge/") || strings.Contains(p, "/.config/microsoft-edge/"):
		return "Microsoft Edge"
	case strings.Contains(p, "/.cache/brave/") || strings.Contains(p, "/.config/bravesoftware/"):
		return "Brave"
	case strings.Contains(p, "/.cache/opera/"):
		return "Opera"
	case strings.Contains(p, "/.cache/thorium/"):
		return "Thorium"
	case strings.Contains(p, "/.vscode/") || strings.Contains(p, "/.config/code/") || strings.Contains(p, "/.config/code - oss/"):
		return "VS Code"
	case strings.Contains(p, "/.config/discord/") || strings.Contains(p, "/.config/discordcanary/"):
		return "Discord"
	case strings.Contains(p, "/.config/slack/"):
		return "Slack"
	case strings.Contains(p, "/.config/spotify/"):
		return "Spotify"
	case strings.Contains(p, "/.local/share/telegramdesktop/") || strings.Contains(p, "/.config/telegramdesktop/"):
		return "Telegram"
	case hasSegment(p, "node_modules"):
		return "Node.js (node_modules)"
	case strings.Contains(p, "/.npm/") || strings.HasSuffix(p, "/.npm"):
		return "npm"
	case strings.Contains(p, "/.yarn/") || strings.HasSuffix(p, "/.yarn"):
		return "Yarn"
	case strings.Contains(p, ".pnpm-store"):
		return "pnpm"
	case hasSegment(p, "__pycache__"):
		return "Python"
	case hasSegment(p, ".pytest_cache"):
		return "pytest"
	case hasSegment(p, ".mypy_cache"):
		return "mypy"
	case hasSegment(p, ".ruff_cache"):
		return "Ruff"
	case hasSegment(p, ".tox"):
		return "tox"
	case hasSegment(p, ".gradle"):
		return "Gradle"
	case hasSegment(p, ".m2"):
		return "Maven"
	case hasSegment(p, ".cargo"):
		return "Cargo"
	case hasSegment(p, "trash") || strings.Contains(p, "/.trash-"):
		return "System Trash"
	}

	if i := strings.Index(p, "/.cache/"); i >= 0 {
		rest := p[i+len("/.cache/"):]
		name := strings.SplitN(rest, "/", 2)[0]
		if name != "" {
			if app, ok := friendlyCacheNames[name]; ok {
				return app
			}
			return name
		}
		return "Application cache"
	}

	if i := strings.Index(p, "/.config/"); i >= 0 {
		rest := p[i+len("/.config/"):]
		name := strings.SplitN(rest, "/", 2)[0]
		if name != "" {
			if app, ok := friendlyConfigNames[name]; ok {
				return app
			}
			return name
		}
	}

	if i := strings.Index(p, "/.local/share/"); i >= 0 {
		rest := p[i+len("/.local/share/"):]
		name := strings.SplitN(rest, "/", 2)[0]
		if name != "" {
			if app, ok := friendlyConfigNames[name]; ok {
				return app
			}
			return name
		}
	}

	base := filepath.Base(p)
	switch base {
	case "gpucache", "code cache", "shadercache", "grshadercache", "dawncache":
		return "Chromium/Electron app"
	case "cache":
		return "Application cache"
	case "trash":
		return "System Trash"
	}
	return "User files"
}

// isCacheLocation reports whether path lies inside a known cache directory.
func isCacheLocation(path string) bool {
	p := norm(path)
	base := filepath.Base(p)
	for _, name := range defaultCacheDirNames {
		n := strings.ToLower(name)
		if base == n || strings.Contains(p, "/"+n+"/") {
			return true
		}
	}
	return false
}

// RiskForEntry estimates deletion risk for a regular-file entry.
func RiskForEntry(path string, category Category) Risk {
	if category != CategoryDuplicate {
		return RiskLow
	}
	if isCacheLocation(path) {
		return RiskLow
	}
	p := norm(path)
	for _, seg := range []string{"/documents/", "/desktop/", "/pictures/", "/videos/", "/music/", "/downloads/"} {
		if strings.Contains(p, seg) {
			return RiskHigh
		}
	}
	return RiskMedium
}

// RiskForCacheDir estimates deletion risk for an aggregated cache directory.
// Dependency trees get the highest risk: removing node_modules or a package
// store breaks installed projects and plugins until they are reinstalled.
func RiskForCacheDir(path string) Risk {
	p := norm(path)
	if hasSegment(p, "node_modules") || hasSegment(p, ".pnpm-store") {
		return RiskHigh
	}
	if strings.Contains(p, "/.dsh/") {
		return RiskHigh
	}
	switch AppFor(path) {
	case "User files", "Application cache", "Chromium/Electron app", "System Trash":
		return RiskMedium
	}
	return RiskLow
}
