package analyzer

import "testing"

func TestIsMedia(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"a/photo.JPG", true},
		{"clip.MP4", true},
		{"song.flac", true},
		{"notes.txt", false},
		{"noext", false},
	}
	for _, c := range cases {
		if got := IsMedia(c.path); got != c.want {
			t.Errorf("IsMedia(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}
