package settings

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitizeDownloadDir(t *testing.T) {
	abs := filepath.Join(t.TempDir(), "dl")

	cases := []struct{ in, want string }{
		{"", ""},                              // empty means "use Downloads"
		{abs, abs},                            // absolute paths are kept
		{"  " + abs + "  ", abs},              // surrounding spaces are trimmed
		{"relative/folder", ""},               // relative paths are refused
		{"~/Downloads", ""},                   // "~" is not expanded here, so refused
		{"/" + strings.Repeat("a", 2000), ""}, // absurdly long
	}
	for _, c := range cases {
		s := Default()
		s.DownloadDir = c.in
		if got := s.Sanitize().DownloadDir; got != c.want {
			t.Errorf("Sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}