package ssh

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestKeyFileName(t *testing.T) {
	for host, want := range map[string]string{
		"db.example.com": "db.example.com", "192.0.2.1": "192.0.2.1",
		"[2001:db8::1]": "2001_db8__1", "fe80::1%eth0": "fe80__1_eth0",
	} {
		if name, err := keyFileName(host); err != nil || name != want {
			t.Errorf("name for %q = %q, %v", host, name, err)
		}
	}
	for _, host := range []string{"", ".", "..", "../config", `..\config`, "a\nHost b", "/absolute"} {
		if _, err := keyFileName(host); err == nil {
			t.Errorf("unsafe host accepted: %q", host)
		}
	}
}

func TestBuildSSH(t *testing.T) {
	cmd := BuildSSH("alpha")
	if got := cmd.Args; !reflect.DeepEqual(got, []string{"ssh", "-o", "PreferredAuthentications=publickey", "--", "alpha"}) {
		t.Fatalf("args = %#v", got)
	}
}

func TestBuildSSHFS(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	cmd, err := BuildSSHFS(Target{
		Alias:        "alpha",
		HostName:     "example.com",
		User:         "alice",
		Port:         2222,
		IdentityFile: "~/.ssh/id_alpha",
		ProxyJump:    "jump.example",
	}, "/", filepath.Join(home, "mnt"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"sshfs", "alice@example.com:/", filepath.Join(home, "mnt"),
		"-p", "2222",
		"-o", "IdentityFile=" + filepath.Join(home, ".ssh", "id_alpha"),
		"-o", "ProxyJump=jump.example",
		"-o", "PreferredAuthentications=publickey",
		"-o", "reconnect",
		"-o", "ServerAliveInterval=15",
	}
	if !reflect.DeepEqual(cmd.Args, want) {
		t.Fatalf("args:\n got %#v\nwant %#v", cmd.Args, want)
	}
}

func TestBuildSSHFSVariants(t *testing.T) {
	cmd, err := BuildSSHFS(Target{HostName: "2001:db8::1", Port: 0}, "~", "/mnt/x")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"sshfs", "[2001:db8::1]:~", "/mnt/x", "-p", "22", "-o", "PreferredAuthentications=publickey", "-o", "reconnect", "-o", "ServerAliveInterval=15"}
	if !reflect.DeepEqual(cmd.Args, want) {
		t.Fatalf("args = %#v", cmd.Args)
	}
	if _, err := BuildSSHFS(Target{}, "/", ""); err == nil {
		t.Fatal("expected validation error")
	}
	if _, err := BuildSSHFS(Target{HostName: "-bad"}, "/", "/mnt/x"); err == nil {
		t.Fatal("remote option injection should fail")
	}
}

func TestLoginIgnoresLegacyPasswordHelper(t *testing.T) {
	t.Setenv("SSH_ASKPASS", "old-helper")
	t.Setenv("SSH_ASKPASS_REQUIRE", "force")
	t.Setenv("SSH_ENHANCED_ASKPASS_KEY", "old-key")
	t.Setenv("SSH_AUTH_SOCK", "agent.sock")
	env := strings.Join(BuildSSH("alpha").Env, "\n")
	if strings.Contains(env, "ASKPASS") || !strings.Contains(env, "SSH_AUTH_SOCK=agent.sock") {
		t.Fatal("expected native agent access without password helper variables")
	}
}

func TestWithTerm(t *testing.T) {
	cases := []struct {
		name string
		base []string
		term string
		want []string
	}{
		{"replace", []string{"HOME=/tmp", "TERM=screen"}, DefaultTerm, []string{"HOME=/tmp", "TERM=" + DefaultTerm}},
		{"append", []string{"HOME=/tmp"}, DefaultTerm, []string{"HOME=/tmp", "TERM=" + DefaultTerm}},
		{"dedupe", []string{"TERM=a", "TERM=b", "HOME=/tmp"}, DefaultTerm, []string{"HOME=/tmp", "TERM=" + DefaultTerm}},
		{"empty", []string{"TERM=a"}, "", []string{"TERM=a"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := WithTerm(tc.base, tc.term); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("WithTerm = %#v, want %#v", got, tc.want)
			}
		})
	}
}
