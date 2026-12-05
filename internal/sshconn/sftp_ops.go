package sshconn

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// ProgressFunc is told how many bytes of the whole transfer are done. For a
// folder, total covers every file in it. It is called from the transferring
// goroutine, so keep it quick (the UI layer should throttle what it emits).
type ProgressFunc func(done, total int64)

// partSuffix marks a half-written file. Transfers write to "name.part" and
// rename it when complete, so an interrupted transfer never leaves a
// truncated file that looks finished.
const partSuffix = ".part"

type tracker struct {
	done, total int64
	fn          ProgressFunc
}

func (t *tracker) add(n int64) {
	t.done += n
	if t.fn != nil {
		t.fn(t.done, t.total)
	}
}

// copyCtx copies src to dst in chunks, checking for cancellation between them.
func copyCtx(ctx context.Context, dst io.Writer, src io.Reader, t *tracker) error {
	buf := make([]byte, 256*1024)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, rerr := src.Read(buf)
		if n > 0 {
			if _, werr := dst.Write(buf[:n]); werr != nil {
				return werr
			}
			t.add(int64(n))
		}
		if rerr == io.EOF {
			return nil
		}
		if rerr != nil {
			return rerr
		}
	}
}

// ---- Download ----

// Download copies a remote file or folder to local, which is the exact path of
// the result (the new file, or the new folder), not the folder to put it in.
// Existing files are overwritten. Inside a folder, symlinks and special files
// are skipped so a link can never pull in (or loop through) other parts of the
// server.
func (s *SFTP) Download(ctx context.Context, remote, local string, progress ProgressFunc) error {
	remote = cleanRemote(remote)
	fi, err := s.client.Stat(remote) // follows a symlink the user picked directly
	if err != nil {
		return err
	}
	if !fi.IsDir() {
		t := &tracker{total: fi.Size(), fn: progress}
		t.add(0)
		return s.downloadFile(ctx, remote, local, fi, t)
	}

	root := remote
	if real, err := s.client.RealPath(remote); err == nil {
		root = real // so Walk does not stop at a symlink to a folder
	}

	type item struct {
		rel string
		fi  os.FileInfo
	}
	var (
		items []item
		total int64
	)
	w := s.client.Walk(root)
	for w.Step() {
		if err := w.Err(); err != nil {
			return err
		}
		st := w.Stat()
		if !st.IsDir() && !st.Mode().IsRegular() {
			continue // symlinks, sockets, devices
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(w.Path(), root), "/")
		items = append(items, item{rel, st})
		if st.Mode().IsRegular() {
			total += st.Size()
		}
	}

	t := &tracker{total: total, fn: progress}
	t.add(0)
	for _, it := range items {
		if err := ctx.Err(); err != nil {
			return err
		}
		dst, err := safeJoin(local, it.rel)
		if err != nil {
			return err
		}
		if it.fi.IsDir() {
			if err := os.MkdirAll(dst, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := s.downloadFile(ctx, path.Join(root, it.rel), dst, it.fi, t); err != nil {
			return err
		}
	}
	return nil
}

func (s *SFTP) downloadFile(ctx context.Context, remote, local string, fi os.FileInfo, t *tracker) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	src, err := s.client.Open(remote)
	if err != nil {
		return err
	}
	defer src.Close()

	if err := os.MkdirAll(filepath.Dir(local), 0o755); err != nil {
		return err
	}
	tmp := local + partSuffix
	dst, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, fi.Mode().Perm()|0o600)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			dst.Close()
			os.Remove(tmp)
		}
	}()

	if err = copyCtx(ctx, dst, src, t); err != nil {
		return err
	}
	if err = dst.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp, local); err != nil {
		return err
	}
	_ = os.Chtimes(local, time.Now(), fi.ModTime()) // keep the server's modified time
	return nil
}

// safeJoin joins a server-supplied relative path onto base and refuses anything
// that would land outside it. Never trust names that come from the server.
func safeJoin(base, rel string) (string, error) {
	p := filepath.Join(base, filepath.FromSlash(rel))
	r, err := filepath.Rel(base, p)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("refusing an unsafe path from the server: %q", rel)
	}
	return p, nil
}

// ---- Upload ----

