# betterSSH

**English** | [中文](README.md)

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](#dependencies)
[![Release](https://img.shields.io/badge/release-v0.3.0-blue)](https://github.com/Xiong-SJ/betterSSH/releases/tag/v0.3.0)
[![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Windows%20%28beta%29-2E7D32)](#dependencies)
[![TUI](https://img.shields.io/badge/TUI-Bubble%20Tea-7D4CDB)](https://github.com/charmbracelet/bubbletea)

`betterSSH` manages hosts in `~/.ssh/config` through a TUI and CLI. It supports fuzzy search, block-level editing, SSH key setup, and sshfs mounts. Connections use the system OpenSSH client.

> **Upgrading from v0.2.x to v0.3.0** — Connections and mounts now require public-key authentication. If your key already works, press `c` to connect. If you previously used a password, press `p` to set up a key and follow the initial OpenSSH prompts. Each confirmation generates a fresh key and keeps existing grants. Passwords in your system credential manager remain untouched.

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
- Press `p` to install a public key and verify login for the selected host.
- Writes are block-level updates that preserve comments, blank lines, ordering, unknown fields, and unmanaged fields.
- Before every write, a `config.bak` backup is created; the config is replaced atomically via a temp file in the same directory, and concurrent external modifications are rejected.
- Edit common fields: `HostName`, `User`, `Port`, `IdentityFile`, `ProxyJump`, `ServerAliveInterval`.
- The edit form includes an **extra options** editor for arbitrary OpenSSH directives, one per line (e.g. `Compression yes`, `LocalForward 8080 localhost:80`). After saving, the config is validated with `ssh -G`; on failure a dialog is shown and `config.bak` is kept.
- Injects the configured default `TERM` (default `xterm-256color`, editable in settings) into SSH sessions; an existing `TERM` is replaced, never duplicated.
- The main view shows the selected host's local mount point and remote path.
- Mounts with sshfs, then launches native `ssh -o PreferredAuthentications=publickey -- <alias>`; supports strict mount mode, handling of existing mounts, and manual/automatic unmount.
- After SSH exits, asks whether to keep the mount or unmount and release it; can be automated via settings.
- Connections and mounts use public-key authentication, with support for `ssh-agent`.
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
| OpenSSH client | Required | Connections use `ssh`. Key setup also requires `ssh-keygen`. |
| sshfs | Mounting | Install sshfs on Linux; macFUSE + sshfs on macOS |
| FUSE | Mounting | Linux needs `/dev/fuse` and `fusermount`/`fusermount3`; macOS needs macFUSE |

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

### Download a prebuilt binary

Download the archive for your system and `SHA256SUMS` from the [v0.3.0 release](https://github.com/Xiong-SJ/betterSSH/releases/tag/v0.3.0). Choose `.tar.gz` for Linux and macOS (`darwin`) or `.zip` for Windows. Select `amd64` for 64-bit Intel and AMD processors or `arm64` for Apple Silicon and other ARM64 devices.

Extract the archive and run `./betterSSH version` (`.\betterSSH.exe version` in PowerShell). It should print `betterSSH v0.3.0`. Prebuilt binaries do not require Go.

### Build from source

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

Install the Windows OpenSSH client and open PowerShell in the extracted directory. These commands list hosts from `%USERPROFILE%\.ssh\config` and connect directly using the system `ssh.exe`. Replace `prod` with an existing Host alias.

```powershell
.\betterSSH.exe list
# Run the next command only if you need a new key
.\betterSSH.exe setup-key prod
.\betterSSH.exe connect prod --no-mount
```

Windows clients can set up public keys on POSIX servers. Interactive setup remains unverified on native Windows. Automatic mounting, mount detection, and unmounting are unavailable on Windows.

## Quick start

### Launch the TUI

```bash
betterSSH
# or explicitly
betterSSH tui
```

The TUI reads `~/.ssh/config` on startup. Press `/` to search, `Enter` for the default action, `c` to connect directly, `m` to force mount-and-connect, and `?` for all shortcuts.

### Common CLI commands

```bash
betterSSH list
betterSSH show prod
betterSSH setup-key prod
betterSSH connect prod
betterSSH mount prod
betterSSH unmount prod --yes
```

## CLI reference

| Command | Purpose |
|---|---|
| `betterSSH list` / `ls` | List hosts |
| `betterSSH show <alias>` / `get` | Show resolved fields, mount point, remote path and mount state |
| `betterSSH setup-key <alias> [--yes]` | Install a public key and verify login |
| `betterSSH connect <alias>` / `ssh` | Launch native SSH; the default action comes from `default_action` in settings |
| `betterSSH mount <alias>` | Run only the sshfs mount and exit, leaving it mounted |
| `betterSSH unmount <alias>` / `umount` | Unmount; requires confirmation unless `--yes` |
| `betterSSH add <alias> [flags]` | Add a host |
| `betterSSH edit <alias> [flags]` | Modify common fields while preserving comments and unknown fields; requires confirmation unless `--yes` |
| `betterSSH remove <alias>` / `rm` / `delete` | Delete a local host entry after confirmation or with `--yes` |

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
- `setup-key --yes` skips only the installation confirmation. OpenSSH still handles host verification, initial authentication, and key passphrases.
- CLI operations also honor `config.bak` backups and external-modification detection.
- After `add` / `edit` writes the file, `ssh -G -F <config> <alias>` performs a parse-only, no-connect syntax check. If it fails, the config remains written; the command prints a warning with the backup path and keeps its exit code.
- The `ssh` process started by `connect` inherits `term` from settings (default `xterm-256color`), replacing the caller's existing `TERM`.

## TUI key bindings

| Key | Action |
|---|---|
| `Enter` | Run the "default action" (connect by default; can be changed to mount-and-connect); opens a new host form when the list is empty |
| `c` | Connect directly to the selected host (no mount) |
| `m` / `M` | **Mount and connect** (forced action) |
| `e` | Edit the selected host (overwriting an existing host requires confirmation) |
| `a` / `n` | Create a host |
| `d` | Delete the host entry (requires explicit `y` confirmation) |
| `u` | Unmount the selected host's mount point (requires explicit `y` confirmation) |
| `s` | Settings (mount, connection actions, default `TERM`) |
| `p` | Set up key login after verifying the target and pressing `y` |
| `/` | Fuzzy search; `Esc` clears, `Enter` keeps the filter |
| `r` | Reload config and settings from disk |
| `?` | Help, dependency checks, security notes |
| After SSH exits | `Enter`/`k` keep the mount, `u` unmount and release, `Esc` leave as is |
| Mount point exists | `Enter`/`c` reuse the existing mount and connect, `u` unmount and remount |
| `q` / `Ctrl+C` | Quit |

> Key setup, host deletion and unmounting require an explicit `y`; `Enter` does not confirm them. Normal saves confirm with `Enter` or `y`; `Esc`/`n` cancels. The main screen footer shows the common keys; press `?` for the full list.

While editing a host, the **extra options** row in the form opens a multi-line editor with `Enter`: one `Key Value` directive per line; text after `#` is treated as an inline comment. `Ctrl+S` applies and returns to the form, `Esc` discards this extra-options edit. After saving, the OpenSSH validation result is shown; on failure a dialog appears, but the written file and `config.bak` are kept. Close the dialog and press `e` to fix it.

Many terminals cannot distinguish `Ctrl+M` from `Enter` (both are CR), so use the unambiguous `m` for forced mount. The `Enter` behavior is configurable:

- `connect`: only start `ssh -o PreferredAuthentications=publickey -- <alias>`.
- `mount-connect`: sshfs mount first, then start `ssh -o PreferredAuthentications=publickey -- <alias>`.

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
     -o PreferredAuthentications=publickey -o reconnect -o ServerAliveInterval=15
   ```

6. After a successful mount, run native `ssh -o PreferredAuthentications=publickey -- <alias>` and hand the terminal over to OpenSSH completely; the process environment includes `term` from settings (default `xterm-256color`).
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

## Set up key login

Press `c` for routine connections. **Each confirmed `p` action or `betterSSH setup-key prod` invocation generates a fresh key pair.** Check the remote account and press `y` to continue.

1. `ssh-keygen` creates an Ed25519 key pair in a new `~/.ssh/betterSSH-<random number>/` directory. The private key uses the resolved `HostName`, for example `db.example.com`, and the public key is `db.example.com.pub`. If `HostName` is absent, the alias is used. IPv6 `:` and `%` characters become `_`. Choose a passphrase when prompted.
2. Verify the host fingerprint and authenticate through OpenSSH. The server may ask for your account password during setup. Only the public key goes to the server. The private key stays on your machine.
3. The remote account needs a POSIX shell, `awk`, and a writable home directory. Setup appends the public key to `~/.ssh/authorized_keys` and sets the directory and file modes to `700` and `600`. Old private keys and grants remain intact. If you want to retire a key, revoke it separately after confirming the new key works.
4. After verification, setup backs up `~/.ssh/config`, updates the first `IdentityFile` in the selected Host block or adds one, and refreshes the list. This applies to all aliases in that block. Failed verification leaves the config unchanged and retains the generated key and any installed public key.

Normal connections and mounts use public-key authentication only. Encrypted keys may prompt for a passphrase. You can use `ssh-agent` to manage them. Removing a host leaves local keys and remote grants intact. The app no longer accesses passwords saved by older versions. To remove those records, use your system credential manager to delete the corresponding `betterSSH` entries.

## Security design

- No `sshpass`.
- Passwords never appear in command-line arguments, environment variables, config files, logs, or error messages.
- OpenSSH handles host key verification. betterSSH never answers confirmation prompts automatically.
- When a host key has changed, OpenSSH rejects the connection outright and usually does not offer a `yes/no` prompt; betterSSH never auto-accepts changes or rewrites `known_hosts`, so the user must resolve it manually.
- If a config already exists, it is backed up to `config.bak` (mode `0600`) before writing.
- Writes use a temp file + atomic `rename`; a failed write does not damage the original file.
- Disk contents are compared before saving; if another program modified the file, `ErrModified` is returned and the overwrite is refused.
- Key setup, deleting a host and unmounting require explicit confirmation.
- Mount points cannot be filesystem roots, the user's home directory, or any of its ancestors.
- SSH and sshfs are invoked directly via `os/exec` with argv, never through a shell, preventing injection.
- Child exit codes, `Ctrl+C`, and terminal resizes are handled.
- `.gitignore` excludes private keys, certificates, `.env`, build artifacts, and local caches by default to reduce accidental commits.

> Note: `.gitignore` only reduces the chance of accidental commits; it does not replace a pre-commit check. Before publishing, run `git status` and confirm there is no sensitive information.

## Architecture

```text
cmd/betterSSH/
  main.go              Entry point and command dispatch
  cli.go               CLI subcommands
internal/config        Block parsing, effective-value resolution, non-destructive write-back, backups
internal/settings      Tool settings read/write and validation
internal/ssh           ssh/sshfs command construction, key setup and verification
internal/mount         Mount-point safety, mount state, Linux/macOS unmount
internal/tui           Bubble Tea model, forms, views, message flow
internal/version       Version injection
```

External commands use interfaces such as `mount.Runner`. Key setup tests use isolated temporary directories.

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
- Public-key authentication, repeated installation and failure handling, IPv6, `TERM` injection, and `ssh -G` validation.
- extra-options parsing, validation, preserving write-back, the TUI editor, and CLI `--option`.
- settings defaults, persistence, `TERM` validation/fallback, mount-point computation.
- mount table parsing, safety checks, Linux unmount fallback.
- TUI list filtering, delete confirmation, edit-overwrite confirmation, key setup, search, and post-SSH keep/unmount branches.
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
- sshfs mounting depends on the remote SFTP subsystem and permissions; a successful mount of `/` does not mean everything is readable. If permissions are insufficient, use `~` or set a directory via `remote_paths`.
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
