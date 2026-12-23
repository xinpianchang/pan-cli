#!/bin/sh
# 片场盘 CLI（pan）安装：macOS / Linux。在解压后的目录里运行  sh install.sh
# 安装 pan 到 ~/.local/bin，并把 Skill 装到 Claude Code 与 Codex 的 Skill 目录。不需要 sudo，不会登录。
set -eu
cd "$(dirname "$0")"

os=$(uname -s | tr 'A-Z' 'a-z')
arch=$(uname -m)
case "$arch" in
  arm64|aarch64) arch=arm64 ;;
  x86_64|amd64) arch=amd64 ;;
  *) echo "不支持的 CPU：$arch" >&2; exit 1 ;;
esac
src="bin/pan-$os-$arch"
[ -f "$src" ] || { echo "没有适合 $os/$arch 的安装文件" >&2; exit 1; }

dest="$HOME/.local/bin"
mkdir -p "$dest"
cp "$src" "$dest/pan.tmp"
chmod 0755 "$dest/pan.tmp"
mv -f "$dest/pan.tmp" "$dest/pan"
# macOS：去掉下载带来的隔离标记，否则第一次运行会被系统拦截
[ "$os" = darwin ] && xattr -d com.apple.quarantine "$dest/pan" 2>/dev/null || true

claude_dir="${CLAUDE_CONFIG_DIR:-$HOME/.claude}/skills"
for d in "$claude_dir" "$HOME/.agents/skills"; do
  mkdir -p "$d"
  rm -rf "$d/pan.tmp"
  cp -R skills/pan "$d/pan.tmp"
  rm -rf "$d/pan"
  mv "$d/pan.tmp" "$d/pan"
done

echo "已安装：$("$dest/pan" --version)"
echo "Skill：$claude_dir/pan（Claude Code）、$HOME/.agents/skills/pan（Codex）"
case ":$PATH:" in
  *":$dest:"*) ;;
  *) echo "提示：$dest 不在 PATH 里，请在 ~/.zshrc 或 ~/.bashrc 加一行  export PATH=\"\$HOME/.local/bin:\$PATH\"，或直接用完整路径 $dest/pan" ;;
esac
echo "下一步：运行  pan auth login --begin  ，按提示在浏览器里授权。"