// Upload copies a local file or folder to remote, which is the exact path of
// the result, not the folder to put it in. Existing files are replaced.
// Symlinks and special files inside a folder are skipped.
func (s *SFTP) Upload(ctx context.Context, local, remote string, progress ProgressFunc) error {
	remote = cleanRemote(remote)
	if real, err := filepath.EvalSymlinks(local); err == nil {
		local = real
	}
	fi, err := os.Stat(local)
	if err != nil {
		return err
	}
	if !fi.IsDir() {
		t := &tracker{total: fi.Size(), fn: progress}
		t.add(0)
		return s.uploadFile(ctx, local, remote, fi, t)
	}

	var total int64
	err = filepath.WalkDir(local, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			info, err := d.Info()
			if err != nil {
				return err
			}
			total += info.Size()
		}
		return nil
	})
	if err != nil {
		return err
	}

	t := &tracker{total: total, fn: progress}
	t.add(0)
	return filepath.WalkDir(local, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		rel, err := filepath.Rel(local, p)
		if err != nil {
			return err
		}
		dst := path.Join(remote, filepath.ToSlash(rel))
		switch {
		case d.IsDir():
			return s.client.MkdirAll(dst)
		case d.Type().IsRegular():
			info, err := d.Info()
			if err != nil {
				return err
			}
			return s.uploadFile(ctx, p, dst, info, t)
		}
		return nil // symlinks, sockets, devices
	})
}

func (s *SFTP) uploadFile(ctx context.Context, local, remote string, fi os.FileInfo, t *tracker) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	src, err := os.Open(local)
	if err != nil {
		return err
	}
	defer src.Close()

	tmp := remote + partSuffix
	dst, err := s.client.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return err
	}
	keepTmp := false
	defer func() {
		if err != nil {
			dst.Close()
			if !keepTmp {
				_ = s.client.Remove(tmp)
			}
		}
	}()

	if err = copyCtx(ctx, dst, src, t); err != nil {
		return err
	}
	if err = dst.Close(); err != nil {
		return err
	}
	_ = s.client.Chmod(tmp, fi.Mode().Perm()) // best effort: keep the executable bit etc.

	// Move into place. posix-rename replaces an existing file in one step; older
	// servers only have plain rename, which refuses to overwrite.
	if err = s.client.PosixRename(tmp, remote); err == nil {
		return nil
	}
	if err = s.client.Rename(tmp, remote); err == nil {
		return nil
	}
	if _, serr := s.client.Lstat(remote); serr != nil {
		return err // the target is not in the way, so something else is wrong
	}
	if rerr := s.client.Remove(remote); rerr != nil {
		return rerr
	}
	if err = s.client.Rename(tmp, remote); err != nil {
		keepTmp = true // the old file is already gone: do not lose the new one too
		return fmt.Errorf("could not replace %s (the new content is kept as %s): %w", remote, tmp, err)
	}
	return nil
}

// ---- Small operations ----

// Mkdir creates one folder (its parent must exist).
func (s *SFTP) Mkdir(p string) error { return s.client.Mkdir(cleanRemote(p)) }

// Rename moves or renames a path. It fails if the target already exists.
func (s *SFTP) Rename(oldPath, newPath string) error {
	return s.client.Rename(cleanRemote(oldPath), cleanRemote(newPath))
}

// Chmod sets the permission bits (e.g. 0o644).
func (s *SFTP) Chmod(p string, perm uint32) error {
	return s.client.Chmod(cleanRemote(p), os.FileMode(perm&0o777))
}

// Remove deletes a file, a symlink, or a folder with everything in it. A
// symlink is deleted as a link: what it points to is never touched.
func (s *SFTP) Remove(p string) error {
	p = cleanRemote(p)
	if p == "/" || p == "." {
		return errors.New("refusing to delete the root or the current folder")
	}
	return s.removeTree(p)
}

func (s *SFTP) removeTree(p string) error {
	fi, err := s.client.Lstat(p) // Lstat, so a link to a folder is not entered
	if err != nil {
		return err
	}
	if !fi.IsDir() {
		return s.client.Remove(p)
	}
	infos, err := s.client.ReadDir(p)
	if err != nil {
		return err
	}
	for _, c := range infos {
		name := c.Name()
		if name == "" || name == "." || name == ".." || strings.Contains(name, "/") {
			continue // never trust names from the server
		}
		if err := s.removeTree(path.Join(p, name)); err != nil {
			return err
		}
	}
	return s.client.RemoveDirectory(p)
}