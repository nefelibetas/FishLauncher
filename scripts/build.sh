#!/usr/bin/env bash
# 构建发布产物。MyGo 的 Windows 安装包固定使用小写 slug 前缀
# （fishlauncher-setup-*.exe），构建后统一改名为项目名 FishLauncher 前缀。
set -euo pipefail

cd "$(dirname "$0")/.."

go tool mygo build "$@"

shopt -s nullglob
for old in build/*/fishlauncher-setup-*.exe; do
	dir="$(dirname "$old")"
	name="$(basename "$old")"
	new="$dir/FishLauncher-${name#fishlauncher-}"
	# Windows 文件系统不区分大小写，直接改名会被当成同一文件，先改成临时名。
	tmp="$dir/.$name.rename"
	mv -f "$old" "$tmp"
	mv -f "$tmp" "$new"
	echo "Renamed $old -> $new"
done
