package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"handsshake/internal/sshconn"
	"handsshake/internal/vault"
)

// An sftpSession is one file-browser connection to a host. It has its own SSH
// connection, separate from any terminal tab.
type sftpSession struct {
	conn *sshconn.Conn
	fs   *sshconn.SFTP
}

// A transfer is one running upload or download.
type transfer struct {
	sessionID string
	cancel    context.CancelFunc
}

// SFTPInfo is what the UI learns when a session opens.
type SFTPInfo struct {
	Home        string `json:"home"`
	HostKeyType string `json:"hostKeyType"`
}

// TransferInfo identifies a transfer that has just been started.
type TransferInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Direction string `json:"direction"` // "download" | "upload"
	Path      string `json:"path"`      // where it is going: a local path for downloads, a remote one for uploads
}

// TransferEvent is emitted as "sftp:transfer" whenever a transfer changes.
type TransferEvent struct {
	TransferInfo
	SessionID string `json:"sessionId"`
	State     string `json:"state"` // "running" | "done" | "error" | "canceled"
	Done      int64  `json:"done"`  // bytes
	Total     int64  `json:"total"` // bytes
	Speed     int64  `json:"speed"` // bytes per second, averaged since the start
	Error     string `json:"error,omitempty"`
}

// UploadResult says what SFTPUploadPaths did. If some targets already exist
// and overwrite was false, nothing is started and Conflicts lists their names:
// the UI asks the user, then calls again with overwrite set.
type UploadResult struct {
	Started   []TransferInfo `json:"started"`
	Conflicts []string       `json:"conflicts"`
}

// ---- Session ----

// SFTPOpen opens a file-browser session for a saved host, going through its
// jump hosts first if it has any. The UI chooses the id. Like Connect, this
// waits while the user verifies an unknown host key.
func (a *App) SFTPOpen(id, hostID string) (SFTPInfo, error) {
	a.dropSFTP(id) // reopening with the same id replaces the old session

	h, err := a.vault.Get(hostID)
	if err != nil {
		return SFTPInfo{}, err
	}
	hosts, err := a.vault.Hosts()
	if err != nil {
		return SFTPInfo{}, err
	}
	chain, err := vault.JumpChain(hosts, h)
	if err != nil {
		return SFTPInfo{}, err
	}
	conn, err := a.dialChain(chain)
	if err != nil {
		return SFTPInfo{}, err
	}
	fs, err := conn.OpenSFTP()
	if err != nil {
		conn.Close()
		return SFTPInfo{}, err
	}
	home, err := fs.Home()
	if err != nil || home == "" {
		home = "/"
	}

	a.mu.Lock()
	a.sftps[id] = &sftpSession{conn: conn, fs: fs}
	a.mu.Unlock()

	// If the connection dies by itself (Wi-Fi gone, server rebooted), tell the UI.
	go func() {
		_ = conn.Wait()
		if a.dropSFTP(id) {
			runtime.EventsEmit(a.ctx, "sftp:closed:"+id)
		}
	}()

	_ = a.vault.Update(hostID, func(h *vault.Host) { h.LastUsed = time.Now().Unix() })
	return SFTPInfo{Home: home, HostKeyType: conn.HostKeyType()}, nil
}

// SFTPClose ends a session and cancels its transfers. Unknown ids are harmless.
func (a *App) SFTPClose(id string) { a.dropSFTP(id) }

// dropSFTP removes and closes a session. It reports whether there was one.
func (a *App) dropSFTP(id string) bool {
	a.mu.Lock()
	s := a.sftps[id]
	delete(a.sftps, id)
	var cancels []context.CancelFunc
	for _, t := range a.transfers {
		if t.sessionID == id {
			cancels = append(cancels, t.cancel)
		}
	}
	a.mu.Unlock()

	if s == nil {
		return false
	}
	for _, cancel := range cancels {
		cancel()
	}
	s.fs.Close()
	s.conn.Close()
	return true
}

