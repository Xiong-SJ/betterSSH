package tui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"betterSSH/internal/mount"
	"betterSSH/internal/settings"
)

func testConfig() string {
	return `# top
Host alpha beta # alpha comment
    # unknown stays
    HostName alpha.example
    User alice
    Port 2222
    IdentityFile ~/.ssh/id_alpha
    LocalForward 8080 localhost:80

# gap
Host gamma
    HostName gamma.example
    User bob

Host *
    User wildcard
`
}

func newTestModel(t *testing.T) *Model {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	if err := os.WriteFile(path, []byte(testConfig()), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := New(Options{
		ConfigPath:   path,
		SettingsPath: filepath.Join(dir, "settings.json"),
		Dependencies: mount.DependencyReport{SSH: "/usr/bin/ssh"},
		CheckConfig: func(string, string) (bool, string) {
			return true, "OpenSSH 校验通过"
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	m.width = 120
	m.height = 30
	return m
}

func key(s string) tea.KeyMsg {
	switch s {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "ctrl+s":
		return tea.KeyMsg{Type: tea.KeyCtrlS}
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
	}
}

func TestFuzzyMatch(t *testing.T) {
	cases := []struct {
		needle, hay string
		want        bool
	}{
		{"alpha", "alpha.example", true},
		{"aex", "alpha.example", true},
		{"zzz", "alpha.example", false},
		{"", "anything", true},
	}
	for _, c := range cases {
		if got := fuzzyMatch(c.needle, c.hay); got != c.want {
			t.Errorf("fuzzyMatch(%q,%q)=%v want %v", c.needle, c.hay, got, c.want)
		}
	}
}

func TestNewListsConcreteHostsAndFilters(t *testing.T) {
	m := newTestModel(t)
	if len(m.rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(m.rows))
	}
	if m.rows[0].Alias != "alpha" || m.rows[0].HostName != "alpha.example" || m.rows[0].Port != 2222 {
		t.Fatalf("first row = %+v", m.rows[0])
	}
	m.search.SetValue("gm")
	m.applyFilter()
	if len(m.visible) != 1 {
		t.Fatalf("visible = %d, want 1", len(m.visible))
	}
	if row, _ := m.selectedRow(); row.Alias != "gamma" {
		t.Fatalf("selected = %+v", row)
	}
}

func TestDeleteHostRequiresConfirmation(t *testing.T) {
	m := newTestModel(t)
	path := m.ConfigPath
	m.Update(key("d"))
	if m.mode != modeConfirm {
		t.Fatalf("mode = %v, want confirm", m.mode)
	}
	if _, err := os.Stat(path + ".bak"); err == nil {
		t.Fatal("backup created before confirmation")
	}
	if _, cmd := m.Update(key("enter")); cmd != nil || m.mode != modeConfirm {
		t.Fatalf("Enter must not confirm destructive delete: mode=%v cmd=%v", m.mode, cmd)
	}
	if _, cmd := m.Update(key("y")); cmd != nil || m.mode != modeList || m.isErr {
		t.Fatalf("delete should finish after writing config: mode=%v cmd=%v status=%q", m.mode, cmd, m.status)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "Host alpha") {
		t.Fatalf("deleted host still present:\n%s", data)
	}
	if !strings.Contains(string(data), "Host gamma") || !strings.Contains(string(data), "Host *") {
		t.Fatalf("other blocks were lost:\n%s", data)
	}
	backup, err := os.ReadFile(path + ".bak")
	if err != nil {
		t.Fatal("backup missing")
	}
	if !strings.Contains(string(backup), "Host alpha") {
		t.Fatal("backup does not contain original")
	}
}

func TestEditHostPreservesUnknownAndComments(t *testing.T) {
	m := newTestModel(t)
	path := m.ConfigPath
	m.Update(key("e"))
	if m.mode != modeHostForm || m.form == nil {
		t.Fatalf("mode = %v form=%v", m.mode, m.form)
	}
	m.form.inputs[fieldHostName].SetValue("new.example")
	m.Update(key("enter"))
	if m.mode != modeConfirm {
		t.Fatalf("edit should require overwrite confirmation, mode=%v", m.mode)
	}
	m.Update(key("enter"))
	if m.mode != modeList {
		t.Fatalf("mode after save = %v", m.mode)
	}
	data, _ := os.ReadFile(path)
	got := string(data)
	for _, want := range []string{"HostName new.example", "LocalForward 8080 localhost:80", "# unknown stays", "Host gamma", "# gap"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q after edit:\n%s", want, got)
		}
	}
	if _, err := os.Stat(path + ".bak"); err != nil {
		t.Fatal("backup missing after edit")
	}
}

func TestExtraOptionEditorSaves(t *testing.T) {
	m := newTestModel(t)
	path := m.ConfigPath
	m.Update(key("e"))
	if m.mode != modeHostForm || m.form == nil {
		t.Fatalf("mode = %v form=%v", m.mode, m.form)
	}
	m.form.setFocus(fieldExtra)
	m.Update(key("enter"))
	if m.mode != modeExtra || m.extraForm == nil {
		t.Fatalf("extra editor not opened: mode=%v form=%v", m.mode, m.extraForm)
	}
	if !strings.Contains(m.extraForm.editor.Value(), "LocalForward 8080 localhost:80") {
		t.Fatalf("existing extra not loaded into editor: %q", m.extraForm.editor.Value())
	}
	m.extraForm.editor.SetValue(m.extraForm.editor.Value() + "\nCompression yes\nForwardAgent no")
	m.Update(key("ctrl+s"))
	if m.mode != modeHostForm || len(m.form.extras) != 3 {
		t.Fatalf("extra apply failed: mode=%v extras=%+v", m.mode, m.form.extras)
	}
	m.Update(key("tab"))
	m.Update(key("enter"))
	if m.mode != modeConfirm {
		t.Fatalf("editing should require confirmation, mode=%v", m.mode)
	}
	m.Update(key("enter"))
	if m.mode != modeList {
		t.Fatalf("mode after save = %v (status=%q)", m.mode, m.status)
	}
	data, _ := os.ReadFile(path)
	got := string(data)
	for _, want := range []string{"Compression yes", "ForwardAgent no", "LocalForward 8080 localhost:80", "# unknown stays"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q after extra edit:\n%s", want, got)
		}
	}
}

func TestExtraOptionEditorRejectsManagedKey(t *testing.T) {
	m := newTestModel(t)
	m.Update(key("e"))
	m.form.setFocus(fieldExtra)
	m.Update(key("enter"))
	m.extraForm.editor.SetValue("HostName other.example")
	m.Update(key("ctrl+s"))
	if m.mode != modeExtra || m.extraForm == nil {
		t.Fatalf("invalid extras should keep editor open, mode=%v", m.mode)
	}
	if m.extraForm.err == "" {
		t.Fatal("expected validation error")
	}
	m.Update(key("esc"))
	if m.mode != modeHostForm {
		t.Fatalf("esc mode = %v", m.mode)
	}
}

func TestSaveHostReportsCheckFailure(t *testing.T) {
	m := newTestModel(t)
	path := m.ConfigPath
	m.checkConfig = func(string, string) (bool, string) {
		return false, "OpenSSH 校验失败：Bad yes/no argument: maybe"
	}
	m.Update(key("e"))
	m.Update(key("enter")) // overwrite confirmation
	if m.mode != modeConfirm {
		t.Fatalf("mode = %v, want confirm", m.mode)
	}
	_, cmd := m.Update(key("enter"))
	if cmd == nil {
		t.Fatal("expected config check command")
	}
	m.Update(cmd())
	if m.mode != modeError || m.errDialog == nil {
		t.Fatalf("mode=%v dialog=%v, want check error", m.mode, m.errDialog)
	}
	if !strings.Contains(m.errDialog.Title, "OpenSSH 校验失败") {
		t.Fatalf("unexpected dialog title: %q", m.errDialog.Title)
	}
	if !strings.Contains(m.errDialog.Hint, "配置已写入") {
		t.Fatalf("missing backup hint: %q", m.errDialog.Hint)
	}
	if data, err := os.ReadFile(path); err != nil || !strings.Contains(string(data), "Host alpha") {
		t.Fatalf("config not written despite check failure: %v\n%s", err, data)
	}
}

func TestSetupKeyRequiresExplicitConfirmation(t *testing.T) {
	m := newTestModel(t)
	if _, cmd := m.Update(key("p")); cmd != nil || m.mode != modeConfirm {
		t.Fatalf("p should only ask for confirmation: mode=%v cmd=%v", m.mode, cmd)
	}
	view := m.View()
	for _, want := range []string{"设置密钥", "alpha", "alice@alpha.example:2222", "生成一对新密钥", "[y]"} {
		if !strings.Contains(view, want) {
			t.Errorf("confirmation missing %q:\n%s", want, view)
		}
	}
	if _, cmd := m.Update(key("enter")); cmd != nil || m.mode != modeConfirm {
		t.Fatal("Enter must not install the public key")
	}
	if _, cmd := m.Update(key("esc")); cmd != nil || m.mode != modeList || m.confirm != nil || m.busy != "" {
		t.Fatal("Esc should cancel key setup")
	}
	m.Update(key("j"))
	m.Update(key("p"))
	if view := m.View(); !strings.Contains(view, "bob@gamma.example:22") || !strings.Contains(view, "更新 IdentityFile") {
		t.Fatalf("confirmation did not follow selection:\n%s", view)
	}
	if _, cmd := m.Update(key("n")); cmd != nil || m.mode != modeList || m.selectedAlias() != "gamma" {
		t.Fatal("n should cancel and preserve the selection")
	}
}

func TestSetupKeySwitchesIdentity(t *testing.T) {
	m := newTestModel(t)
	for _, path := range []string{"~/.ssh/betterSSH-1/gamma.example", "~/.ssh/betterSSH-2/gamma.example"} {
		before, err := os.ReadFile(m.ConfigPath)
		if err != nil {
			t.Fatal(err)
		}
		m.Update(keySetupFinishedMsg{alias: "gamma", index: m.rows[1].Index, identityFile: path})
		if m.isErr || m.rows[1].IdentityFile != path || m.selectedAlias() != "gamma" {
			t.Fatalf("row = %+v, status = %s", m.rows[1], m.status)
		}
		if !strings.Contains(m.tableRow(m.rows[1], true), path) {
			t.Fatalf("missing new path in list: %s", m.View())
		}
		backup, err := os.ReadFile(m.ConfigPath + ".bak")
		if err != nil || string(backup) != string(before) {
			t.Fatalf("backup does not preserve previous config: %v", err)
		}
		data, err := os.ReadFile(m.ConfigPath)
		want := strings.Replace(testConfig(), "    User bob\n", "    User bob\n    IdentityFile "+path+"\n", 1)
		if err != nil || string(data) != want {
			t.Fatalf("unexpected Host edit: %v\n%s", err, data)
		}
	}
}

func TestSetupKeyCompletion(t *testing.T) {
	m := newTestModel(t)
	m.Update(key("p"))
	if _, cmd := m.Update(key("y")); cmd == nil || m.mode != modeList || m.busy == "" || m.confirm != nil {
		t.Fatalf("y should launch setup: mode=%v busy=%q cmd=%v", m.mode, m.busy, cmd)
	}
	m.Update(key("j"))
	m.Update(keySetupFinishedMsg{alias: "alpha", index: 0, identityFile: "~/.ssh/betterSSH-1/alpha.example"})
	if m.busy != "" || m.isErr || m.selectedAlias() != "alpha" || !strings.Contains(m.status, "alpha") {
		t.Fatalf("setup completion: selection=%q status=%q busy=%q", m.selectedAlias(), m.status, m.busy)
	}
	m.Update(key("p"))
	m.Update(key("y"))
	m.Update(keySetupFinishedMsg{alias: "alpha", err: errors.New("permission denied")})
	if m.mode != modeError || m.busy != "" || !strings.Contains(m.View(), "permission denied") {
		t.Fatalf("setup failure missing from view:\n%s", m.View())
	}
	m.Update(key("esc"))
	if m.mode != modeList || m.selectedAlias() != "alpha" {
		t.Fatal("dismissing setup error should restore the selected host")
	}
}

func TestSearchKeysAndClear(t *testing.T) {
	m := newTestModel(t)
	m.Update(key("/"))
	if m.mode != modeSearch {
		t.Fatalf("mode = %v", m.mode)
	}
	m.Update(key("g"))
	m.Update(key("a"))
	if len(m.visible) != 1 {
		t.Fatalf("visible = %d, want 1", len(m.visible))
	}
	m.Update(key("esc"))
	if m.mode != modeList || m.search.Value() != "" {
		t.Fatalf("mode=%v query=%q", m.mode, m.search.Value())
	}
}

func TestAllViewsRender(t *testing.T) {
	m := newTestModel(t)
	m.width, m.height = 100, 30
	if v := m.View(); !strings.Contains(v, "betterSSH") || !strings.Contains(v, "alpha") {
		t.Fatalf("list view missing content:\n%s", v)
	}
	if v := m.View(); !strings.Contains(v, "挂载点:") || !strings.Contains(v, "~/sshfs/alpha") {
		t.Fatalf("list view does not show mount point:\n%s", v)
	}
	if v := m.View(); !strings.Contains(v, "c 直连") || !strings.Contains(v, "? 全部") {
		t.Fatalf("wide footer missing shortcuts:\n%s", v)
	}
	m.width = 60
	if v := m.View(); !strings.Contains(v, "a 新建") || !strings.Contains(v, "? 帮助") {
		t.Fatalf("narrow footer missing shortcuts:\n%s", v)
	}
	for _, w := range []int{40, 51, 52, 95, 96} {
		m.width = w
		v := m.View()
		if !strings.Contains(v, "? 帮助") && !strings.Contains(v, "? 全部") {
			t.Fatalf("width %d footer missing help key:\n%s", w, v)
		}
		if !strings.Contains(v, "p 设置密钥") {
			t.Fatalf("width %d footer missing key setup:\n%s", w, v)
		}
		if !strings.Contains(v, "q 退出") {
			t.Fatalf("width %d footer truncated before quit:\n%s", w, v)
		}
	}
	m.width = 100
	m.Update(key("e"))
	if v := m.View(); !strings.Contains(v, "编辑 Host") || !strings.Contains(v, "Host 别名") {
		t.Fatalf("form view missing content:\n%s", v)
	}
	m.form = nil
	m.mode = modeList
	m.Update(key("s"))
	if v := m.View(); !strings.Contains(v, "设置") || !strings.Contains(v, "严格挂载模式") {
		t.Fatalf("settings view missing content:\n%s", v)
	}
	m.settingsForm = nil
	m.mode = modeList
	m.Update(key("d"))
	if v := m.View(); !strings.Contains(v, "删除 Host") {
		t.Fatalf("confirm view missing content:\n%s", v)
	}
	m.confirm = nil
	m.mode = modeHelp
	if v := m.View(); !strings.Contains(v, "安全") || !strings.Contains(v, "公钥认证") {
		t.Fatalf("help view missing content:\n%s", v)
	}
	if v := m.View(); !strings.Contains(v, "c 直接连接") || !strings.Contains(v, "p 设置密钥") || !strings.Contains(v, "需按 y") {
		t.Fatalf("help view missing new shortcuts:\n%s", v)
	}
	m.mode = modeMountError
	m.mountFail = &mountFailure{
		prep:    connectPrep{Alias: "alpha", MountPoint: "/tmp/mnt", RemotePath: "/"},
		message: "sshfs 失败：permission denied",
		output:  "fuse: failed",
	}
	if v := m.View(); !strings.Contains(v, "挂载失败") || !strings.Contains(v, "本机挂载点") {
		t.Fatalf("mount error view missing content:\n%s", v)
	}
	m.mountFail = nil
	m.mode = modeMountExists
	m.mountExists = &mountExisting{prep: connectPrep{Alias: "alpha", MountPoint: "/tmp/mnt", RemotePath: "/"}}
	if v := m.View(); !strings.Contains(v, "挂载点已存在") {
		t.Fatalf("existing mount view missing content:\n%s", v)
	}
}

func TestNarrowTerminalResize(t *testing.T) {
	m := newTestModel(t)
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 16})
	if m.width != 40 || m.height != 16 {
		t.Fatalf("size = %dx%d", m.width, m.height)
	}
	if v := m.View(); v == "" {
		t.Fatal("empty narrow view")
	}
	m.Update(key("e"))
	if v := m.View(); v == "" {
		t.Fatal("empty narrow form view")
	}
}

