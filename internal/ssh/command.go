// Package ssh builds native OpenSSH and sshfs invocations. It does not
// implement an SSH client and never accepts a password on the command line.
package ssh

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	publicKeyOnly = "PreferredAuthentications=publickey"

	// DefaultTerm is exported to the remote side. xterm-256color enables
	// 256-color and cursor-key sequences in common terminals.
	DefaultTerm = "xterm-256color"
)

// Target is a resolved SSH host used to construct sshfs arguments.
type Target struct {
	Alias        string
	HostName     string
	User         string
	Port         int
	IdentityFile string
	ProxyJump    string
}

// BuildSSH delegates target selection to OpenSSH and limits login to public keys.
func BuildSSH(alias string) *exec.Cmd {
	return openSSHCommand("ssh", "-o", publicKeyOnly, "--", alias)
}

// BuildSSHFS constructs an sshfs command. remotePath defaults to "/" and
// mountPoint must already exist.
func BuildSSHFS(target Target, remotePath, mountPoint string) (*exec.Cmd, error) {
	if strings.TrimSpace(target.HostName) == "" {
		return nil, errors.New("sshfs: HostName is empty")
	}
	if strings.TrimSpace(mountPoint) == "" {
		return nil, errors.New("sshfs: mount point is empty")
	}
	if remotePath == "" {
		remotePath = "/"
	}
	port := target.Port
	if port <= 0 {
		port = 22
	}
	host := target.HostName
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		host = "[" + host + "]"
	}
	remote := host + ":" + remotePath
	if target.User != "" {
		remote = target.User + "@" + remote
	}
	if strings.HasPrefix(remote, "-") {
		return nil, errors.New("sshfs: remote target must not start with '-'")
	}
	args := []string{remote, mountPoint, "-p", strconv.Itoa(port)}
	if target.IdentityFile != "" {
		identity, err := ExpandHome(target.IdentityFile)
		if err != nil {
			return nil, fmt.Errorf("expand IdentityFile: %w", err)
		}
		args = append(args, "-o", "IdentityFile="+identity)
	}
	if target.ProxyJump != "" {
		args = append(args, "-o", "ProxyJump="+target.ProxyJump)
	}
	args = append(args, "-o", publicKeyOnly, "-o", "reconnect", "-o", "ServerAliveInterval=15")
	return openSSHCommand("sshfs", args...), nil
}

// ExpandHome expands a leading ~/ using the current user's home directory.
func ExpandHome(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "~" || (len(path) >= 2 && path[0] == '~' && os.IsPathSeparator(path[1])) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if path == "~" {
			return home, nil
		}
		return filepath.Join(home, path[2:]), nil
	}
	return path, nil
}

func openSSHCommand(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.Env = openSSHEnv()
	return cmd
}

// Keep terminal prompts under OpenSSH's control even when launched from an
// older betterSSH process with a password helper in its environment.
func openSSHEnv() []string {
	env := os.Environ()
	out := env[:0]
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(key) {
		case "SSH_ASKPASS", "SSH_ASKPASS_REQUIRE", "SSH_ASKPASS_PROMPT", "SSH_ENHANCED_ASKPASS", "SSH_ENHANCED_ASKPASS_KEY":
			continue
		}
		out = append(out, entry)
	}
	return out
}

// WithTerm returns base with TERM set to term. Existing TERM entries (including
// duplicates) are removed first; an empty term leaves base unchanged.
func WithTerm(base []string, term string) []string {
	if term == "" {
		return base
	}
	out := make([]string, 0, len(base)+1)
	for _, entry := range base {
		name := entry
		if i := strings.IndexByte(entry, '='); i >= 0 {
			name = entry[:i]
		}
		if name == "TERM" {
			continue
		}
		out = append(out, entry)
	}
	return append(out, "TERM="+term)
}

// FindTool looks up a required executable.
func FindTool(name string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("%s not found in PATH", name)
	}
	return path, nil
}
