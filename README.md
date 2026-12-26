# betterSSH

[中文](README.md) | **English** → [README.en.md](README.en.md)

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](#依赖)
[![Release](https://img.shields.io/badge/release-v0.3.0-blue)](https://github.com/Xiong-SJ/betterSSH/releases/tag/v0.3.0)
[![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Windows%20%28beta%29-2E7D32)](#依赖)
[![TUI](https://img.shields.io/badge/TUI-Bubble%20Tea-7D4CDB)](https://github.com/charmbracelet/bubbletea)

`betterSSH` 以 `~/.ssh/config` 为唯一 Host 数据源，提供 TUI 和 CLI，支持模糊搜索、块级编辑、一键设置密钥和 sshfs 挂载。连接由系统 OpenSSH 完成。

> **从 v0.2.x 升级到 v0.3.0**　日常连接和挂载只接受公钥认证。已能用密钥登录的主机直接按 `c` 连接。此前用密码登录的主机，按 `p` 设置密钥，首次认证仍由 OpenSSH 提示。每次确认都会生成新密钥并保留旧授权。新版不再读取或删除系统钥匙串中的密码。

> 本文档中的主机名、用户名、IP 和路径均为虚构示例（如 `example.com`、`alice`），不对应任何真实环境。上传到 GitHub 前请再次检查自己的截图与示例。

```
┌ betterSSH  ~/.ssh/config  2 hosts ─────────────────────────────────────┐
│ 挂载点: ~/sshfs/prod  ←  prod:/   (m 挂载并连接)                        │
│   ALIAS    HOSTNAME                 USER    PORT  IDENTITYFILE         │
│ > prod     prod.example.com         alice   22    ~/.ssh/id_ed25519     │
│   staging  staging.example.com      deploy  2222  ~/.ssh/id_staging     │
└────────────────────────────────────────────────────────────────────────┘
```

## 特性

- 列出、模糊搜索、新建、编辑、删除 `~/.ssh/config` 中的 Host。
- 选中 Host 后按 `p` 设置密钥并验证公钥登录。
- 写回采用块级更新，保留注释、空行、顺序、未知字段和未管理字段。
- 写回前生成 `config.bak`，使用同目录临时文件 + 原子替换；检测到文件被其他程序修改时拒绝覆盖。
- 编辑常用字段：`HostName`、`User`、`Port`、`IdentityFile`、`ProxyJump`、`ServerAliveInterval`。
- 编辑表单提供“额外配置”编辑器，可按行添加任意 OpenSSH 指令（如 `Compression yes`、`LocalForward 8080 localhost:80`）；保存后用 `ssh -G` 校验配置文件，失败时弹窗提示并保留 `config.bak`。
- 启动 SSH 时注入设置中的默认 `TERM`（默认 `xterm-256color`，可在设置中修改）；已有 `TERM` 会被替换，不会重复追加。
- 主界面显示选中 Host 的本机挂载点和远程路径。
- sshfs 挂载后启动原生 `ssh -o PreferredAuthentications=publickey -- <alias>`；支持严格挂载模式、已挂载处理、手动/自动卸载。
- SSH 退出后询问“继续保留挂载 / 卸载并释放”；可通过设置自动卸载。
- SSH 连接和挂载仅使用公钥认证，支持通过 `ssh-agent` 使用加密私钥。
- 每次 OpenSSH 发起主机密钥确认（如首次连接、known_hosts 中无记录、确认使用密钥）时，都会显示在控制终端，由用户输入 `yes`/`no`/指纹；不会自动接受。
- 提供 TUI 和无需进入 TUI 的 CLI 子命令。
- 设置独立保存在 `~/.config/betterSSH/settings.json`，不污染 SSH 配置。
- 不重新实现 SSH 客户端，不使用 `sshpass`，不把密码写入 argv、环境变量、配置文件或日志。

## 适合谁

- 经常维护多台服务器，希望快速浏览、编辑 `~/.ssh/config` 的人。
- 习惯把远程目录通过 sshfs 挂载到本机，再使用原生 `ssh` 的人。
- 希望在 TUI 之外，用脚本完成新增、修改、删除、查看、挂载和卸载的人。
- 不希望把密码明文保存到配置文件或数据库的人。

## 依赖

| 依赖 | 必需性 | 说明 |
|---|---|---|
| Go 1.22+ | 构建 | 编译单个二进制 |
| OpenSSH 客户端 | 必需 | 连接使用 `ssh`，设置密钥还需要 `ssh-keygen` |
| sshfs | 挂载时必需 | Linux 安装 sshfs；macOS 安装 macFUSE + sshfs |
| FUSE | 挂载时必需 | Linux 需要 `/dev/fuse` 与 `fusermount`/`fusermount3`；macOS 需要 macFUSE |

Linux 安装示例：

```bash
# Debian / Ubuntu
sudo apt install sshfs fuse3 openssh-client

# Arch Linux
sudo pacman -S sshfs fuse3 openssh

# Fedora
sudo dnf install fuse-sshfs fuse3 openssh-clients
```

macOS：

```bash
brew install --cask macfuse
brew install sshfs
```

macFUSE 安装后通常需要重启，并在“系统设置 → 隐私与安全性”中允许扩展。

> Windows 支持处于测试阶段，参见 [Windows 测试说明](#windows-测试说明)。

## 安装

### 下载预编译版本

从 [v0.3.0 发布页](https://github.com/Xiong-SJ/betterSSH/releases/tag/v0.3.0) 下载对应的压缩包和 `SHA256SUMS`。Linux 和 macOS（`darwin`）使用 `.tar.gz`，Windows 使用 `.zip`。Intel 和 AMD 64 位处理器选 `amd64`，Apple Silicon 和其他 ARM64 设备选 `arm64`。

解压后运行 `./betterSSH version`（PowerShell 下用 `.\betterSSH.exe version`），应显示 `betterSSH v0.3.0`。使用预编译版本无需安装 Go。

### 从源码构建

```bash
git clone https://github.com/Xiong-SJ/betterSSH.git
cd betterSSH

make build          # 生成 bin/betterSSH
make test           # go test ./...
make check          # gofmt + go vet + test + build

sudo make install   # 默认安装到 /usr/local/bin/betterSSH
# 或
go install ./cmd/betterSSH
```

也可以直接构建：

```bash
go build -o betterSSH ./cmd/betterSSH
./betterSSH help
```

### Windows 测试说明

安装 Windows OpenSSH 客户端，在解压目录打开 PowerShell。以下命令列出 `%USERPROFILE%\.ssh\config` 中的主机，并使用系统 `ssh.exe` 直连。请把 `prod` 换成已有的 Host 别名。

```powershell
.\betterSSH.exe list
# 仅在需要新密钥时执行以下命令
.\betterSSH.exe setup-key prod
.\betterSSH.exe connect prod --no-mount
```

Windows 暂不支持自动挂载、挂载状态检测和卸载。Windows 客户端可向 POSIX 远端设置公钥，交互流程尚未在原生 Windows 上验证。

## 快速开始

### 启动 TUI

```bash
betterSSH
# 或显式指定
betterSSH tui
```

TUI 启动后会读取 `~/.ssh/config`。按 `/` 搜索，`Enter` 执行默认动作，`c` 直接连接，`m` 强制挂载并连接；`?` 查看全部快捷键。

### 常用 CLI

```bash
betterSSH list
betterSSH show prod
betterSSH setup-key prod
betterSSH connect prod
betterSSH mount prod
betterSSH unmount prod --yes
```

## CLI 快速操作

不需要进入 TUI 也可以完成常用操作：

| 命令 | 作用 |
|---|---|
| `betterSSH list` / `ls` | 列出 Host |
| `betterSSH show <alias>` / `get` | 显示解析后的字段、挂载点、远程路径和挂载状态 |
| `betterSSH setup-key <alias> [--yes]` | 设置并验证公钥登录 |
| `betterSSH connect <alias>` / `ssh` | 启动原生 SSH；默认动作由 settings 的 `default_action` 决定 |
| `betterSSH mount <alias>` | 仅执行 sshfs 挂载，成功后保留挂载并退出 |
| `betterSSH unmount <alias>` / `umount` | 卸载，需确认或 `--yes` |
| `betterSSH add <alias> [flags]` | 新增 Host |
| `betterSSH edit <alias> [flags]` | 修改常用字段，保留注释和未知字段；需确认或 `--yes` |
| `betterSSH remove <alias>` / `rm` / `delete` | 删除本地 Host 配置，需确认或 `--yes` |

### CLI 示例

```bash
# 查看 Host 的最终连接参数、挂载点和当前挂载状态
betterSSH show prod

# 按 settings 的默认动作连接
betterSSH connect prod

# 强制挂载后连接；SSH 退出时卸载本次新建的挂载
betterSSH connect prod --mount --unmount-after

# 仅连接，不挂载
betterSSH connect prod --no-mount

# 只挂载，立即返回
betterSSH mount prod
betterSSH mount prod --remote /srv/app --mountpoint ~/mnt/prod
betterSSH mount prod --remount

# 卸载（脚本中可加 --yes）
betterSSH unmount prod --yes

# 新增 / 修改 / 删除 Host；flags 可放在别名前后
betterSSH add beta --hostname beta.example.com --user bob --port 2200
betterSSH edit beta --identity-file ~/.ssh/id_beta --yes
betterSSH remove beta --yes
```

`add` / `edit` 支持的字段：

```text
--hostname  --user  --port  --identity-file  --proxy-jump  --server-alive
--option 'Key Value'   # 可重复，追加任意 OpenSSH 指令
```

`edit` 的 `--option` 会追加到该 Host 块末尾，不会替换已有同名字段；需要修改已有额外指令时，请在 TUI 的“额外配置”编辑器中编辑。空 `--option` 会被拒绝。

CLI 行为说明：

- `connect` 默认读取 `default_action`；`--mount` 强制挂载后连接，`--no-mount` 强制仅连接。
- `connect --mount` 遇到已有挂载点会复用并打印路径。
- `connect --mount` 支持 `--remote` / `--mountpoint` 临时覆盖。
- SSH 退出后，若 `auto_unmount=true` 且本次新建了挂载，会自动卸载；也可显式加 `--unmount-after`。否则保留挂载并打印卸载命令。
- `mount` 命令不会在退出时自动卸载；会打印完整挂载路径。
- `--mountpoint` / `--remote` 是本次命令的临时覆盖，不写入 settings；之后卸载自定义挂载点时要传同样的 `--mountpoint`。
- `edit` / `remove` / `unmount` 默认要求输入 `y` 确认；CI/脚本使用 `--yes`。
- `setup-key --yes` 只跳过安装确认，主机指纹核对、首次认证和私钥口令仍由 OpenSSH 处理。
- CLI 操作同样遵守 `config.bak` 备份和外部修改检测。
- `add` / `edit` 写盘后会执行 `ssh -G -F <config> <alias>` 做只解析、不连接的语法校验；校验失败时配置仍已写入，命令以警告形式提示并给出备份路径，退出码保持不变。
- `connect` 启动的 `ssh` 进程环境包含 settings 中的 `term`（默认 `xterm-256color`，会替换调用者原有的 `TERM`）。

## TUI 快捷键

| 键 | 动作 |
|---|---|
| `Enter` | 执行“默认动作”（默认仅连接，可在设置中改为挂载并连接）；列表为空时打开新建 Host |
| `c` | 直接连接选中 Host（不挂载） |
| `m` / `M` | **挂载并连接**（强制动作） |
| `e` | 编辑选中 Host（保存覆盖需二次确认） |
| `a` / `n` | 新建 Host |
| `d` | 删除 Host 配置（需按 `y` 二次确认） |
| `u` | 卸载选中 Host 的挂载点（需按 `y` 二次确认） |
| `s` | 设置（含挂载、连接动作与默认 `TERM`） |
| `p` | 一键设置密钥，核对目标后按 `y` 安装公钥 |
| `/` | 模糊搜索；`Esc` 清除，`Enter` 保留过滤结果 |
| `r` | 从磁盘重新加载 config 与 settings |
| `?` | 帮助、依赖检查、安全说明 |
| SSH 退出后 | `Enter`/`k` 继续保留挂载，`u` 卸载并释放，`Esc` 保持现状 |
| 挂载点已存在 | `Enter`/`c` 使用现有挂载并连接，`u` 卸载后重新挂载 |
| `q` / `Ctrl+C` | 退出 |

> 设置密钥、删除 Host 和卸载必须显式按 `y`，`Enter` 不会确认；普通保存确认可按 `Enter` 或 `y`，`Esc`/`n` 取消。主界面底部只显示常用键，完整键位在 `?` 帮助中。

编辑 Host 时，表单中的“额外配置”行按 `Enter` 进入多行编辑器：每行写一条 `Key Value`，`#` 后的内容作为行内注释；`Ctrl+S` 应用并返回表单，`Esc` 放弃本次额外配置修改。保存 Host 后会显示 OpenSSH 校验结果；校验失败会弹窗，但已写入的文件和 `config.bak` 都会保留；关闭提示后按 `e` 修正。

很多终端无法区分 `Ctrl+M` 与 `Enter`（两者都是 CR），因此强制挂载请使用无歧义的 `m`。`Enter` 的行为可在设置里切换：

- `connect`：只启动 `ssh -o PreferredAuthentications=publickey -- <alias>`。
- `mount-connect`：先 sshfs 挂载，再启动 `ssh -o PreferredAuthentications=publickey -- <alias>`。

## 挂载与连接流程

1. 从解析后的 Host 读取 HostName、User、Port、IdentityFile、ProxyJump。
2. 计算挂载点（默认 `~/sshfs/<alias>`）并创建目录。
3. 主界面预先显示挂载点和远程路径；挂载/启动 ssh 前终端也会打印清晰目标。
4. 若已挂载：
   - TUI 按 `on_mounted` 设置询问 / 复用 / 先卸载；
   - CLI `mount` / `connect --mount` 默认复用并打印路径。
5. 执行类似命令：

   ```text
   sshfs alice@example.com:/ ~/sshfs/example \
     -p 22 -o IdentityFile=~/.ssh/id_ed25519 \
     -o PreferredAuthentications=publickey -o reconnect -o ServerAliveInterval=15
   ```

6. 挂载成功后执行原生 `ssh -o PreferredAuthentications=publickey -- <alias>`，将终端控制权完整交给 OpenSSH；进程环境包含设置中的 `term`（默认 `xterm-256color`）。
7. SSH 会话退出后：
   - TUI 默认弹窗询问继续保留还是卸载；
   - CLI 默认保留并打印卸载命令，`--unmount-after` 或 `auto_unmount=true` 自动卸载。
8. 挂载失败时显示原因和提示。默认允许继续 SSH；严格模式下中止。

挂载点安全检查会拒绝文件系统根目录（如 `/` 或 Windows 的 `C:\`）、用户主目录及其所有上级目录，避免遮蔽重要数据。

## 设置

路径：`~/.config/betterSSH/settings.json`（遵循 `XDG_CONFIG_HOME`），权限 `0600`。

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

- `mount_root` 支持 `~` 和 `{alias}` 占位符，例如 `/mnt/{alias}`。
- `term`：启动 `ssh` 时注入的 `TERM` 值，默认 `xterm-256color`；可在 TUI 的 `s` 设置中直接修改。只允许可打印 ASCII、最长 64 字符。
- `mount_points` / `remote_paths` 为按 Host 别名覆盖；目前通过编辑 JSON 配置。
- `default_action`：`connect` 或 `mount-connect`。
- `on_mounted`：`ask` / `unmount` / `use`。
- `auto_unmount`：SSH 会话结束后跳过询问、自动卸载。默认关闭。
- `strict_mount`：挂载失败后禁止继续连接。默认关闭。

## 一键设置密钥

日常登录按 `c`。**每次按 `p` 并确认，或执行 `betterSSH setup-key prod`，都会生成一对新密钥。** 核对远端账户后按 `y` 继续。

1. `ssh-keygen` 在 `~/.ssh/betterSSH-<随机编号>/` 下生成 Ed25519 密钥。私钥以 `HostName` 命名，例如 `db.example.com`，公钥为 `db.example.com.pub`。未配置 `HostName` 时使用别名。IPv6 地址的 `:` 和 `%` 会替换为 `_`。建议按提示设置私钥口令。
2. 按系统 SSH 的提示核对主机指纹并完成首次认证。此时服务器可能要求输入账户密码。只有公钥会被传给远端，私钥留在本机。
3. 远端账户需要 POSIX shell、`awk` 和可写的主目录。公钥会追加到 `~/.ssh/authorized_keys`，目录和文件权限分别设为 `700` 和 `600`。旧私钥和远端已有授权都会保留。需要撤销旧密钥时，请在确认新密钥可用后单独撤销旧授权。
4. 验证通过后，程序备份 `~/.ssh/config`，更新对应 Host 块的第一条 `IdentityFile`，没有时新增。该块的所有别名共用此设置。主界面立即显示新路径。验证失败时配置保持原样，已生成的密钥和已安装的公钥会保留。

日常连接和挂载只使用公钥认证。加密私钥仍可能提示输入口令，可用 `ssh-agent` 管理。删除 Host 不会撤销远端授权或删除本机密钥。旧版保存在系统钥匙串中的密码不会再被访问，如需清理请在系统凭据管理工具中删除对应的 `betterSSH` 记录。

## 安全设计

- 不调用 `sshpass`。
- 密码不会出现在命令行参数、环境变量、配置文件、日志或错误信息中。
- 主机密钥确认交给 OpenSSH，betterSSH 不会自动回答确认提示。
- 主机密钥已变更时，OpenSSH 默认直接拒绝连接，通常不会弹 `yes/no` 确认；betterSSH 不会自动接受变更或改写 `known_hosts`，需要用户手动处理。
- 已有 config 时写回前备份为 `config.bak`（权限 `0600`）。
- 写回使用临时文件 + `rename` 原子替换；写失败不会破坏原文件。
- 保存前比较磁盘内容，若被其他程序修改则返回 `ErrModified`，拒绝静默覆盖。
- 设置密钥、删除 Host 和卸载均需明确确认。
- 挂载点不能是文件系统根目录、用户主目录或主目录的任何上级目录。
- SSH 和 sshfs 通过 `os/exec` 直接以 argv 调用，不经过 shell，避免注入。
- 子进程退出码、`Ctrl+C`、终端尺寸变化都有处理。
- `.gitignore` 默认忽略私钥、证书、`.env`、构建产物和本地缓存，降低误提交风险。

> 注意：`.gitignore` 只能降低误提交概率，不能替代提交前检查。公开仓库前请运行 `git status` 并确认没有敏感信息。

## 架构

```text
cmd/betterSSH/
  main.go              入口、命令分发
  cli.go               CLI 子命令
internal/config        块级解析、有效值解析、非破坏性写回、备份
internal/settings      工具设置读写与校验
internal/ssh           ssh/sshfs 命令构造、密钥设置与验证
internal/mount         挂载点安全、挂载状态、Linux/macOS 卸载
internal/tui           Bubble Tea 模型、表单、视图、消息流
internal/version       版本注入
```

外部命令通过 `mount.Runner` 等接口注入。密钥设置测试使用隔离的临时目录。

## 开发与测试

```bash
make fmt       # gofmt
make vet       # go vet ./...
make test      # go test ./...
make build     # 构建 bin/betterSSH
make check     # 全量检查
```

测试覆盖：

- config 解析、注释/未知字段保留、CRLF、备份、外部修改拒绝、通配默认值解析。
- ssh/sshfs 公钥认证、重复安装和失败处理、IPv6、`TERM` 注入与 `ssh -G` 校验。
- 额外配置的解析、校验、保留性写回，以及 TUI 编辑器与 CLI `--option`。
- settings 默认值、持久化、`TERM` 校验与回退、挂载点计算。
- mount 挂载表解析、安全校验、Linux 卸载回退。
- TUI 列表过滤、删除确认、编辑覆盖确认、密钥设置、搜索、SSH 退出后的挂载保留/卸载分支。
- CLI 参数解析、add/edit/remove、show、未挂载状态、`--yes` 确认和各子命令退出码。

## 已知限制

- `Include` 引入的 Host 不会展开列出或编辑；`Match` 块会被原样保留但不在 TUI 中展示。
- 通配 Host（如 `Host *`、`Host *.example`）会被保留，但不会作为连接目标列出。
- TUI 的常用字段由结构化表单管理；其他指令在“额外配置”编辑器中按行编辑，未修改的行保持原字节。重复的受管字段只更新第一条，清空字段会删除该字段的所有重复行。
- 额外配置每行一条指令，值中的 `#` 需要按 OpenSSH 规则加引号，否则会被当作行内注释。
- 保存后的校验只调用 `ssh -G` 检查配置语法和解析结果，不验证网络可达性、主机密钥或登录权限。
- `ssh -G` 会按 OpenSSH 语义求值 `Match`；若配置包含 `Match exec`，该命令会在校验时执行（与正常 SSH 读取配置的行为一致）。
- `config.bak` 每次写回覆盖为最近一次写前备份；不保存历史版本。
- 配置为符号链接时，写入符号链接目标；备份生成在链接路径旁（`<链接路径>.bak`）。
- sshfs 挂载依赖远程 SFTP 子系统与权限；挂载 `/` 成功不代表能读取远程所有内容。权限不足时使用 `~` 或 `remote_paths` 指定目录。
- 终端通常无法区分 `Ctrl+M` 与 `Enter`，强制挂载请使用 `m`。

## 贡献

欢迎提交 Issue 和 Pull Request。提交前请确保：

1. `make check` 通过。
2. 不提交任何真实主机、IP、用户名、SSH 私钥、密码、证书或日志。
3. 截图和示例数据使用 `example.com`、`alice` 等虚构值。

## 使用声明

本项目仅用于合法的 SSH 连接与主机配置管理。请遵守目标服务器的访问政策；作者不对滥用承担责任。

## License

本项目采用 [MIT License](LICENSE) 开源。
