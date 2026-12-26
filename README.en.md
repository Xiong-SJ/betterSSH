# betterSSH

**English** | [中文](README.md)

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](#dependencies)
[![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20macOS-2E7D32)](#dependencies)
[![TUI](https://img.shields.io/badge/TUI-Bubble%20Tea-7D4CDB)](https://github.com/charmbracelet/bubbletea)

`betterSSH` is a legitimate, safety-first SSH connection and config manager. It treats `~/.ssh/config` as the single source of truth for hosts, ships both a TUI and a CLI, and supports fuzzy search, block-level non-destructive editing, sshfs mounts followed by the native `ssh` client, and password autofill via the OS keyring plus OpenSSH AskPass.

It does **not** implement the SSH protocol, call `sshpass`, or provide brute-force, unauthorized-access, or any other offensive capability.

> All hostnames, usernames, IPs, and paths in this document are fictitious examples (`example.com`, `alice`) and do not correspond to any real environment. Re-check your screenshots and samples before publishing to GitHub.

```
┌ betterSSH  ~/.ssh/config  2 hosts ─────────────────────────────────────┐
│ Mount: ~/sshfs/prod  ←  prod:/   (m mount & connect)                   │
│   ALIAS    HOSTNAME                 USER    PORT  IDENTITYFILE         │
│ > prod     prod.example.com         alice   22    ~/.ssh/id_ed25519     │
│   staging  staging.example.com      deploy  2222  ~/.ssh/id_staging     │
└────────────────────────────────────────────────────────────────────────┘
```

## Features

- List, fuzzy-search, create, edit, and delete hosts in `~/.ssh/config`.
- Deleting a host also deletes its password from the OS keyring.
- Writes are block-level updates that preserve comments, blank lines, ordering, unknown fields, and unmanaged fields.
- Before every write, a `config.bak` backup is created; the config is replaced atomically via a temp file in the same directory, and concurrent external modifications are rejected.
- Edit common fields: `HostName`, `User`, `Port`, `IdentityFile`, `ProxyJump`, `ServerAliveInterval`.
- The edit form includes an **extra options** editor for arbitrary OpenSSH directives, one per line (e.g. `Compression yes`, `LocalForward 8080 localhost:80`). After saving, the config is validated with `ssh -G`; on failure a dialog is shown and `config.bak` is kept.
- Injects the configured default `TERM` (default `xterm-256color`, editable in settings) into SSH sessions; an existing `TERM` is replaced, never duplicated.
- The main view shows the selected host's local mount point and remote path.
- Mounts with sshfs, then launches native `ssh <alias>`; supports strict mount mode, handling of existing mounts, and manual/automatic unmount.
- After SSH exits, asks whether to keep the mount or unmount and release it; can be automated via settings.
- Passwords are stored only in the OS keyring and autofilled at connect time through OpenSSH AskPass.
- Every host-key confirmation from OpenSSH (first connection, missing `known_hosts` entry, key acceptance, etc.) is shown on the controlling terminal for the user to answer `yes`/`no`/fingerprint; it is never auto-accepted.
- Provides both a TUI and CLI subcommands that skip the TUI entirely.
- Settings live separately in `~/.config/betterSSH/settings.json`, so the SSH config stays clean.
- No SSH client reimplementation, no `sshpass`, and no passwords in argv, environment variables, config files, or logs.

## Who it is for

- People who maintain many servers and want to browse and edit `~/.ssh/config` quickly.
- People who mount remote directories with sshfs locally and then use native `ssh`.
- People who want to add, modify, delete, inspect, mount, and unmount hosts from scripts without entering the TUI.
- People who refuse to store plaintext passwords in config files or databases.

## Dependencies

| Dependency | Required for | Notes |
|---|---|---|
| Go 1.22+ | Building | Compiles to a single binary |
| OpenSSH client | Required | Uses the system `ssh`; AskPass autofill needs OpenSSH 8.4+ |
| sshfs | Mounting | Install sshfs on Linux; macFUSE + sshfs on macOS |
| FUSE | Mounting | Linux needs `/dev/fuse` and `fusermount`/`fusermount3`; macOS needs macFUSE |
| OS keyring | Saving passwords | Linux Secret Service (GNOME Keyring/KWallet, etc.); macOS Keychain; Windows Credential Manager |

Linux install examples:

```bash
# Debian / Ubuntu
sudo apt install sshfs fuse3 openssh-client

# Arch Linux
sudo pacman -S sshfs fuse3 openssh

# Fedora
sudo dnf install fuse-sshfs fuse3 openssh-clients
```

macOS:

```bash
brew install --cask macfuse
brew install sshfs
```

After installing macFUSE you usually need to reboot and allow the extension under System Settings → Privacy & Security.

> Windows support is experimental. See [Testing on Windows](#testing-on-windows).

## Installation

```bash
git clone https://github.com/Xiong-SJ/betterSSH.git
cd betterSSH

make build          # produces bin/betterSSH
make test           # go test ./...
make check          # gofmt + go vet + test + build

sudo make install   # installs to /usr/local/bin/betterSSH by default
# or
go install ./cmd/betterSSH
```

You can also build directly:

```bash
go build -o betterSSH ./cmd/betterSSH
./betterSSH help
```

### Testing on Windows

Install Go 1.22+ and the Windows OpenSSH client, then open PowerShell in the project root. These commands build betterSSH, list hosts from `%USERPROFILE%\.ssh\config`, and connect directly using the system `ssh.exe`. Replace `prod` with an existing Host alias.

```powershell
go build -o betterSSH.exe ./cmd/betterSSH
.\betterSSH.exe list
.\betterSSH.exe connect prod --no-mount
```

Windows mount path validation passed under Wine, including checks that reject drive roots and UNC share roots. Automatic mounting, mount detection, and unmounting are unavailable on Windows. Interactive connections, configuration writes, and Credential Manager integration remain unverified on native Windows.

## Quick start

### Launch the TUI

```bash
betterSSH
# or explicitly
betterSSH tui
```

The TUI reads `~/.ssh/config` on startup. Press `/` to search, `Enter` for the default action, `m` to force mount-and-connect.

### Common CLI commands

```bash
betterSSH list
betterSSH show prod
betterSSH connect prod
betterSSH mount prod
betterSSH unmount prod --yes
```

## CLI reference

| Command | Purpose |
|---|---|
| `betterSSH list` / `ls` | List hosts |
| `betterSSH show <alias>` / `get` | Show resolved fields, mount point, remote path, mount state, and keyring key |
| `betterSSH connect <alias>` / `ssh` | Launch native SSH; the default action comes from `default_action` in settings |
| `betterSSH mount <alias>` | Run only the sshfs mount and exit, leaving it mounted |
| `betterSSH unmount <alias>` / `umount` | Unmount; requires confirmation unless `--yes` |
| `betterSSH add <alias> [flags]` | Add a host |
| `betterSSH edit <alias> [flags]` | Modify common fields while preserving comments and unknown fields; requires confirmation unless `--yes` |
| `betterSSH remove <alias>` / `rm` / `delete` | Delete a host and its keyring password; requires confirmation unless `--yes` |

### CLI examples

```bash
# Show final connection parameters, mount point, and current mount state
betterSSH show prod

# Connect using the default action from settings
betterSSH connect prod

# Force mount-and-connect; unmount the mount created by this run when SSH exits
betterSSH connect prod --mount --unmount-after

# Connect only, no mount
betterSSH connect prod --no-mount

# Mount only and return immediately
betterSSH mount prod
betterSSH mount prod --remote /srv/app --mountpoint ~/mnt/prod
betterSSH mount prod --remount

# Unmount (add --yes in scripts)
betterSSH unmount prod --yes

# Add / edit / remove a host; flags may appear before or after the alias
betterSSH add beta --hostname beta.example.com --user bob --port 2200
betterSSH edit beta --identity-file ~/.ssh/id_beta --yes
betterSSH remove beta --yes
```

Fields supported by `add` / `edit`:

```text
--hostname  --user  --port  --identity-file  --proxy-jump  --server-alive
--option 'Key Value'   # repeatable; appends an arbitrary OpenSSH directive
```

`edit --option` appends to the end of the host block; it does not replace an existing directive with the same name. To modify existing extra directives, use the TUI **extra options** editor. Empty `--option` values are rejected.

CLI behavior notes:

- `connect` reads `default_action`; `--mount` forces mount-then-connect, `--no-mount` forces connect-only.
- `connect --mount` reuses an existing mount point and prints its path.
- `connect --mount` accepts `--remote` / `--mountpoint` as per-run overrides.
- After SSH exits, if `auto_unmount=true` and this run created the mount, it is unmounted automatically; `--unmount-after` does the same explicitly. Otherwise the mount is kept and the unmount command is printed.
- `mount` never unmounts on exit; it prints the full mount path.
- `--mountpoint` / `--remote` are per-run overrides and are not written to settings. Pass the same `--mountpoint` when unmounting a custom mount point later.
- `edit` / `remove` / `unmount` require typing `y` unless `--yes` is passed (useful in CI/scripts).
- `remove` deletes the host and then its keyring password. If password deletion fails, the host stays deleted and the key plus error are reported.
- Passwords are never accepted as CLI arguments. CLI `connect` / `mount` reuse a password from the OS keyring and autofill it via AskPass; saving passwords still happens in the TUI via `p` or the edit form.
- CLI operations also honor `config.bak` backups and external-modification detection.
- After `add` / `edit` writes the file, `ssh -G -F <config> <alias>` performs a parse-only, no-connect syntax check. If it fails, the config remains written; the command prints a warning with the backup path and keeps its exit code.
- The `ssh` process started by `connect` inherits `term` from settings (default `xterm-256color`), replacing the caller's existing `TERM`.

## TUI key bindings

| Key | Action |
|---|---|
| `Enter` | Run the "default action" (connect by default; can be changed to mount-and-connect) |
| `m` / `M` | **Mount and connect** (forced action) |
| `e` | Edit the selected host (overwriting an existing host requires confirmation) |
| `n` | Create a host |
| `d` | Delete the host and its keyring password (confirmation) |
| `u` | Unmount the selected host's mount point (confirmation) |
| `s` | Settings (mount, connection actions, default `TERM`) |
| `p` | Save a password to the OS keyring (input + write confirmation) |
| `x` | Delete the saved password (confirmation) |
| `/` | Fuzzy search; `Esc` clears, `Enter` keeps the filter |
| `r` | Reload config and settings from disk |
| `?` | Help, dependency checks, security notes |
| After SSH exits | `Enter`/`k` keep the mount, `u` unmount and release, `Esc` leave as is |
| `q` / `Ctrl+C` | Quit |

While editing a host, the **extra options** row in the form opens a multi-line editor with `Enter`: one `Key Value` directive per line; text after `#` is treated as an inline comment. `Ctrl+S` applies and returns to the form, `Esc` discards this extra-options edit. After saving, the OpenSSH validation result is shown; on failure a dialog appears, but the written file and `config.bak` are kept. Close the dialog and press `e` to fix it.

Many terminals cannot distinguish `Ctrl+M` from `Enter` (both are CR), so use the unambiguous `m` for forced mount. The `Enter` behavior is configurable:

- `connect`: only start `ssh <alias>`.
- `mount-connect`: sshfs mount first, then start `ssh <alias>`.

## Mount and connection flow

1. Read HostName, User, Port, IdentityFile, and ProxyJump from the resolved host.
2. Compute the mount point (default `~/sshfs/<alias>`) and create the directory.
3. The main view shows the mount point and remote path ahead of time; the terminal also prints a clear target before mounting/launching ssh.
4. If already mounted:
   - The TUI follows the `on_mounted` setting (ask / reuse / unmount first);
   - CLI `mount` / `connect --mount` reuse it by default and print the path.
5. Run a command like:

   ```text
   sshfs alice@example.com:/ ~/sshfs/example \
     -p 22 -o IdentityFile=~/.ssh/id_ed25519 \
     -o reconnect -o ServerAliveInterval=15
   ```

6. After a successful mount, run native `ssh <alias>` and hand the terminal over to OpenSSH completely; the process environment includes `term` from settings (default `xterm-256color`).
7. When the SSH session exits:
   - The TUI asks whether to keep or unmount by default;
   - The CLI keeps the mount and prints the unmount command by default, or unmounts automatically with `--unmount-after` / `auto_unmount=true`.
8. On mount failure, the reason and hints are shown. Continuing to SSH is allowed by default; strict mode aborts.

Mount-point safety checks reject filesystem roots (such as `/` or `C:\` on Windows), the user's home directory, and all its ancestors to avoid hiding important data.

## Settings

Path: `~/.config/betterSSH/settings.json` (honors `XDG_CONFIG_HOME`), mode `0600`.

```json
{
  "version": 1,
  "mount_root": "~/sshfs",
  "remote_path": "/",
  "term": "xterm-256color",
  "default_action": "connect",
  "on_mounted": "ask",
  "auto_unmount": false,
  "strict_mount": false,
  "mount_points": {
    "prod": "~/mnt/prod"
  },
  "remote_paths": {
    "prod": "/srv/app"
  }
}
```

- `mount_root` supports `~` and the `{alias}` placeholder, e.g. `/mnt/{alias}`.
- `term`: the `TERM` value injected when launching `ssh`, default `xterm-256color`; editable directly in the TUI `s` settings. Only printable ASCII, up to 64 characters.
- `mount_points` / `remote_paths` override per host alias; currently edited by hand in JSON.
- `default_action`: `connect` or `mount-connect`.
- `on_mounted`: `ask` / `unmount` / `use`.
- `auto_unmount`: skip the prompt after an SSH session and unmount automatically. Off by default.
- `strict_mount`: forbid connecting after a mount failure. Off by default.

## Passwords and AskPass

### Storage

- service: `betterSSH`
- key: `<user>@<hostname>:<port>`, e.g. `alice@example.com:22`
- implementation: `github.com/zalando/go-keyring`
- Plaintext passwords are never stored in config, SQLite, JSON, logs, argv, or environment variables.

Where to save:

- In the edit-host form, press `Ctrl+S` to enable "save password", then enter it and save;
- On the main screen, press `p` to save a password for the selected host;
- On the main screen, press `x` to delete a saved password.

> The tool does not intercept password prompts in a native `ssh` session started for the first time; host-key confirmations still appear. Save the password through the entry points above before the first connection.

### AskPass mechanism

At connect time, if the keyring holds a password and `ssh -V` reports OpenSSH >= 8.4:

```text
SSH_ASKPASS=<absolute path to the current betterSSH executable>
SSH_ASKPASS_REQUIRE=force
SSH_ENHANCED_ASKPASS=1
SSH_ENHANCED_ASKPASS_KEY=alice@example.com:22
```

The environment contains only the keyring key, never the password. When OpenSSH needs a password it calls:

```bash
betterSSH askpass "alice@example.com's password:"
```

The hidden AskPass mode handles two cases:

- Ordinary password prompt: read the password from the OS keyring and write it only to stdout.
- Host-key/confirmation prompt (`SSH_ASKPASS_PROMPT=confirm`, or prompt text containing `Are you sure you want to continue connecting`, `(yes/no`, etc.): **every time** it appears, show OpenSSH's original prompt on the controlling terminal `/dev/tty`, read the user's `yes`/`no`/fingerprint, and write only that answer to stdout. Without a usable controlling terminal it fails outright; it never auto-answers `yes`.

Error messages contain only a generic failure reason, never the password. Prompt text is used solely to distinguish confirmations from password prompts and is never treated as a password source.

If OpenSSH is older than 8.4, AskPass is unavailable, or keyring reads fail, the program strips the AskPass environment variables, falls back to terminal input, and reports this in the UI/CLI.

## Security design

- No `sshpass`.
- Passwords never appear in command-line arguments, environment variables, config files, logs, or error messages.
- Passwords are written only to the OS keyring; AskPass writes the password to stdout, as required by the OpenSSH protocol.
- Host-key confirmations are never auto-accepted; every confirmation prompt is shown on `/dev/tty` for the user to answer.
- When a host key has changed, OpenSSH rejects the connection outright and usually does not offer a `yes/no` prompt; betterSSH never auto-accepts changes or rewrites `known_hosts`, so the user must resolve it manually.
- If a config already exists, it is backed up to `config.bak` (mode `0600`) before writing.
- Writes use a temp file + atomic `rename`; a failed write does not damage the original file.
- Disk contents are compared before saving; if another program modified the file, `ErrModified` is returned and the overwrite is refused.
- Deleting a host (along with its keyring password), overwriting a host, unmounting, deleting a password, and saving settings all require confirmation.
- Mount points cannot be filesystem roots, the user's home directory, or any of its ancestors.
- SSH and sshfs are invoked directly via `os/exec` with argv, never through a shell, preventing injection.
- Child exit codes, `Ctrl+C`, and terminal resizes are handled.
- `.gitignore` excludes private keys, certificates, `.env`, build artifacts, and local caches by default to reduce accidental commits.

> Note: `.gitignore` only reduces the chance of accidental commits; it does not replace a pre-commit check. Before publishing, run `git status` and confirm there is no sensitive information.

## Architecture

```text
cmd/betterSSH/
  main.go              Entry point, command dispatch, AskPass
  cli.go               CLI subcommands
internal/config        Block parsing, effective-value resolution, non-destructive write-back, backups
internal/keyring       Keyring wrapper and key generation
internal/settings      Tool settings read/write and validation
internal/ssh           ssh/sshfs command construction, AskPass, version probing
internal/mount         Mount-point safety, mount state, Linux/macOS unmount
internal/tui           Bubble Tea model, forms, views, message flow
internal/version       Version injection
```

External commands are injected through interfaces such as `mount.Runner`; `internal/ssh` command construction and AskPass logic are independently testable.

## Development and testing

```bash
make fmt       # gofmt
make vet       # go vet ./...
make test      # go test ./...
make build     # build bin/betterSSH
make check     # full check
```

Test coverage includes:

- config parsing, comment/unknown-field preservation, CRLF, backups, external-modification rejection, wildcard/default resolution.
- keyring key generation.
- ssh/sshfs arguments, IPv6, AskPass environment, AskPass password vs. host-key confirmation split, version parsing, `TERM` injection, and `ssh -G` validation.
- extra-options parsing, validation, preserving write-back, the TUI editor, and CLI `--option`.
- settings defaults, persistence, `TERM` validation/fallback, mount-point computation.
- mount table parsing, safety checks, Linux unmount fallback.
- TUI list filtering, delete confirmation, edit-overwrite confirmation, password saving, search, and post-SSH keep/unmount branches.
- CLI argument parsing, add/edit/remove, show, unmounted state, `--yes` confirmation, and exit codes for each subcommand.

## Known limitations

- Hosts pulled in via `Include` are not expanded, listed, or edited; `Match` blocks are preserved verbatim but not shown in the TUI.
- Wildcard hosts (e.g. `Host *`, `Host *.example`) are preserved but not listed as connection targets.
- Common fields in the TUI are managed by the structured form; other directives are edited line by line in the **extra options** editor, and untouched lines keep their original bytes. Duplicate managed fields update only the first occurrence; clearing a field deletes all duplicate lines for it.
- Extra options are one directive per line; `#` inside a value must be quoted per OpenSSH rules, otherwise it is treated as an inline comment.
- Post-save validation only runs `ssh -G` to check syntax and parse results; it does not verify network reachability, host keys, or login permissions.
- `ssh -G` evaluates `Match` per OpenSSH semantics; if the config contains `Match exec`, that command runs during validation (the same as normal SSH config reading).
- `config.bak` is overwritten with the most recent pre-write backup each time; no history is kept.
- If the config is a symlink, the symlink target is written; the backup is created next to the link path (`<link path>.bak`).
- Password keys are based on User + HostName + Port. Changing any of these does not migrate old keyring entries; press `x` to delete the old one and `p` to save a new one.
- Deleting a host automatically deletes the password for the currently resolved `User + HostName + Port`; if those were changed earlier, old keyring entries are not migrated or deleted automatically.
- Password autofill is unavailable on OpenSSH < 8.4 and falls back to terminal input.
- sshfs mounting depends on the remote SFTP subsystem and permissions; a successful mount of `/` does not mean everything is readable. If permissions are insufficient, use `~` or set a directory via `remote_paths`.
- Headless Linux without Secret Service may have no usable keyring; saving passwords then fails, but plain SSH still works.
- On Windows, AskPass cannot prompt for host key confirmation. For the first connection, run `ssh prod` in PowerShell with your actual alias and verify the fingerprint before accepting the key.
- Terminals usually cannot distinguish `Ctrl+M` from `Enter`; use `m` for forced mount.

## Contributing

Issues and pull requests are welcome. Before submitting, make sure:

1. `make check` passes.
2. No real hosts, IPs, usernames, SSH private keys, passwords, certificates, or logs are committed.
3. Screenshots and sample data use fictitious values such as `example.com` and `alice`.

## Disclaimer

This project is intended only for legitimate SSH connections and host configuration management. Follow the access policies of the target servers; the authors are not responsible for misuse.

## License

This project is released under the MIT License.