func TestSettingsKeyboardEditing(t *testing.T) {
	m := newTestModel(t)
	m.Update(key("s"))
	if m.mode != modeSettings || m.settingsForm == nil {
		t.Fatalf("mode=%v form=%v", m.mode, m.settingsForm)
	}
	if m.settingsForm.focus != settingMountRoot {
		t.Fatalf("initial focus = %d", m.settingsForm.focus)
	}
	before := m.settingsForm.mountRoot.Value()
	m.Update(key(" "))
	m.Update(key("x"))
	if got := m.settingsForm.mountRoot.Value(); got == before || !strings.Contains(got, " x") {
		t.Fatalf("space not inserted into mount root: %q", got)
	}
	m.Update(key("tab")) // remote path
	if m.settingsForm.focus != settingRemotePath {
		t.Fatalf("focus = %d", m.settingsForm.focus)
	}
	m.Update(key("tab")) // default TERM
	if m.settingsForm.focus != settingTerm {
		t.Fatalf("focus = %d", m.settingsForm.focus)
	}
	m.Update(key("x"))
	if !strings.HasSuffix(m.settingsForm.term.Value(), "x") {
		t.Fatalf("term input = %q", m.settingsForm.term.Value())
	}
	m.Update(key("tab")) // default action
	if m.settingsForm.focus != settingDefaultAction {
		t.Fatalf("focus = %d", m.settingsForm.focus)
	}
	m.Update(key("right"))
	if m.settingsForm.draft.DefaultAction != settings.ActionMountConnect {
		t.Fatalf("default action = %q", m.settingsForm.draft.DefaultAction)
	}
	m.Update(key("tab")) // on mounted
	m.Update(key("tab")) // auto unmount
	if m.settingsForm.focus != settingAutoUnmount {
		t.Fatalf("focus = %d", m.settingsForm.focus)
	}
	m.Update(key(" "))
	if !m.settingsForm.draft.AutoUnmount {
		t.Fatal("auto unmount not toggled")
	}
}

