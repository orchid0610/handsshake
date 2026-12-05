package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUniquePath(t *testing.T) {
	dir := t.TempDir()
	touch := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if got := uniquePath(dir, "report.pdf"); got != filepath.Join(dir, "report.pdf") {
		t.Errorf("free name must be kept, got %s", got)
	}

	touch("report.pdf")
	if got := uniquePath(dir, "report.pdf"); got != filepath.Join(dir, "report (1).pdf") {
		t.Errorf("got %s", got)
	}

	touch("report (1).pdf")
	if got := uniquePath(dir, "report.pdf"); got != filepath.Join(dir, "report (2).pdf") {
		t.Errorf("got %s", got)
	}

	// a dotfile is a name, not an extension
	touch(".env")
	if got := uniquePath(dir, ".env"); got != filepath.Join(dir, ".env (1)") {
		t.Errorf("got %s", got)
	}

	// a folder blocks a name just like a file does
	if err := os.Mkdir(filepath.Join(dir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := uniquePath(dir, "docs"); got != filepath.Join(dir, "docs (1)") {
		t.Errorf("got %s", got)
	}
}