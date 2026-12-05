package sshconn

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// The in-process SFTP server works on the local filesystem, so "remote" paths
// in these tests are simply other folders under t.TempDir().

func writeFile(t *testing.T, p, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSFTPFileRoundTrip(t *testing.T) {
	_, fs := dialSFTPTest(t)
	work := t.TempDir()

	data := bytes.Repeat([]byte("0123456789abcdef"), 100_000) // 1.6 MB
	src := filepath.Join(work, "src.bin")
	if err := os.WriteFile(src, data, 0o644); err != nil {
		t.Fatal(err)
	}

	var last, total int64
	progress := func(done, tot int64) {
		if done < last {
			t.Errorf("progress went backwards: %d after %d", done, last)
		}
		last, total = done, tot
	}

	remote := filepath.Join(work, "remote.bin")
	if err := fs.Upload(context.Background(), src, remote, progress); err != nil {
		t.Fatal(err)
	}
	if last != int64(len(data)) || total != last {
		t.Errorf("upload progress ended at %d/%d, want %d", last, total, len(data))
	}
	if got := readFile(t, remote); got != string(data) {
		t.Error("uploaded content differs")
	}
	if _, err := os.Stat(remote + partSuffix); err == nil {
		t.Error("a .part file was left behind after upload")
	}

	// uploading again must replace the existing file
	writeFile(t, src, "new")
	if err := fs.Upload(context.Background(), src, remote, nil); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, remote); got != "new" {
		t.Errorf("file was not replaced: %q", got)
	}

	last, total = 0, 0
	back := filepath.Join(work, "back.bin")
	if err := fs.Download(context.Background(), remote, back, progress); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, back); got != "new" || last != 3 || total != 3 {
		t.Errorf("download: %q, progress %d/%d", got, last, total)
	}
	if _, err := os.Stat(back + partSuffix); err == nil {
		t.Error("a .part file was left behind after download")
	}
}

func TestSFTPFolderRoundTripSkipsSymlinks(t *testing.T) {
	_, fs := dialSFTPTest(t)
	work := t.TempDir()

	tree := filepath.Join(work, "tree")
	files := map[string]string{"top.txt": "1", "a/x.txt": "22", "a/b/y.txt": "333"}
	for rel, content := range files {
		writeFile(t, filepath.Join(tree, rel), content)
	}
	if err := os.MkdirAll(filepath.Join(tree, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(tree, "top.txt"), filepath.Join(tree, "link")); err != nil {
		t.Fatal(err)
	}

	check := func(root string) {
		t.Helper()
		for rel, content := range files {
			if got := readFile(t, filepath.Join(root, rel)); got != content {
				t.Errorf("%s: %q, want %q", rel, got, content)
			}
		}
		if fi, err := os.Stat(filepath.Join(root, "empty")); err != nil || !fi.IsDir() {
			t.Errorf("empty folder missing: %v", err)
		}
		if _, err := os.Lstat(filepath.Join(root, "link")); err == nil {
			t.Error("a symlink inside a folder must be skipped")
		}
	}

	var done, total int64
	progress := func(d, tot int64) { done, total = d, tot }

	remote := filepath.Join(work, "remote-tree")
	if err := fs.Upload(context.Background(), tree, remote, progress); err != nil {
		t.Fatal(err)
	}
	check(remote)
	if done != 6 || total != 6 {
		t.Errorf("upload progress %d/%d, want 6/6", done, total)
	}

	done, total = 0, 0
	back := filepath.Join(work, "back")
	if err := fs.Download(context.Background(), remote, back, progress); err != nil {
		t.Fatal(err)
	}
	check(back)
	if done != 6 || total != 6 {
		t.Errorf("download progress %d/%d, want 6/6", done, total)
	}
}

func TestSFTPCancelLeavesNoPartialFile(t *testing.T) {
	_, fs := dialSFTPTest(t)
	work := t.TempDir()

	src := filepath.Join(work, "big.bin")
	if err := os.WriteFile(src, bytes.Repeat([]byte("x"), 4<<20), 0o644); err != nil {
		t.Fatal(err)
	}

	// cancel part-way through an upload
	ctx, cancel := context.WithCancel(context.Background())
	remote := filepath.Join(work, "up.bin")
	err := fs.Upload(ctx, src, remote, func(done, _ int64) {
		if done > 1<<20 {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	for _, p := range []string{remote, remote + partSuffix} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s must not exist after a cancelled upload", p)
		}
	}

	// and part-way through a download
	ctx, cancel = context.WithCancel(context.Background())
	local := filepath.Join(work, "down.bin")
	err = fs.Download(ctx, src, local, func(done, _ int64) {
		if done > 1<<20 {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	for _, p := range []string{local, local + partSuffix} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s must not exist after a cancelled download", p)
		}
	}
}

func TestSFTPMkdirRenameChmodRemove(t *testing.T) {
	_, fs := dialSFTPTest(t)
	work := t.TempDir()

	dir := filepath.Join(work, "newdir")
	if err := fs.Mkdir(dir); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		t.Fatalf("mkdir: %v", err)
	}

	f := filepath.Join(dir, "a.txt")
	writeFile(t, f, "hi")
	g := filepath.Join(dir, "b.txt")
	if err := fs.Rename(f, g); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(f); err == nil {
		t.Error("old name still exists after rename")
	}

	if err := fs.Chmod(g, 0o600); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(g); fi.Mode().Perm() != 0o600 {
		t.Errorf("perm = %o, want 600", fi.Mode().Perm())
	}

	// Removing a folder must delete a symlink inside it as a link and never
	// touch what it points to.
	outside := filepath.Join(work, "outside")
	writeFile(t, filepath.Join(outside, "precious.txt"), "keep me")
	if err := os.Symlink(outside, filepath.Join(dir, "link-out")); err != nil {
		t.Fatal(err)
	}
	if err := fs.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Error("folder still exists after remove")
	}
	if got := readFile(t, filepath.Join(outside, "precious.txt")); got != "keep me" {
		t.Error("remove followed a symlink and damaged its target")
	}

	for _, p := range []string{"/", "", "."} {
		if err := fs.Remove(p); err == nil {
			t.Errorf("Remove(%q) must be refused", p)
		}
	}
}

func TestSafeJoin(t *testing.T) {
	base := t.TempDir()
	for _, bad := range []string{"../evil", "a/../../evil", ".."} {
		if _, err := safeJoin(base, bad); err == nil {
			t.Errorf("safeJoin accepted %q", bad)
		}
	}
	for _, good := range []string{"", "a.txt", "a/b/c.txt", "a/../b.txt"} {
		if _, err := safeJoin(base, good); err != nil {
			t.Errorf("safeJoin rejected %q: %v", good, err)
		}
	}
}