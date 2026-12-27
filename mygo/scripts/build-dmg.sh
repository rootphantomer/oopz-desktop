#!/usr/bin/env bash
# macOS 13 本地打 DMG：MyGo v1.0.0-beta.17 内置 DMG 步骤依赖
# `ditto --noclone`（macOS 14+ 才有），这里用 tar 复制避免 APFS clone，
# 再交给 hdiutil 生成 DMG。CI 的 macos-latest 可直接用 `mygo build`。
set -euo pipefail

cd "$(dirname "$0")/.."
export PATH="$HOME/.local/go/bin:$PATH"

PLATFORM="${1:-darwin/universal}"
VERSION="$(python3 -c 'import json; print(json.load(open("mygo.json"))["version"])')"
case "$PLATFORM" in
  darwin/universal) ARCH="" ;;
  darwin/*)         ARCH="-${PLATFORM#darwin/}" ;;
  *) echo "usage: $0 [darwin/universal|darwin/amd64|darwin/arm64]" >&2; exit 2 ;;
esac

go tool mygo build -platform "$PLATFORM" -skip-dmg .

APP="$(find build -maxdepth 2 -name 'Oopz MyGo.app' -type d | head -1)"
if [ -z "$APP" ]; then
  echo "built .app not found under build/" >&2
  exit 1
fi

WORK="$(mktemp -d /tmp/oopz-mygo-dmg.XXXXXX)"
trap 'rm -rf "$WORK"' EXIT
mkdir -p "$WORK/src"
# tar 按字节复制，避免 APFS clone 让 hdiutil 误算块数。
tar -cf - -C "$(dirname "$APP")" "$(basename "$APP")" | tar -xf - -C "$WORK/src"
ln -s /Applications "$WORK/src/Applications"

OUT="build/oopz-mygo-${VERSION}${ARCH}.dmg"
hdiutil create -volname "Oopz" -srcfolder "$WORK/src" -ov -format UDZO "$OUT"
echo "DMG: $OUT"
