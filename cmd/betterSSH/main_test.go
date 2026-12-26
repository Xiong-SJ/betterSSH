package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"betterSSH/internal/settings"
)

func TestRunVersionAndHelp(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"version"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("version exit = %d, stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "betterSSH") {
		t.Fatalf("version output = %q", out.String())
	}
	out.Reset()
	if code := run([]string{"help"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("help exit = %d", code)
	}
	if !strings.Contains(out.String(), "betterSSH connect") || !strings.Contains(out.String(), "betterSSH mount") {
		t.Fatalf("help output missing CLI examples")
	}
}

func TestRunList(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	if err := os.MkdirAll(filepath.Join(home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := "Host alpha\n    HostName alpha.example\n    User alice\n    Port 2222\n"
	if err := os.WriteFile(filepath.Join(home, ".ssh", "config"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"list"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("list exit = %d, stderr=%s", code, errOut.String())
	}
	for _, want := range []string{"alpha", "alpha.example", "alice", "2222"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("list output missing %q:\n%s", want, out.String())
		}
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"definitely-not-a-command"}, strings.NewReader(""), &out, &errOut); code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "unknown command") {
		t.Fatalf("stderr = %q", errOut.String())
	}
}

func setupCLIHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	if err := os.MkdirAll(filepath.Join(home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := `# keep
Host alpha
    HostName alpha.example
    User alice
    Port 2222
    LocalForward 8080 localhost:80
`
	path := filepath.Join(home, ".ssh", "config")
	if err := os.WriteFile(path, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func runCLI(input string, args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := run(args, strings.NewReader(input), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestCLIAddShowEditRemove(t *testing.T) {
	path := setupCLIHome(t)

	code, out, errOut := runCLI("", "add", "beta", "--hostname", "beta.example", "--user", "bob", "--port", "2200",
		"--option", "Compression yes", "--option", "ForwardAgent no")
	if code != 0 {
		t.Fatalf("add exit=%d out=%s err=%s", code, out, errOut)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "Host beta") || !strings.Contains(string(data), "HostName beta.example") {
		t.Fatalf("added host missing:\n%s", data)
	}
	if !strings.Contains(string(data), "Compression yes") || !strings.Contains(string(data), "ForwardAgent no") {
		t.Fatalf("extra options missing:\n%s", data)
	}

	code, out, errOut = runCLI("", "show", "alpha")
	if code != 0 {
		t.Fatalf("show exit=%d err=%s", code, errOut)
	}
	for _, want := range []string{"HostName: alpha.example", "User: alice", "Port: 2222", "MountPoint:"} {
		if !strings.Contains(out, want) {
			t.Errorf("show output missing %q:\n%s", want, out)
		}
	}

	code, out, errOut = runCLI("", "edit", "alpha", "--user", "carol", "--option", "ForwardAgent yes", "--yes")
	if code != 0 {
		t.Fatalf("edit exit=%d out=%s err=%s", code, out, errOut)
	}
	data, _ = os.ReadFile(path)
	if !strings.Contains(string(data), "User carol") || !strings.Contains(string(data), "LocalForward 8080 localhost:80") || !strings.Contains(string(data), "ForwardAgent yes") {
		t.Fatalf("edit did not preserve unknown field or add option:\n%s", data)
	}
	if _, err := os.Stat(path + ".bak"); err != nil {
		t.Fatal("backup missing after edit")
	}

	code, out, _ = runCLI("n\n", "edit", "alpha", "--user", "dave")
	if code != 0 || !strings.Contains(out, "已取消") {
		t.Fatalf("declined edit code=%d out=%s", code, out)
	}
	data, _ = os.ReadFile(path)
	if !strings.Contains(string(data), "User carol") || strings.Contains(string(data), "User dave") {
		t.Fatalf("declined edit modified config:\n%s", data)
	}

	code, out, errOut = runCLI("", "remove", "beta", "--yes")
	if code != 0 {
		t.Fatalf("remove exit=%d out=%s err=%s", code, out, errOut)
	}
	data, _ = os.ReadFile(path)
	if strings.Contains(string(data), "Host beta") {
		t.Fatalf("removed host still present:\n%s", data)
	}
}

func TestCLIConnectUsesConfiguredTerm(t *testing.T) {
	setupCLIHome(t)
	binDir := t.TempDir()
	termFile := filepath.Join(binDir, "term.txt")
	script := "#!/bin/sh\n" +
		"printf '%s' \"$TERM\" > \"$TERM_OUT\"\n"
	if err := os.WriteFile(filepath.Join(binDir, "ssh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)
	t.Setenv("TERM_OUT", termFile)
	stPath, err := settings.DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(stPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stPath, []byte(`{"version":1,"term":"screen-256color"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLI("", "connect", "alpha")
	if code != 0 {
		t.Fatalf("connect exit=%d out=%s err=%s", code, out, errOut)
	}
	data, err := os.ReadFile(termFile)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); got != "screen-256color" {
		t.Fatalf("TERM = %q", got)
	}
}

func TestCLIRejectsInvalidExtraOption(t *testing.T) {
	path := setupCLIHome(t)
	before, _ := os.ReadFile(path)
	code, _, errOut := runCLI("", "add", "beta", "--hostname", "beta.example", "--option", "HostName other.example")
	if code != 1 || !strings.Contains(errOut, "--option") {
		t.Fatalf("invalid option code=%d err=%s", code, errOut)
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatalf("config changed after invalid option:\n%s", after)
	}

	code, _, errOut = runCLI("", "add", "beta", "--hostname", "beta.example", "--option", "  ")
	if code != 1 || !strings.Contains(errOut, "--option") {
		t.Fatalf("empty option code=%d err=%s", code, errOut)
	}
	after, _ = os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatalf("config changed after empty option:\n%s", after)
	}
}

func TestCLIUnmountNotMounted(t *testing.T) {
	setupCLIHome(t)
	code, out, errOut := runCLI("", "unmount", "alpha", "--yes")
	if code != 0 {
		t.Fatalf("unmount exit=%d err=%s", code, errOut)
	}
	if !strings.Contains(out, "当前未挂载") {
		t.Fatalf("output = %s", out)
	}
}

func TestCLIUsageAndMissingHost(t *testing.T) {
	setupCLIHome(t)
	if code, _, errOut := runCLI("", "connect", "alpha", "--mount", "--no-mount"); code != 2 || !strings.Contains(errOut, "不能同时使用") {
		t.Fatalf("conflicting flags code=%d err=%s", code, errOut)
	}
	if code, _, errOut := runCLI("", "connect", "missing"); code != 1 || !strings.Contains(errOut, "不存在") {
		t.Fatalf("missing host code=%d err=%s", code, errOut)
	}
	if code, _, errOut := runCLI("", "show", "missing"); code != 1 || !strings.Contains(errOut, "不存在") {
		t.Fatalf("missing show code=%d err=%s", code, errOut)
	}
}

func TestCLISetupKeyConfirmation(t *testing.T) {
	setupCLIHome(t)
	t.Setenv("PATH", t.TempDir())
	for _, input := range []string{"", "n\n", "maybe\n"} {
		code, out, errOut := runCLI(input, "setup-key", "alpha")
		if code != 0 || !strings.Contains(out, "alice@alpha.example:2222") || !strings.Contains(out, "已取消") {
			t.Fatalf("input=%q code=%d out=%s err=%s", input, code, out, errOut)
		}
	}
	for _, args := range [][]string{{"setup-key", "alpha"}, {"setup-key", "alpha", "--yes"}} {
		input := "y\n"
		if len(args) == 3 {
			input = ""
		}
		code, out, errOut := runCLI(input, args...)
		if code != 1 || !strings.Contains(errOut, "设置密钥失败") || strings.Contains(out, "已为 alpha 设置密钥") {
			t.Fatalf("missing tools args=%v code=%d out=%s err=%s", args, code, out, errOut)
		}
	}
}

func TestCLISetupKeyReplacesIdentityEachTime(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script fixtures are not supported on Windows")
	}
	path := setupCLIHome(t)
	bin := t.TempDir()
	for name, script := range map[string]string{
		"ssh-keygen": `for arg; do key="$arg"; done
printf 'fixture' > "$key"
printf 'ssh-ed25519 AAAA betterSSH\n' > "$key.pub"`,
		"ssh": `case "$*" in *PreferredAuthentications=publickey*) exit "${VERIFY_EXIT:-0}";; esac`,
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	var previous string
	for range 2 {
		code, out, errOut := runCLI("", "setup-key", "alpha", "--yes")
		if code != 0 {
			t.Fatalf("setup-key code=%d out=%s err=%s", code, out, errOut)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if strings.Count(text, "IdentityFile ") != 1 || !strings.Contains(text, "LocalForward 8080 localhost:80") {
			t.Fatalf("unexpected config:\n%s", text)
		}
		_, rest, _ := strings.Cut(text, "IdentityFile ")
		identity := strings.TrimSpace(rest)
		if !strings.HasSuffix(identity, "/alpha.example") || identity == previous {
			t.Fatalf("expected a fresh HostName path, got %q after %q", identity, previous)
		}
		code, out, errOut = runCLI("", "show", "alpha")
		if code != 0 || !strings.Contains(out, "IdentityFile: "+identity) {
			t.Fatalf("show code=%d out=%s err=%s", code, out, errOut)
		}
		previous = identity
	}
	t.Setenv("VERIFY_EXIT", "255")
	if code, _, _ := runCLI("", "setup-key", "alpha", "--yes"); code != 1 {
		t.Fatal("expected verification failure")
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "IdentityFile "+previous) {
		t.Fatalf("verification failure lost previous identity: %v\n%s", err, data)
	}
}

func TestCLISetupKeyRejectsInvalidTarget(t *testing.T) {
	setupCLIHome(t)
	t.Setenv("PATH", t.TempDir())
	for _, alias := range []string{"missing", "*", "-V"} {
		code, out, errOut := runCLI("", "setup-key", "--", alias)
		if code != 1 || out != "" || !strings.Contains(errOut, "Host") {
			t.Fatalf("alias=%q code=%d out=%s err=%s", alias, code, out, errOut)
		}
	}
}
