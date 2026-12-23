# 片场盘 CLI（`pan`）

简体中文 | [English](README.en.md)

[新片场 · 片场盘](https://pan.xinpianchang.com) 官方命令行客户端，面向终端用户与 AI 助手（Claude Code、Codex 等）设计，内置配套 Agent Skill（`skills/pan`）。

## 能力与权限边界

1. **我的空间可增删改**：空间、文件与文件夹、上传/下载、回收站、分享、成员与邀请链接、审片评论。
2. **他人空间按网页角色受控操作**：网页中对应角色允许的操作（如可编辑成员上传、改名、复制）CLI 同样支持；**删除和移动仅限自己上传的内容**；成员管理与发评论仅限本人为所有者的空间。
3. **分享仅管自己创建的**：支持创建、修改、开关、删除及查看访客；不支持付费分享和邮件发送。
4. **会员与容量规则与网页一致**：空间数、存储容量、分享次数、成员上限与清晰度权益由服务端统一校验，不会被 CLI 绕过。
5. **安全护栏**：采用网页设备授权码登录与细粒度 Scope 授权；凭据默认存放在系统凭据库（macOS Keychain / Windows 凭据管理器 / Linux Secret Service）；所有写操作支持 `--dry-run` 预览，并需显式确认（`--yes`）与幂等保护。

## 安装

### 方式一：让 AI 助手自动安装（推荐）

将以下提示词直接发给 Claude Code、Codex 等 AI 助手即可完成安装、Skill 配置与授权引导：

```text
帮我在这台电脑上配置片场盘 CLI（pan）正式版，让当前 Agent 可以帮我管理片场盘空间、文件、分享和审片评论。

1. 阅读长期有效的安装说明：
   https://raw.githubusercontent.com/xinpianchang/pan-cli/main/INSTALL.md
2. 按说明读取公开的 distribution.json，下载并校验最新正式版 pan CLI 和配套 Skill，安装到当前 Agent 对应的技能目录。除非我明确指定版本，否则不要固定版本号。
3. 执行 pan auth login --begin，展示本次登录的授权链接和验证码，等待我在网页核对账号、手动输入验证码并完成授权，再执行 pan auth login --complete。
4. 验证 CLI 版本与登录状态（pan --version / pan auth status）。就绪后告诉我可以用它做哪些操作。
```

### 方式二：手动下载预编译发布包

从 [GitHub Releases](https://github.com/xinpianchang/pan-cli/releases) 下载对应版本的 `pan-cli-v<版本>.zip`，解压后运行安装脚本（无需 sudo，会同时安装 `pan` 与 Claude Code / Codex Skill）：

- **macOS / Linux**：
  ```sh
  sh ./pan-cli-v<版本>/install.sh
  ```
- **Windows (PowerShell)**：
  ```powershell
  powershell -ExecutionPolicy Bypass -File .\pan-cli-v<版本>\install.ps1
  ```

### 方式三：通过 `go install` 安装

需要 Go 1.25+：

```sh
go install github.com/xinpianchang/pan-cli/cmd/pan@latest
```

## 快速开始

### 1. 登录授权

```sh
# 终端交互式登录（会展示链接、验证码与二维码，等待浏览器确认）
pan auth login

# 非阻塞两段式登录（适用于 AI Agent）
pan auth login --begin
# 在浏览器中打开返回的链接并输入验证码确认后：
pan auth login --complete
```

授权页默认仅勾选只读权限；如需上传整理和分享、删除或下载，可在授权页按需勾选对应权限组。

### 2. 常用命令

所有命令的 stdout 均为统一 JSON 结构 `{ "ok": true/false, "data": ..., "error": ..., "meta": ... }`：

```sh
pan auth status                                           # 查看本机登录态与已授权限
pan me usage                                              # 查看存储用量、空间数与会员权益
pan spaces list                                           # 查看我能访问的空间
pan files list <空间ID> root --type all                    # 查看空间根目录文件与文件夹
pan files download <空间ID> <文件ID> --out ~/Downloads     # 下载文件到本机
pan self update                                           # 检查是否有新版本
pan auth logout                                           # 退出登录并撤销本设备授权
```

写操作默认需要先预览再加 `--yes` 执行：

```sh
pan spaces create --name 品牌片交付 --dry-run
pan spaces create --name 品牌片交付 --yes

pan files upload ./成片_v3.mp4 --space <空间ID> --folder root --dry-run
pan files upload ./成片_v3.mp4 --space <空间ID> --folder root --yes
```

> 提示：使用 `pan shares update --password` 设置访问密码时，命令行参数可能会留存在终端历史记录中，请注意及时清理或关闭对应命令的历史记录。

### 3. 命令一览

| 组 | 命令 |
| --- | --- |
| `auth` | `login`（`--begin` / `--complete`） / `status` / `devices` / `revoke-device` / `logout` |
| `me` | `get` / `usage` |
| `spaces` | `list` / `get` / `create` / `rename` / `delete` |
| `files` | `list` / `folder` / `get` / `mkdir` / `rename` / `rename-folder` / `review` / `copy` / `move` / `trash` / `trash-folder` / `trash-many` / `upload` / `download` |
| `recycle` | `list` / `restore` / `purge` |
| `shares` | `list` / `visited` / `collected` / `get` / `visitors` / `create` / `update` / `disable` / `delete` |
| `members` | `list` / `invites` / `invite` / `invite-disable` / `invite-role` / `set-role` / `remove` |
| `comments` | `list` / `points` / `add` / `review` / `delete` |
| `tasks` | `list` / `get` |
| `self` | `update` |

查看完整命令列表与参数说明：

```sh
pan --help
pan <命令组> --help
```

## 目录结构

- `cmd/pan`：CLI 入口
- `internal/client`：HTTP 协议封装、系统凭据库、并发续期锁
- `internal/commands`：命令定义、参数校验、上传/下载与版本检查
- `skills/pan`：配套 AI Agent Skill
- `scripts/release`：多平台发布构建脚本、安装脚本与 `INSTALL.md` 模板

## 本地开发与构建

需要 Go 1.25+：

```sh
go vet ./...
go test -race ./...
go build -trimpath -o bin/pan ./cmd/pan
```

构建全平台发布包（macOS / Linux / Windows）：

```sh
sh scripts/release/build.sh 0.1.0 xinpianchang/pan-cli
```

产物位于 `dist/release-v<版本>/`，包含多平台压缩包 `pan-cli-v<版本>.zip`、`checksums.txt`、`distribution.json` 与 `INSTALL.md`。

## License

本项目采用 [MIT License](LICENSE) 开源。