func TestSettingsRejectsInvalidTerm(t *testing.T) {
	m := newTestModel(t)
	m.Update(key("s"))
	m.settingsForm.setFocus(settingTerm)
	m.settingsForm.term.SetValue("xterm 256")
	m.Update(key("enter"))
	if m.mode != modeSettings {
		t.Fatalf("mode = %v", m.mode)
	}
	if m.settingsForm.err == "" || !strings.Contains(m.settingsForm.err, "invalid term") {
		t.Fatalf("err = %q", m.settingsForm.err)
	}
}

func TestSettingsTermSaved(t *testing.T) {
	m := newTestModel(t)
	m.Update(key("s"))
	m.settingsForm.setFocus(settingTerm)
	m.settingsForm.term.SetValue("screen-256color")
	m.Update(key("enter"))
	if m.mode != modeConfirm {
		t.Fatalf("mode = %v", m.mode)
	}
	m.Update(key("enter"))
	if m.mode != modeList {
		t.Fatalf("mode = %v", m.mode)
	}
	if m.settings.Term != "screen-256color" {
		t.Fatalf("term = %q", m.settings.Term)
	}
	got, err := settings.Load(m.SettingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if got.Term != "screen-256color" {
		t.Fatalf("loaded term = %q", got.Term)
	}
}

func TestMountSetupFailureCanContinueUnlessStrict(t *testing.T) {
	m := newTestModel(t)
	m.Update(preparedConnectMsg{
		prep: connectPrep{WantMount: true, Alias: "alpha", HostName: "alpha.example", User: "alice", Port: 22},
		err:  errors.New("sshfs not found"),
	})
	if m.mode != modeMountError || m.mountFail == nil {
		t.Fatalf("mode=%v fail=%v", m.mode, m.mountFail)
	}
	if m.mountFail.strict {
		t.Fatal("strict mode should be off by default")
	}
	_, cmd := m.Update(key("enter"))
	if m.mode != modeList || cmd == nil {
		t.Fatalf("expected continue-to-ssh cmd, mode=%v cmd=%v", m.mode, cmd)
	}

	m.settings.StrictMount = true
	m.mode = modeList
	m.Update(preparedConnectMsg{
		prep: connectPrep{WantMount: true, Alias: "alpha", HostName: "alpha.example", User: "alice", Port: 22},
		err:  errors.New("sshfs not found"),
	})
	m.Update(key("enter"))
	if m.mode != modeMountError {
		t.Fatalf("strict mode should not continue, mode=%v", m.mode)
	}
}

func TestSSHExitPromptsAndKeepsMount(t *testing.T) {
	m := newTestModel(t)
	m.isMounted = func(string) (bool, error) { return true, nil }
	m.settings.AutoUnmount = false
	m.Update(sshFinishedMsg{prep: connectPrep{
		Alias: "alpha", WantMount: true, MountPoint: "~/sshfs/alpha", RemotePath: "/",
	}})
	if m.mode != modeSSHExit || m.sshExit == nil {
		t.Fatalf("expected SSH exit prompt, mode=%v prompt=%v", m.mode, m.sshExit)
	}
	if v := m.View(); !strings.Contains(v, "是否继续保留") || !strings.Contains(v, "~/sshfs/alpha") {
		t.Fatalf("prompt view missing mount point:\n%s", v)
	}
	m.Update(key("enter"))
	if m.mode != modeList || m.sshExit != nil {
		t.Fatalf("mode=%v prompt=%v", m.mode, m.sshExit)
	}
	if !strings.Contains(m.status, "已保留挂载") {
		t.Fatalf("status = %q", m.status)
	}
}

func TestListShortcutKeys(t *testing.T) {
	m := newTestModel(t)

	m.Update(key("a"))
	if m.mode != modeHostForm || m.form == nil || m.form.editing {
		t.Fatalf("a should open new host form: mode=%v form=%v", m.mode, m.form)
	}
	m.Update(key("esc"))
	if m.mode != modeList {
		t.Fatalf("esc mode = %v", m.mode)
	}

	m.Update(key("n"))
	if m.mode != modeHostForm || m.form == nil || m.form.editing {
		t.Fatalf("n alias should open new host form: mode=%v form=%v", m.mode, m.form)
	}
	m.Update(key("esc"))

	for _, shortcut := range []string{"P", "x"} {
		if _, cmd := m.Update(key(shortcut)); cmd != nil || m.mode != modeList {
			t.Fatalf("obsolete shortcut %q triggered an action", shortcut)
		}
	}

	m.settings.DefaultAction = settings.ActionMountConnect
	_, cmd := m.Update(key("c"))
	if m.mode != modeList || cmd == nil {
		t.Fatalf("c should prepare direct connect: mode=%v cmd=%v", m.mode, cmd)
	}
	msg, ok := cmd().(preparedConnectMsg)
	if !ok || msg.err != nil || msg.prep.WantMount {
		t.Fatalf("c connect prep = %#v", msg)
	}
}

func TestUnmountConfirmRequiresExplicitY(t *testing.T) {
	m := newTestModel(t)
	m.isMounted = func(string) (bool, error) { return true, nil }
	m.Update(key("u"))
	if m.mode != modeConfirm || m.confirm == nil || m.confirm.kind != confirmUnmount {
		t.Fatalf("u should open unmount confirm: mode=%v confirm=%+v", m.mode, m.confirm)
	}
	if _, cmd := m.Update(key("enter")); cmd != nil || m.mode != modeConfirm {
		t.Fatalf("Enter must not confirm unmount: mode=%v cmd=%v", m.mode, cmd)
	}
	_, cmd := m.Update(key("y"))
	if cmd == nil || m.mode != modeList {
		t.Fatalf("y should start unmount: mode=%v cmd=%v", m.mode, cmd)
	}
	if !strings.Contains(m.busy, "卸载") {
		t.Fatalf("busy = %q", m.busy)
	}
}

func TestEmptyListEnterOpensNewHost(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := New(Options{
		ConfigPath:   path,
		SettingsPath: filepath.Join(dir, "settings.json"),
	})
	if err != nil {
		t.Fatal(err)
	}
	m.Update(key("enter"))
	if m.mode != modeHostForm || m.form == nil || m.form.editing {
		t.Fatalf("Enter on empty list should open new host form: mode=%v form=%v", m.mode, m.form)
	}
}

func TestMountExistsEnterReusesExisting(t *testing.T) {
	m := newTestModel(t)
	m.mountExists = &mountExisting{prep: connectPrep{
		Alias: "alpha", HostName: "alpha.example", User: "alice", Port: 2222,
		MountPoint: "/tmp/mnt", RemotePath: "/", WantMount: true,
	}}
	m.mode = modeMountExists
	_, cmd := m.Update(key("enter"))
	if cmd == nil || m.mode != modeList || m.mountExists != nil {
		t.Fatalf("Enter should reuse existing mount: mode=%v msg=%v cmd=%v", m.mode, m.mountExists, cmd)
	}
	if !strings.Contains(m.status, "复用已有挂载点") {
		t.Fatalf("status = %q", m.status)
	}
}

func TestSSHExitPromptUnmount(t *testing.T) {
	m := newTestModel(t)
	m.isMounted = func(string) (bool, error) { return true, nil }
	m.settings.AutoUnmount = false
	m.Update(sshFinishedMsg{prep: connectPrep{
		Alias: "alpha", WantMount: true, MountPoint: "~/sshfs/alpha", RemotePath: "/",
	}})
	_, cmd := m.Update(key("u"))
	if cmd == nil {
		t.Fatal("expected unmount command")
	}
	if m.mode != modeList || m.sshExit != nil {
		t.Fatalf("mode=%v prompt=%v", m.mode, m.sshExit)
	}
	if !strings.Contains(m.busy, "卸载") {
		t.Fatalf("busy = %q", m.busy)
	}
}

func TestSSHExitAutoUnmountSkipsPrompt(t *testing.T) {
	m := newTestModel(t)
	m.isMounted = func(string) (bool, error) { return true, nil }
	m.settings.AutoUnmount = true
	_, cmd := m.Update(sshFinishedMsg{prep: connectPrep{
		Alias: "alpha", WantMount: true, MountPoint: "~/sshfs/alpha", RemotePath: "/",
	}})
	if m.mode == modeSSHExit || m.sshExit != nil {
		t.Fatal("auto_unmount should not prompt")
	}
	if cmd == nil {
		t.Fatal("expected auto-unmount command")
	}
}
