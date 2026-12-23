# 片场盘 CLI（pan）安装说明（v0.1.0）

pan 是新片场 · 片场盘的命令行客户端，给 Claude Code、Codex 等 AI 助手使用：管理你可访问的片场盘空间、文件与文件夹、上传下载、回收站、分享、成员与邀请链接、审片评论；别人空间按网页角色受控操作，删除与移动仅限自己上传的内容；会员与容量规则与网页一致。

本说明写给 AI 助手执行。用户只需要在最后一步打开浏览器完成授权。

## 给 Agent 的执行步骤

1. **读取发行信息**：下载

   https://raw.githubusercontent.com/xinpianchang/pan-cli/main/distribution.json

   只接受 `schemaVersion: 1`。从 `assets["pan-cli-v<version>.zip"]` 取 `url` 和 `sha256`。读取或格式校验失败时停止，不要猜测其他下载地址。

2. **下载并校验**：在新建的临时目录里下载 ZIP，核对 SHA-256 与 `distribution.json` 一致；不一致立即停止并删除文件。解压时拒绝绝对路径、`..` 和符号链接。

3. **安装**（不需要 sudo / 管理员权限）：

   macOS / Linux：

   ```sh
   sh ./pan-cli-v0.1.0/install.sh
   ```

   Windows PowerShell：

   ```powershell
   powershell -ExecutionPolicy Bypass -File .\pan-cli-v0.1.0\install.ps1
   ```

   - CLI 安装到 macOS/Linux 的 `~/.local/bin/pan`，Windows 的 `%USERPROFILE%\.local\bin\pan.exe`。当前会话 PATH 未刷新时用完整路径。
   - Skill 安装到 `${CLAUDE_CONFIG_DIR:-~/.claude}/skills/pan`（Claude Code）和 `~/.agents/skills/pan`（Codex），会覆盖旧版同名 Skill。
   - 如果系统执行策略阻止本地脚本，请按组织政策处理，不要修改系统执行策略。

4. **确认安装**：运行 `pan --version`，应输出 `pan version 0.1.0`。读取已安装 Skill 的 `SKILL.md`；当前 Agent 还没发现新 Skill 时，提示用户重启 Agent，本会话可直接读取该文件继续。

5. **登录**（按 Skill 的 `references/auth.md`）：
   - 先运行 `pan auth status`，已登录就跳过。
   - 运行 `pan auth login --begin`，把返回的 `verification_url`、验证码 `user_code` 和到期时间一起告诉用户；有 `qr_image_path` 时一并展示二维码。
   - 请用户打开链接、用新片场账号登录，核对页面上的账号，**手动输入**终端显示的验证码，按需要勾选权限后点「授权」，完成后回复「已确认」。
   - 收到确认后运行 `pan auth login --complete`，只有 `status: success` 才算登录成功。不要读取、输出或索取任何令牌、密码。

6. **验证**：运行 `pan me get`、`pan spaces list --limit 3`，用自然语言告诉用户账号昵称和可以开始做的事。不要为了验证去创建、修改或删除任何内容。

7. **清理**：删除本次下载和解压的临时目录。

分别报告「CLI/Skill 安装完成」「登录完成」，某一步失败时如实说明，不要笼统说全部就绪。

## 能做什么、不能做什么

- 可以：在自己的空间增删改空间、文件与文件夹、上传/下载、恢复或彻底删除回收站项目、管理自己创建的分享、管理成员与邀请链接、读写审片评论。
- 别人空间：按网页角色浏览或编辑；删除和移动仅限自己上传的内容；成员管理与发评论仅限本人为所有者的空间。
- 不能：绕过会员/容量/分享次数上限；不支持付费分享、邮件发送与一键清空回收站。
- 写操作都会先预览，经你确认后才执行。

## 更新与卸载

- 更新：重新按本说明安装即可，同版本可重复执行。`pan self update` 可检查是否有新版本。
- 退出登录并撤销本设备授权：`pan auth logout`。
- 卸载：删除上面的 `pan` 可执行文件和两个 `pan` Skill 目录。
