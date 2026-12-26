package ssh

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"unicode"
)

// The target's POSIX login shell receives a constant command. Only public key
// data goes over stdin. Match the blob even on lines with key restrictions so
// rerunning setup can never add an unrestricted copy of a restricted key.
const installPublicKey = `set -e
umask 077
cd "${HOME:?}"
IFS=' ' read -r kind blob
[ -n "$kind" ] && [ -n "$blob" ] || exit 1
[ ! -L .ssh ] || exit 1
mkdir -p .ssh
chmod 700 .ssh
cd .ssh
file=authorized_keys
[ ! -L "$file" ] || exit 1
if [ -e "$file" ]; then
    [ -f "$file" ] || exit 1
else
    : >> "$file"
fi
chmod 600 "$file"
found=$(awk -v key="$blob" '
    !/^[[:space:]]*#/ {
        sub(/\r$/, "")
        for (i=2; i<=NF; i++) if ($i == key) { print "yes"; exit }
    }' "$file")
if [ -z "$found" ]; then
    if [ -s "$file" ]; then printf '\n' >> "$file"; fi
    printf '%s %s\n' "$kind" "$blob" >> "$file"
fi`

// SetupKey generates a new identity on each invocation. An existing identity
// may authenticate the installation, so the caller switches paths only after
// verification. Once installation starts, retain the key even on network errors.
func SetupKey(alias, hostName string, stdin io.Reader, stdout, stderr io.Writer) (string, error) {
	if alias == "" || strings.HasPrefix(alias, "-") || strings.ContainsAny(alias, "@/ \t\r\n*?[]!") {
		return "", errors.New("invalid SSH alias")
	}
	name, err := keyFileName(hostName)
	if err != nil {
		return "", err
	}
	for _, tool := range []string{"ssh", "ssh-keygen"} {
		if _, err := FindTool(tool); err != nil {
			return "", err
		}
	}
	fmt.Fprintln(stderr, "正在生成新的 Ed25519 密钥，请按 ssh-keygen 提示设置私钥口令。")
	path, public, err := generateKey(name, stdin, stdout, stderr)
	if err != nil {
		return "", fmt.Errorf("generate SSH key: %w", err)
	}
	identity := "~/.ssh/" + filepath.Base(filepath.Dir(path)) + "/" + name
	fmt.Fprintln(stderr, "新私钥："+identity)
	fmt.Fprintln(stderr, "正在安装公钥，请核对主机指纹，并按 OpenSSH 提示完成首次认证。")
	install := openSSHCommand("ssh", "-T", "-o", "ClearAllForwardings=yes", "-o", "ForwardAgent=no", "-o", "ControlPath=none", "--", alias, installPublicKey)
	install.Stdin = strings.NewReader(public)
	install.Stdout, install.Stderr = stdout, stderr
	if err := install.Run(); err != nil {
		return "", fmt.Errorf("install public key (%s): %w", identity, err)
	}
	// Do not let an already authenticated multiplexed session mask login failure.
	fmt.Fprintln(stderr, "正在验证公钥登录…")
	verify := openSSHCommand("ssh", "-T", "-o", publicKeyOnly, "-o", "IdentitiesOnly=yes", "-i", path,
		"-o", "ClearAllForwardings=yes", "-o", "ForwardAgent=no", "-o", "ControlPath=none", "--", alias, "true")
	verify.Stdin, verify.Stdout, verify.Stderr = stdin, stdout, stderr
	if err := verify.Run(); err != nil {
		return "", fmt.Errorf("public key installed but login verification failed (%s): %w", identity, err)
	}
	return identity, nil
}

// Keep a HostName a single safe path component on every platform. IPv6
// separators cannot occur in Windows filenames or as SSH expansion tokens.
func keyFileName(hostName string) (string, error) {
	name := strings.TrimSuffix(hostName, ".")
	if strings.HasPrefix(name, "[") && strings.HasSuffix(name, "]") {
		name = name[1 : len(name)-1]
	}
	name = strings.ReplaceAll(name, ":", "_")
	name = strings.ReplaceAll(name, "%", "_")
	if !filepath.IsLocal(name) || name == "." || strings.HasSuffix(name, ".") {
		return "", errors.New("invalid HostName for key filename")
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune(".-_", r) {
			return "", errors.New("invalid HostName for key filename")
		}
	}
	return name, nil
}

// A unique private directory lets every generation keep the exact same
// basename without overwriting another account's key for the same host.
func generateKey(name string, stdin io.Reader, stdout, stderr io.Writer) (string, string, error) {
	dir, err := ExpandHome("~/.ssh")
	if err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", "", err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	pair, err := os.MkdirTemp(dir, "betterSSH-*")
	if err != nil {
		return "", "", err
	}
	keep := false
	defer func() {
		if !keep {
			os.RemoveAll(pair)
		}
	}()
	key := filepath.Join(pair, name)
	cmd := exec.CommandContext(ctx, "ssh-keygen", "-q", "-t", "ed25519", "-C", "betterSSH", "-f", key)
	cmd.Env = openSSHEnv()
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	if err := cmd.Run(); err != nil {
		return "", "", err
	}
	public, err := os.ReadFile(key + ".pub")
	if err != nil {
		return "", "", err
	}
	fields := strings.Fields(string(public))
	if len(fields) < 2 || fields[0] != "ssh-ed25519" {
		return "", "", errors.New("invalid Ed25519 public key from ssh-keygen")
	}
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	keep = true
	return key, fields[0] + " " + fields[1] + "\n", nil
}
