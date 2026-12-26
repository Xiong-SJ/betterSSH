package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"

	"betterSSH/internal/config"
	"betterSSH/internal/settings"
)

const (
	fieldAlias = iota
	fieldHostName
	fieldUser
	fieldPort
	fieldIdentity
	fieldProxyJump
	fieldAlive
	fieldExtra
	hostFieldCount
)

type hostForm struct {
	editing   bool
	index     int
	inputs    []textinput.Model
	focus     int
	err       string
	inherited config.ResolvedHost
	extras    []config.ExtraOption
}

func newHostForm(in config.HostInput, editing bool, index int, inherited config.ResolvedHost, width int) *hostForm {
	placeholders := []string{
		"例如: prod-web（空格分隔可多个）", inherited.HostName, inherited.User,
		fmt.Sprintf("%d", inherited.Port), inherited.IdentityFile, inherited.ProxyJump,
		inherited.ServerAliveInterval, "按 Enter 编辑额外配置",
	}
	values := []string{
		strings.Join(in.Aliases, " "), in.HostName, in.User, in.Port,
		in.IdentityFile, in.ProxyJump, in.ServerAliveInterval, "",
	}
	f := &hostForm{
		editing: editing, index: index, inherited: inherited,
		extras: append([]config.ExtraOption(nil), in.Extra...),
	}
	f.inputs = make([]textinput.Model, hostFieldCount)
	for i := range f.inputs {
		ti := textinput.New()
		ti.Prompt = ""
		ti.Placeholder = placeholders[i]
		ti.CharLimit = 512
		ti.Width = clamp(width-16, 20, 96)
		ti.SetValue(values[i])
		f.inputs[i] = ti
	}
	f.inputs[fieldAlias].Focus()
	return f
}

func (f *hostForm) setWidth(width int) {
	w := clamp(width-16, 20, 96)
	for i := range f.inputs {
		f.inputs[i].Width = w
	}
}

func (f *hostForm) setFocus(i int) {
	if i < 0 {
		i = hostFieldCount - 1
	}
	if i >= hostFieldCount {
		i = 0
	}
	f.focus = i
	for j := range f.inputs {
		if j == i {
			f.inputs[j].Focus()
		} else {
			f.inputs[j].Blur()
		}
	}
}

func (f *hostForm) collect() (config.HostInput, error) {
	in := config.HostInput{
		Aliases:             strings.Fields(f.inputs[fieldAlias].Value()),
		HostName:            strings.TrimSpace(f.inputs[fieldHostName].Value()),
		User:                strings.TrimSpace(f.inputs[fieldUser].Value()),
		Port:                strings.TrimSpace(f.inputs[fieldPort].Value()),
		IdentityFile:        strings.TrimSpace(f.inputs[fieldIdentity].Value()),
		ProxyJump:           strings.TrimSpace(f.inputs[fieldProxyJump].Value()),
		ServerAliveInterval: strings.TrimSpace(f.inputs[fieldAlive].Value()),
		Extra:               append([]config.ExtraOption(nil), f.extras...),
	}
	err := config.ValidateInput(&in)
	return in, err
}

// extraForm edits the free-form directives of one Host block. Each line is a
// complete "Directive Value" pair; comments are intentionally not edited here.
type extraForm struct {
	alias  string
	editor textarea.Model
	err    string
}

func newExtraForm(alias string, opts []config.ExtraOption, width, height int) *extraForm {
	ta := textarea.New()
	ta.Prompt = ""
	ta.Placeholder = "Compression yes\nTCPKeepAlive yes\nLocalForward 8080 localhost:80"
	ta.ShowLineNumbers = false
	ta.CharLimit = 8192
	ta.SetValue(config.FormatExtraOptions(opts))
	ta.SetWidth(clamp(width-8, 30, 100))
	ta.SetHeight(clamp(height-14, 6, 16))
	ta.Focus()
	return &extraForm{alias: alias, editor: ta}
}

func (f *extraForm) setWidth(width int) {
	f.editor.SetWidth(clamp(width-8, 30, 100))
}

