package analyzer

import (
	"path/filepath"
	"strings"
)

// mediaExtensions lists lowercase file extensions (with leading dot) treated
// as media formats: images, video and audio.
var mediaExtensions = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".bmp": true,
	".tif": true, ".tiff": true, ".webp": true, ".heic": true, ".heif": true,
	".avif": true, ".svg": true, ".ico": true,
	".mp4": true, ".m4v": true, ".mkv": true, ".avi": true, ".mov": true,
	".wmv": true, ".flv": true, ".webm": true,
	".mp3": true, ".wav": true, ".flac": true, ".aac": true, ".ogg": true,
	".m4a": true, ".opus": true,
}

// IsMedia reports whether path has a known media file extension.
func IsMedia(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext != "" && mediaExtensions[ext]
}
