package backup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// SSH targets (SFTP, SCP) are pinned to the host key seen when the target was first used (trust on
// first use). A server that shows another key afterwards is refused, so nobody in between can
// pick up the password. The administrator can forget the key when the server really changed.

// ErrHostKeyUnknown is returned when an SSH target has no stored host key yet.
var ErrHostKeyUnknown = errors.New("host_key_unknown")

// usesSSH tells whether the target is reached over SSH.
func (t Target) usesSSH() bool { return t.Kind == "sftp" || t.Kind == "scp" }

// UsesSSH tells whether the target is reached over SSH and so has a host key.
func (t Target) UsesSSH() bool { return t.usesSSH() }

// errGotKey stops the SSH handshake once the host key is known.
var errGotKey = errors.New("got host key")

// FetchHostKey connects to an SSH server and returns its host key in authorized_keys format,
// without signing in.
func FetchHostKey(ctx context.Context, host string, port int) (string, error) {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	d := net.Dialer{Timeout: 15 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	deadline := time.Now().Add(20 * time.Second)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	_ = conn.SetDeadline(deadline)
	var key ssh.PublicKey
	cfg := &ssh.ClientConfig{
		User: "kiestoon-hostkey",
		HostKeyCallback: func(_ string, _ net.Addr, k ssh.PublicKey) error {
			key = k
			return errGotKey
		},
	}
	_, _, _, err = ssh.NewClientConn(conn, addr, cfg)
	if key == nil {
		if err == nil {
			err = errors.New("no host key")
		}
		return "", fmt.Errorf("ssh: %w", err)
	}
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key))), nil
}

// Fingerprint is the SHA256 fingerprint of a stored host key, as ssh-keygen -l shows it.
func Fingerprint(hostKey string) string {
	k, _, _, _, err := ssh.ParseAuthorizedKey([]byte(hostKey))
	if err != nil {
		return ""
	}
	return ssh.FingerprintSHA256(k)
}

// knownHostsFile writes the pinned host key of t to a known_hosts file for rclone and returns its path.
func (r *Runner) knownHostsFile(t Target) (string, error) {
	if t.HostKey == "" {
		return "", ErrHostKeyUnknown
	}
	k, _, _, _, err := ssh.ParseAuthorizedKey([]byte(t.HostKey))
	if err != nil {
		return "", fmt.Errorf("host key: %w", err)
	}
	addr := knownhosts.Normalize(net.JoinHostPort(t.Host, strconv.Itoa(t.Port)))
	line := knownhosts.Line([]string{addr}, k) + "\n"
	dir := filepath.Join(r.CacheDir, "known_hosts")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(line))
	path := filepath.Join(dir, hex.EncodeToString(sum[:8]))
	if b, err := os.ReadFile(path); err == nil && string(b) == line {
		return path, nil
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(line), 0o600); err != nil {
		return "", err
	}
	return path, os.Rename(tmp, path)
}