func (f *extraForm) setHeight(height int) {
	f.editor.SetHeight(clamp(height-14, 6, 16))
}

const (
	settingMountRoot = iota
	settingRemotePath
	settingTerm
	settingDefaultAction
	settingOnMounted
	settingAutoUnmount
	settingStrictMount
	settingsFieldCount
)

type settingsForm struct {
	draft      settings.Settings
	mountRoot  textinput.Model
	remotePath textinput.Model
	term       textinput.Model
	focus      int
	err        string
}

func newSettingsForm(st settings.Settings, width int) *settingsForm {
	f := &settingsForm{draft: st}
	f.mountRoot = textinput.New()
	f.mountRoot.Prompt = ""
	f.mountRoot.SetValue(st.MountRoot)
	f.mountRoot.CharLimit = 512
	f.mountRoot.Width = clamp(width-22, 20, 80)
	f.remotePath = textinput.New()
	f.remotePath.Prompt = ""
	f.remotePath.SetValue(st.RemotePath)
	f.remotePath.CharLimit = 512
	f.remotePath.Width = clamp(width-22, 20, 80)
	f.term = textinput.New()
	f.term.Prompt = ""
	f.term.Placeholder = settings.DefaultTerm
	f.term.SetValue(st.Term)
	f.term.CharLimit = 64
	f.term.Width = clamp(width-22, 20, 80)
	f.setFocus(0)
	return f
}

func (f *settingsForm) setWidth(width int) {
	w := clamp(width-22, 20, 80)
	f.mountRoot.Width = w
	f.remotePath.Width = w
	f.term.Width = w
}

func (f *settingsForm) setFocus(i int) {
	if i < 0 {
		i = settingsFieldCount - 1
	}
	if i >= settingsFieldCount {
		i = 0
	}
	f.focus = i
	if i == settingMountRoot {
		f.mountRoot.Focus()
	} else {
		f.mountRoot.Blur()
	}
	if i == settingRemotePath {
		f.remotePath.Focus()
	} else {
		f.remotePath.Blur()
	}
	if i == settingTerm {
		f.term.Focus()
	} else {
		f.term.Blur()
	}
}

func (f *settingsForm) cycle(delta int) {
	switch f.focus {
	case settingDefaultAction:
		if f.draft.DefaultAction == settings.ActionConnect {
			f.draft.DefaultAction = settings.ActionMountConnect
		} else {
			f.draft.DefaultAction = settings.ActionConnect
		}
	case settingOnMounted:
		values := []string{settings.OnMountedAsk, settings.OnMountedUnmount, settings.OnMountedUse}
		idx := 0
		for i, v := range values {
			if v == f.draft.OnMounted {
				idx = i
			}
		}
		idx = (idx + delta + len(values)) % len(values)
		f.draft.OnMounted = values[idx]
	}
}

func (f *settingsForm) toggle() {
	switch f.focus {
	case settingAutoUnmount:
		f.draft.AutoUnmount = !f.draft.AutoUnmount
	case settingStrictMount:
		f.draft.StrictMount = !f.draft.StrictMount
	}
}

func (f *settingsForm) collect() (settings.Settings, error) {
	f.draft.MountRoot = strings.TrimSpace(f.mountRoot.Value())
	f.draft.RemotePath = strings.TrimSpace(f.remotePath.Value())
	f.draft.Term = strings.TrimSpace(f.term.Value())
	if err := f.draft.Validate(); err != nil {
		return f.draft, err
	}
	return f.draft, nil
}

type confirmKind int

const (
	confirmDeleteHost confirmKind = iota
	confirmSaveHost
	confirmUnmount
	confirmSetupKey
	confirmSaveSettings
)

type confirmDialog struct {
	kind       confirmKind
	title      string
	body       string
	hostIndex  int
	input      config.HostInput
	setup      *setupKeyCommand
	mountPoint string
}

type errorDialog struct {
	Title   string
	Message string
	Hint    string
}

type mountFailure struct {
	prep    connectPrep
	message string
	output  string
	strict  bool
}

type mountExisting struct {
	prep connectPrep
}

type sshExitPrompt struct {
	prep connectPrep
}
