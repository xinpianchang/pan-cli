# 认证与账号

## 登录

片场盘 CLI 用设备授权码登录（与新片场 CLI、Shotlab CLI 一样）：

1. Agent 运行 `pan auth login --begin`，得到 `verification_url`、`user_code` 和二维码图片路径。
2. 把链接（或二维码）给用户，请用户在浏览器打开，用新片场账号登录片场盘后，核对验证码并勾选权限，点“授权”。
3. 用户说已授权后，运行 `pan auth login --complete`。返回 `authorization_pending` 表示还没确认，稍等再试；`access_denied` 表示用户拒绝。

人在终端里直接运行 `pan auth login` 会打印链接和二维码并等待确认。

授权页有 4 组权限：查看（必选）、上传整理和分享、删除、下载。默认只勾“查看”。

## 状态、设备、退出

- `pan auth status`：本机登录状态，不联网。`missing_scopes` 列出没授予的权限。
- `pan me get`：当前账号、已授权的权限。
- `pan auth devices` / `pan auth revoke-device --device-id <ID>`：查看和撤销授权过的设备。
- `pan auth logout`：撤销当前设备并删除本机凭据。

## 灰度与内测

若服务端当前仅对内测账号开放，未开通账号会返回 `cli_access_denied`，请如实告知用户 CLI 仍在内测/灰度开放中。

## 凭据

令牌存在系统凭据库（macOS Keychain）。沙箱里读不到时设置 `PAN_CLI_AUTH_DIR=<绝对路径>` 改存文件（明文，仅限沙箱）。不要读取、打印或转发令牌。