func (a *App) closeAllSFTP() {
	a.mu.Lock()
	ids := make([]string, 0, len(a.sftps))
	for id := range a.sftps {
		ids = append(ids, id)
	}
	a.mu.Unlock()
	for _, id := range ids {
		a.dropSFTP(id)
	}
}

func (a *App) sftpGet(id string) (*sftpSession, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.sftps[id]
	if s == nil {
		return nil, fmt.Errorf("the SFTP connection is closed")
	}
	return s, nil
}

// ---- Browsing and small operations ----

func (a *App) SFTPList(id, dir string) ([]sshconn.FileEntry, error) {
	s, err := a.sftpGet(id)
	if err != nil {
		return nil, err
	}
	return s.fs.List(dir)
}

// SFTPDiskUsage fails on servers that do not support it; the UI then hides the bar.
func (a *App) SFTPDiskUsage(id, dir string) (sshconn.DiskUsage, error) {
	s, err := a.sftpGet(id)
	if err != nil {
		return sshconn.DiskUsage{}, err
	}
	return s.fs.DiskUsage(dir)
}

func (a *App) SFTPMkdir(id, p string) error {
	s, err := a.sftpGet(id)
	if err != nil {
		return err
	}
	return s.fs.Mkdir(p)
}

func (a *App) SFTPRename(id, oldPath, newPath string) error {
	s, err := a.sftpGet(id)
	if err != nil {
		return err
	}
	return s.fs.Rename(oldPath, newPath)
}

func (a *App) SFTPChmod(id, p string, perm uint32) error {
	s, err := a.sftpGet(id)
	if err != nil {
		return err
	}
	return s.fs.Chmod(p, perm)
}

// SFTPRemove deletes a file, or a folder with everything in it. The UI must
// ask the user to confirm first.
func (a *App) SFTPRemove(id, p string) error {
	s, err := a.sftpGet(id)
	if err != nil {
		return err
	}
	return s.fs.Remove(p)
}

// ---- Transfers ----

// SFTPDownload starts downloading a remote file or folder into the download
// folder (never overwriting: a clash gets a " (1)" style name). It returns at
// once; progress arrives as "sftp:transfer" events.
func (a *App) SFTPDownload(id, remotePath string) (TransferInfo, error) {
	s, err := a.sftpGet(id)
	if err != nil {
		return TransferInfo{}, err
	}
	name := path.Base(path.Clean(remotePath))
	if name == "/" || name == "." || name == "" {
		name = "download"
	}
	dir := a.downloadDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return TransferInfo{}, fmt.Errorf("cannot use the download folder: %w", err)
	}
	dest := uniquePath(dir, name)

	info := TransferInfo{ID: randomID(), Name: name, Direction: "download", Path: dest}
	a.runTransfer(id, info, func(ctx context.Context, p sshconn.ProgressFunc) error {
		return s.fs.Download(ctx, remotePath, dest, p)
	})
	return info, nil
}

// SFTPPickUpload opens the system dialog to choose what to upload: files, or
// one folder. It returns nothing if the user cancels.
func (a *App) SFTPPickUpload(folder bool) ([]string, error) {
	if folder {
		d, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Choose a folder to upload"})
		if err != nil || d == "" {
			return nil, err
		}
		return []string{d}, nil
	}
	return runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{Title: "Choose files to upload"})
}

