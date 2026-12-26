package tui

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	sshutil "betterSSH/internal/ssh"
)

// setupKeyCommand gives key generation and installation the same terminal.
type setupKeyCommand struct {
	alias, hostName, identityFile string
	index                         int
	stdin                         io.Reader
	stdout, stderr                io.Writer
}

func (c *setupKeyCommand) Run() error {
	var err error
	c.identityFile, err = sshutil.SetupKey(c.alias, c.hostName, c.stdin, c.stdout, c.stderr)
	return err
}

func (c *setupKeyCommand) SetStdin(r io.Reader)  { c.stdin = r }
func (c *setupKeyCommand) SetStdout(w io.Writer) { c.stdout = w }
func (c *setupKeyCommand) SetStderr(w io.Writer) { c.stderr = w }

// bannerExecCommand prints a short context line after Bubble
// Tea releases the terminal and immediately before an interactive child
// process starts. This makes the sshfs target visible while mounting and while
// the native ssh session starts.
type bannerExecCommand struct {
	cmd          *exec.Cmd
	banner       string
	bannerWriter io.Writer
}

func (b *bannerExecCommand) Run() error {
	if b.banner != "" {
		w := b.bannerWriter
		if w == nil {
			w = os.Stderr
		}
		_, _ = fmt.Fprintln(w, sanitizeBannerText(b.banner))
	}
	return b.cmd.Run()
}

func (b *bannerExecCommand) SetStdin(r io.Reader) {
	if b.cmd.Stdin == nil {
		b.cmd.Stdin = r
	}
}

func (b *bannerExecCommand) SetStdout(w io.Writer) {
	if b.cmd.Stdout == nil {
		b.cmd.Stdout = w
	}
}

func (b *bannerExecCommand) SetStderr(w io.Writer) {
	if b.cmd.Stderr == nil {
		b.cmd.Stderr = w
	}
}

// sanitizeBannerText strips control characters that could corrupt the terminal
// line. Mount paths are local settings, but they can contain newlines on Unix.
func sanitizeBannerText(s string) string {
	s = strings.NewReplacer("\r", " ", "\n", " ", "\x1b", "").Replace(s)
	return truncate(s, 300)
}
