# Pan CLI (`pan`)

[简体中文](README.md) | English

Official command-line client for [Xinpianchang Pan](https://pan.xinpianchang.com), built for both terminal users and AI coding assistants (Claude Code, Codex, etc.), bundled with an Agent Skill (`skills/pan`).

## Capabilities & Permission Boundaries

1. **Full management of your own spaces**: spaces, files and folders, uploads/downloads, recycle bin, shares, members and invite links, and review comments.
2. **Role-based access in shared spaces**: actions allowed by your web role (e.g., editors can upload, rename, and copy) are supported in the CLI; **delete and move are restricted to files you uploaded yourself**; member management and posting comments are limited to spaces you own.
3. **Manage only shares you created**: create, update, toggle, delete, and view visitors; paid shares and email delivery are not supported.
4. **Server-enforced membership & quota rules**: space count, storage quota, share limits, member limits, and playback quality entitlements are enforced on the server and cannot be bypassed by the CLI.
5. **Security guardrails**: web-based device code login with granular scopes; credentials stored in the OS keyring by default (macOS Keychain / Windows Credential Manager / Linux Secret Service); all write operations support `--dry-run` preview and require explicit `--yes` confirmation with idempotency protection.

## Installation

### Option 1: Let your AI assistant install it (Recommended)

Send the following prompt to Claude Code, Codex, or another AI assistant to handle installation, Skill setup, and authorization:

```text
Please set up the official Pan CLI (pan) on this machine so you can help manage my Xinpianchang Pan spaces, files, shares, and review comments.

1. Read the canonical installation guide (in Chinese):
   https://raw.githubusercontent.com/xinpianchang/pan-cli/main/INSTALL.md
2. Follow the guide to read the public distribution.json, download and verify the SHA-256 checksum of the latest release archive, and install both the pan CLI and its bundled Skill to the appropriate agent skills directory. Do not pin a version unless I explicitly ask for one.
3. Run `pan auth login --begin`, show me the authorization URL and user code, wait for me to verify the account and manually enter the code in my browser, then run `pan auth login --complete`.
4. Verify the installation and login state (`pan --version` / `pan auth status`), then let me know what we can do next.
```

### Option 2: Download prebuilt release binaries

Download `pan-cli-v<version>.zip` from [GitHub Releases](https://github.com/xinpianchang/pan-cli/releases), extract it, and run the installer (no `sudo` required; installs both `pan` and the Claude Code / Codex Skill):

- **macOS / Linux**:
  ```sh
  sh ./pan-cli-v<version>/install.sh
  ```
- **Windows (PowerShell)**:
  ```powershell
  powershell -ExecutionPolicy Bypass -File .\pan-cli-v<version>\install.ps1
  ```

### Option 3: Install via `go install`

Requires Go 1.25+:

```sh
go install github.com/xinpianchang/pan-cli/cmd/pan@latest
```

## Quick Start

### 1. Sign in

```sh
# Interactive terminal login (prints URL, user code, and QR code, then waits for browser confirmation)
pan auth login

# Non-blocking two-step login (for AI Agents)
pan auth login --begin
# After opening the URL in your browser and entering the user code:
pan auth login --complete
```

Only read-only scopes are checked by default on the authorization page. Enable write, delete, or download scope groups as needed.

### 2. Common commands

Every command writes a unified JSON envelope to stdout: `{ "ok": true/false, "data": ..., "error": ..., "meta": ... }`:

```sh
pan auth status                                           # Check local login state and granted scopes
pan me usage                                              # Check storage usage, space count, and membership quotas
pan spaces list                                           # List spaces you can access
pan files list <space-id> root --type all                 # List files and folders in root
pan files download <space-id> <file-id> --out ~/Downloads # Download a file
pan self update                                           # Check for updates
pan auth logout                                           # Sign out and revoke this device
```

Write operations require explicit confirmation with `--yes` (preview first with `--dry-run`):

```sh
pan spaces create --name "Project Delivery" --dry-run
pan spaces create --name "Project Delivery" --yes

pan files upload ./final_cut.mp4 --space <space-id> --folder root --dry-run
pan files upload ./final_cut.mp4 --space <space-id> --folder root --yes
```

Inspect all command groups and flags:

```sh
pan --help
pan <group> --help
```

## Repository Layout

- `cmd/pan`: CLI entrypoint
- `internal/client`: HTTP client, OS keyring storage, and cross-process token refresh locking
- `internal/commands`: command definitions, validation, uploads/downloads, and update checks
- `skills/pan`: bundled AI Agent Skill
- `scripts/release`: multi-platform release build scripts, installers, and `INSTALL.md` template

## Local Development & Release Build

Requires Go 1.25+:

```sh
go vet ./...
go test -race ./...
go build -trimpath -o bin/pan ./cmd/pan
```

Build the multi-platform release bundle (macOS / Linux / Windows):

```sh
sh scripts/release/build.sh 0.1.0 xinpianchang/pan-cli
```

Release artifacts are written to `dist/release-v<version>/`, including `pan-cli-v<version>.zip`, `checksums.txt`, `distribution.json`, and `INSTALL.md`.

## License

Licensed under the [MIT License](LICENSE).