// SFTPUploadPaths uploads local files or folders into a remote folder. Each
// keeps its own name. See UploadResult for how name clashes are handled.
func (a *App) SFTPUploadPaths(id, remoteDir string, localPaths []string, overwrite bool) (UploadResult, error) {
	s, err := a.sftpGet(id)
	if err != nil {
		return UploadResult{}, err
	}
	if len(localPaths) == 0 {
		return UploadResult{}, nil
	}
	remoteDir = path.Clean("/" + remoteDir) // always absolute and tidy

	type job struct{ local, name, remote string }
	var (
		jobs      []job
		seen      = map[string]bool{}
		conflicts []string
	)
	for _, lp := range localPaths {
		if _, err := os.Stat(lp); err != nil {
			return UploadResult{}, err
		}
		name := filepath.Base(lp)
		if seen[name] {
			return UploadResult{}, fmt.Errorf("two of the selected items are both named “%s”", name)
		}
		seen[name] = true
		target := path.Join(remoteDir, name)
		if _, err := s.fs.Stat(target); err == nil {
			conflicts = append(conflicts, name)
		}
		jobs = append(jobs, job{lp, name, target})
	}
	if len(conflicts) > 0 && !overwrite {
		return UploadResult{Conflicts: conflicts}, nil
	}

	res := UploadResult{Started: make([]TransferInfo, 0, len(jobs))}
	for _, j := range jobs {
		j := j
		info := TransferInfo{ID: randomID(), Name: j.name, Direction: "upload", Path: j.remote}
		a.runTransfer(id, info, func(ctx context.Context, p sshconn.ProgressFunc) error {
			return s.fs.Upload(ctx, j.local, j.remote, p)
		})
		res.Started = append(res.Started, info)
	}
	return res, nil
}

// SFTPCancel stops a running transfer. Unknown ids are harmless.
func (a *App) SFTPCancel(transferID string) {
	a.mu.Lock()
	t := a.transfers[transferID]
	a.mu.Unlock()
	if t != nil {
		t.cancel()
	}
}

// runTransfer runs the transfer in the background and reports on it with
// "sftp:transfer" events. Progress is limited to about ten events a second.
func (a *App) runTransfer(sessionID string, info TransferInfo, run func(context.Context, sshconn.ProgressFunc) error) {
	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.transfers[info.ID] = &transfer{sessionID: sessionID, cancel: cancel}
	a.mu.Unlock()

	go func() {
		defer func() {
			cancel()
			a.mu.Lock()
			delete(a.transfers, info.ID)
			a.mu.Unlock()
		}()

		start := time.Now()
		var lastEmit time.Time
		ev := TransferEvent{TransferInfo: info, SessionID: sessionID, State: "running"}
		speed := func() int64 {
			if el := time.Since(start).Seconds(); el > 0 {
				return int64(float64(ev.Done) / el)
			}
			return 0
		}
		runtime.EventsEmit(a.ctx, "sftp:transfer", ev)

		err := run(ctx, func(done, total int64) {
			ev.Done, ev.Total = done, total
			if done < total && time.Since(lastEmit) < 100*time.Millisecond {
				return
			}
			lastEmit = time.Now()
			ev.Speed = speed()
			runtime.EventsEmit(a.ctx, "sftp:transfer", ev)
		})

		ev.Speed = speed()
		switch {
		case err == nil:
			ev.State = "done"
		case errors.Is(err, context.Canceled):
			ev.State = "canceled"
		default:
			ev.State, ev.Error = "error", err.Error()
		}
		runtime.EventsEmit(a.ctx, "sftp:transfer", ev)
	}()
}

// ---- Helpers ----

// downloadDir is where downloads go: the folder chosen in settings, or the
// user's Downloads folder.
func (a *App) downloadDir() string {
	if d := a.settings.Get().DownloadDir; d != "" {
		return d
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(home, "Downloads")
}

// uniquePath returns dir/name, or "name (1).ext", "name (2).ext"... if that is taken.
func uniquePath(dir, name string) string {
	p := filepath.Join(dir, name)
	if _, err := os.Lstat(p); os.IsNotExist(err) {
		return p
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	if base == "" { // ".env" is a name, not an extension
		base, ext = name, ""
	}
	for i := 1; i < 1000; i++ {
		p = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, i, ext))
		if _, err := os.Lstat(p); os.IsNotExist(err) {
			return p
		}
	}
	return p
}