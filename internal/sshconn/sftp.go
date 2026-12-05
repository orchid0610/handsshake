package sshconn

import (
	"fmt"
	"os"
	"path"
	"sort"
	"strings"

	"github.com/pkg/sftp"
)

// SFTP is a file-transfer channel opened on top of an existing Conn. It reuses
// the connection's login (and jump hosts), so there is no second sign-in.
// Closing it does NOT close the Conn: a terminal may still be using it.
type SFTP struct {
	client *sftp.Client
}

// FileEntry describes one remote file or folder, ready to be sent to the UI.
type FileEntry struct {
	Name      string `json:"name"`
	Path      string `json:"path"`      // absolute remote path
	Size      int64  `json:"size"`      // bytes
	Mode      string `json:"mode"`      // e.g. "drwxr-xr-x"
	Perm      uint32 `json:"perm"`      // permission bits only, e.g. 0o755
	ModTime   int64  `json:"modTime"`   // unix seconds
	IsDir     bool   `json:"isDir"`     // true for folders and for symlinks that point to a folder
	IsSymlink bool   `json:"isSymlink"` //
	UID       uint32 `json:"uid"`       // SFTP only reports numbers, not names
	GID       uint32 `json:"gid"`
}

// DiskUsage is the size and free space of the filesystem a path lives on.
type DiskUsage struct {
	Total uint64 `json:"total"` // bytes
	Free  uint64 `json:"free"`  // bytes available to the user
}

// OpenSFTP starts the SFTP subsystem on this connection.
func (c *Conn) OpenSFTP() (*SFTP, error) {
	cl, err := sftp.NewClient(c.client)
	if err != nil {
		return nil, fmt.Errorf("could not start SFTP (does the server allow it?): %w", err)
	}
	return &SFTP{client: cl}, nil
}

// Close ends the SFTP channel only.
func (s *SFTP) Close() error { return s.client.Close() }

// Home is the folder the server starts us in: normally the user's home.
func (s *SFTP) Home() (string, error) { return s.client.Getwd() }

// List returns the contents of a folder: folders first, then files, each group
// sorted by name without regard to case.
func (s *SFTP) List(dir string) ([]FileEntry, error) {
	dir = cleanRemote(dir)
	infos, err := s.client.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]FileEntry, 0, len(infos))
	for _, fi := range infos {
		out = append(out, s.entry(dir, fi))
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}

// Stat describes a single path. A symlink is reported as a symlink, and as a
// folder if its target is one.
func (s *SFTP) Stat(p string) (FileEntry, error) {
	p = cleanRemote(p)
	fi, err := s.client.Lstat(p)
	if err != nil {
		return FileEntry{}, err
	}
	return s.entry(path.Dir(p), fi), nil
}

// DiskUsage reports space on the filesystem holding p. It relies on an OpenSSH
// extension, so servers without it return an error: callers should simply hide
// the usage bar then.
func (s *SFTP) DiskUsage(p string) (DiskUsage, error) {
	v, err := s.client.StatVFS(cleanRemote(p))
	if err != nil {
		return DiskUsage{}, err
	}
	return DiskUsage{Total: v.TotalSpace(), Free: v.FreeSpace()}, nil
}

// entry converts what the server told us about one file. dir is the folder
// that contains it.
func (s *SFTP) entry(dir string, fi os.FileInfo) FileEntry {
	e := FileEntry{
		Name:      fi.Name(),
		Path:      path.Join(dir, fi.Name()),
		Size:      fi.Size(),
		Mode:      fi.Mode().String(),
		Perm:      uint32(fi.Mode().Perm()),
		ModTime:   fi.ModTime().Unix(),
		IsDir:     fi.IsDir(),
		IsSymlink: fi.Mode()&os.ModeSymlink != 0,
	}
	if st, ok := fi.Sys().(*sftp.FileStat); ok {
		e.UID, e.GID = st.UID, st.GID
	}
	if e.IsSymlink {
		// Follow the link so the UI can open it like a folder. A broken link
		// simply stays a plain entry.
		if target, err := s.client.Stat(e.Path); err == nil && target.IsDir() {
			e.IsDir = true
		}
	}
	return e
}

// cleanRemote normalises a remote path. Remote paths always use "/", whatever
// system we are running on, so this uses package path, never path/filepath.
func cleanRemote(p string) string {
	if p == "" {
		return "."
	}
	return path.Clean(p)
}