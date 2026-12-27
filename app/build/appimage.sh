#!/usr/bin/env bash
set -euo pipefail
dest=$1
root=$2
chmod 0755 "$root"
cp "$dest/THIRD_PARTY_NOTICES.txt" build/sandwich.{desktop,png} "$root/"
tool=$(mktemp)
curl -fsSL https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage -o "$tool"
echo "e8c1169c4af66c3184d7ee110713d4be04befe671fa358e2c1591ee840553b03  $tool" | sha256sum -c -
chmod +x "$tool"
work=$(mktemp -d)
trap 'rm -rf -- "$work" "$tool"' EXIT
bash build/runtime.sh "$work"
cp -R "$work/sources" "$root/"
ARCH=x86_64 "$tool" --appimage-extract-and-run --runtime-file "$work/runtime" "$root" "$dest/sandwich.AppImage"
cd "$work"
"$dest/sandwich.AppImage" --appimage-extract
diff -r sources squashfs-root/sources
cmp "$root/sandwich.png" squashfs-root/.DirIcon
cmp squashfs-root/THIRD_PARTY_NOTICES.txt "$dest/THIRD_PARTY_NOTICES.txt"
