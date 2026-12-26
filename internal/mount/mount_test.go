package mount

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateMountPoint(t *testing.T) {
	dir := t.TempDir()
	home := filepath.Join(dir, "users", "alice")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, path := range []string{"/", home, filepath.Dir(home), dir, "~", "~/..", ""} {
		if _, err := ValidateMountPoint(path); err == nil {
			t.Errorf("unsafe mount point %q accepted", path)
		}
	}
	got, err := ValidateMountPoint(filepath.Join(dir, "mnt"))
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(dir, "mnt") {
		t.Fatalf("path = %q", got)
	}
	got, err = ValidateMountPoint(filepath.Join("~", "sshfs", "web"))
	if err != nil || got != filepath.Join(home, "sshfs", "web") {
		t.Fatalf("home-relative mount point = %q, err = %v", got, err)
	}
}

func TestEnsureMountPoint(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "b")
	got, err := EnsureMountPoint(dir)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(got)
	if err != nil || !info.IsDir() {
		t.Fatalf("mount point not created: %v", err)
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := EnsureMountPoint(file); err == nil || !strings.Contains(err.Error(), "not a directory") {
		t.Fatalf("expected not-a-directory error, got %v", err)
	}
}
