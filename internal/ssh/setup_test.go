//go:build !windows

package ssh

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Use OpenSSH's actual key format but run the fixed remote command in a
// disposable home. Nothing contacts a server or the user's SSH agent.
func setupKeyHomes(t *testing.T) (string, string) {
	t.Helper()
	keygen, err := exec.LookPath("ssh-keygen")
	if err != nil {
		t.Skip("ssh-keygen not installed")
	}
	bin, home, remote := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("REMOTE_HOME", remote)
	t.Setenv("KEYGEN", keygen)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	// Only disposable test identities have an empty passphrase.
	if err := os.WriteFile(filepath.Join(bin, "ssh-keygen"), []byte(`#!/bin/sh
exec "$KEYGEN" -N '' "$@"
`), 0o700); err != nil {
		t.Fatal(err)
	}
	writeFakeSSH(t, bin, `set -eu
while [ "$1" != -- ]; do shift; done
[ "$2" = alpha ]
if [ "$3" = true ]; then exit "${VERIFY_EXIT:-0}"; fi
HOME="$REMOTE_HOME" exec /bin/sh -c "$3"
`)
	return filepath.Join(home, ".ssh"), filepath.Join(remote, ".ssh", "authorized_keys")
}

func TestSetupKeyGeneratesNewPairForSameHost(t *testing.T) {
	dir, authorized := setupKeyHomes(t)
	if err := os.MkdirAll(filepath.Dir(authorized), 0o700); err != nil {
		t.Fatal(err)
	}
	const restricted = `restrict,command="echo ok" ssh-ed25519 EXISTING`
	if err := os.WriteFile(authorized, []byte(restricted), 0o600); err != nil {
		t.Fatal(err)
	}
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	var firstPath, firstPublic string
	for range 2 {
		identity, err := SetupKey("alpha", "db.example.com", nil, io.Discard, os.Stderr)
		if err != nil {
			t.Fatal(err)
		}
		path, err := ExpandHome(identity)
		if err != nil || filepath.Dir(filepath.Dir(path)) != dir || filepath.Base(path) != "db.example.com" {
			t.Fatalf("unexpected key path %q: %v", identity, err)
		}
		public := read(path + ".pub")
		if path == firstPath || public == firstPublic {
			t.Fatal("setup reused an existing key")
		}
		if firstPath == "" {
			firstPath, firstPublic = path, public
		}
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm()&0o077 != 0 {
			t.Fatalf("unsafe private key permissions: %v, %v", info, err)
		}
		want := strings.Join(strings.Fields(public)[:2], " ")
		if !strings.Contains(read(authorized), want) {
			t.Fatal("new public key missing from remote authorization")
		}
	}
	if read(firstPath+".pub") != firstPublic || !strings.HasPrefix(read(authorized), restricted+"\n") || !strings.Contains(read(authorized), strings.Fields(firstPublic)[1]) {
		t.Fatal("setup changed an earlier identity or removed its authorization")
	}
}

func TestFailedGenerationLeavesNoKeyFiles(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "ssh-keygen"), []byte(`#!/bin/sh
for path; do :; done
printf incomplete > "$path"
exit 1
`), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	_, _, err := generateKey("db.example.com", nil, io.Discard, io.Discard)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("expected keygen failure, got %v", err)
	}
	if files, err := os.ReadDir(filepath.Join(dir, ".ssh")); err != nil || len(files) != 0 {
		t.Fatalf("incomplete key material left behind: %v, %v", files, err)
	}
}

func TestSetupKeyFailsSafely(t *testing.T) {
	dir, authorized := setupKeyHomes(t)
	setup := func(alias, host, want string) {
		t.Helper()
		identity, err := SetupKey(alias, host, nil, io.Discard, io.Discard)
		if err == nil || !strings.Contains(err.Error(), want) || identity != "" {
			t.Fatalf("expected %q and no identity, got %q, %v", want, identity, err)
		}
	}
	setup("-V", "demo", "invalid SSH alias")
	setup("alpha", "../config", "invalid HostName")
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("invalid target created a key directory")
	}
	t.Setenv("VERIFY_EXIT", "255")
	setup("alpha", "demo", "login verification failed")
	if err := os.Remove(authorized); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "config"), authorized); err != nil {
		t.Fatal(err)
	}
	setup("alpha", "demo", "install public key")
}
