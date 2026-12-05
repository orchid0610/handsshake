package sshconn

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"net"
	"os"
	"path"
	"path/filepath"
	"testing"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// startSFTPServer runs a tiny in-process SSH server that answers the "sftp"
// subsystem. pkg/sftp's server works on the real local filesystem, so the
// tests simply use paths inside t.TempDir().
func startSFTPServer(t *testing.T, password string) (addr string, hostKey ssh.PublicKey) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{
		PasswordCallback: func(_ ssh.ConnMetadata, pw []byte) (*ssh.Permissions, error) {
			if string(pw) == password {
				return nil, nil
			}
			return nil, errors.New("wrong password")
		},
	}
	cfg.AddHostKey(signer)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })

	go func() {
		for {
			nc, err := ln.Accept()
			if err != nil {
				return
			}
			go serveSFTP(nc, cfg)
		}
	}()
	return ln.Addr().String(), signer.PublicKey()
}

func serveSFTP(nc net.Conn, cfg *ssh.ServerConfig) {
	conn, chans, reqs, err := ssh.NewServerConn(nc, cfg)
	if err != nil {
		nc.Close()
		return
	}
	defer conn.Close()
	go ssh.DiscardRequests(reqs)

	for nch := range chans {
		if nch.ChannelType() != "session" {
			nch.Reject(ssh.UnknownChannelType, "only sessions")
			continue
		}
		ch, chReqs, err := nch.Accept()
		if err != nil {
			continue
		}
		go func() {
			for req := range chReqs {
				var sub struct{ Name string }
				ok := req.Type == "subsystem" &&
					ssh.Unmarshal(req.Payload, &sub) == nil && sub.Name == "sftp"
				req.Reply(ok, nil)
				if ok {
					srv, err := sftp.NewServer(ch)
					if err != nil {
						ch.Close()
						return
					}
					srv.Serve() // returns when the client closes the channel
					srv.Close()
					return
				}
			}
		}()
	}
}

func dialSFTPTest(t *testing.T) (*Conn, *SFTP) {
	t.Helper()
	addr, hk := startSFTPServer(t, "pw")
	conn, err := Dial(Config{
		Address: addr,
		User:    "tester",
		Creds:   Credentials{Password: "pw"},
		HostKey: ssh.FixedHostKey(hk),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	fs, err := conn.OpenSFTP()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { fs.Close() })
	return conn, fs
}

func TestSFTPListSortsAndFollowsLinks(t *testing.T) {
	_, fs := dialSFTPTest(t)

	dir := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.Mkdir(filepath.Join(dir, "b-dir"), 0o755))
	must(os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0o644))
	must(os.WriteFile(filepath.Join(dir, "B.txt"), nil, 0o644))
	must(os.WriteFile(filepath.Join(dir, ".env"), []byte("x"), 0o600))
	must(os.Symlink(filepath.Join(dir, "b-dir"), filepath.Join(dir, "link-to-dir")))
	must(os.Symlink(filepath.Join(dir, "nowhere"), filepath.Join(dir, "broken")))

	got, err := fs.List(dir)
	if err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, e := range got {
		names = append(names, e.Name)
	}
	// folders (and links to folders) first, then files, ignoring case
	want := []string{"b-dir", "link-to-dir", ".env", "a.txt", "B.txt", "broken"}
	if len(names) != len(want) {
		t.Fatalf("got %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("got %v, want %v", names, want)
		}
	}

	byName := map[string]FileEntry{}
	for _, e := range got {
		byName[e.Name] = e
	}
	if l := byName["link-to-dir"]; !l.IsDir || !l.IsSymlink {
		t.Errorf("a link to a folder must be a folder and a symlink: %+v", l)
	}
	if b := byName["broken"]; b.IsDir || !b.IsSymlink {
		t.Errorf("a broken link must stay a plain symlink: %+v", b)
	}
	if a := byName["a.txt"]; a.Size != 5 || a.IsDir || a.Perm != 0o644 {
		t.Errorf("a.txt: %+v", a)
	}
	if e := byName[".env"]; e.Perm != 0o600 {
		t.Errorf(".env perm: %o", e.Perm)
	}
	if a := byName["a.txt"]; a.Path != path.Join(dir, "a.txt") {
		t.Errorf("path: %q", a.Path)
	}
}

func TestSFTPStatHomeAndErrors(t *testing.T) {
	_, fs := dialSFTPTest(t)

	home, err := fs.Home()
	if err != nil || !path.IsAbs(home) {
		t.Fatalf("home = %q, %v", home, err)
	}

	dir := t.TempDir()
	file := filepath.Join(dir, "f.txt")
	if err := os.WriteFile(file, []byte("abc"), 0o640); err != nil {
		t.Fatal(err)
	}
	e, err := fs.Stat(file)
	if err != nil || e.Size != 3 || e.Name != "f.txt" || e.Mode != "-rw-r-----" {
		t.Fatalf("stat: %+v, %v", e, err)
	}

	if _, err := fs.List(filepath.Join(dir, "missing")); err == nil {
		t.Error("listing a missing folder must fail")
	}
	if _, err := fs.Stat(filepath.Join(dir, "missing")); err == nil {
		t.Error("stat of a missing path must fail")
	}

	// Disk usage is optional (OpenSSH extension), but when it works it must be sane.
	if du, err := fs.DiskUsage(dir); err == nil && (du.Total == 0 || du.Free > du.Total) {
		t.Errorf("implausible disk usage: %+v", du)
	}
}

func TestSFTPCloseKeepsConnectionOpen(t *testing.T) {
	conn, fs := dialSFTPTest(t)
	if err := fs.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Ping(); err != nil {
		t.Fatalf("closing SFTP must not close the SSH connection: %v", err)
	}
}