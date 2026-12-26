package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveIdentityPreservesOtherKeysAndExternalEdits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	original := "Host *\r\n  IdentityFile ~/.ssh/shared\r\nHost prod\r\n\tIdentityFile ~/.ssh/old # keep\r\n\tIdentityFile ~/.ssh/extra\r\n  User   alice"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	const identity = "~/.ssh/betterSSH-1/prod"
	if err := cfg.SaveIdentity(1, identity); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(original, "~/.ssh/old", identity, 1)
	if got, err := os.ReadFile(path); err != nil || string(got) != want {
		t.Fatalf("config = %q, %v", got, err)
	}
	if r, err := cfg.Resolve(1); err != nil || r.IdentityFile != identity {
		t.Fatalf("resolved key = %q, %v", r.IdentityFile, err)
	}
	if err := os.WriteFile(path, []byte("Host changed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cfg.SaveIdentity(1, "~/.ssh/betterSSH-2/prod"); !errors.Is(err, ErrModified) {
		t.Fatalf("expected external edit rejection, got %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "Host changed\n" || string(cfg.Render()) != want {
		t.Fatalf("failed save changed disk or in-memory config: %q, %v", got, err)
	}
}
