#!/usr/bin/env bash
set -euo pipefail
target=${1:-$(go env GOOS)}
arch=$(go env GOARCH)
set --
case "$target" in
    android)
        arch=arm64
        bin=${ANDROID_BIN:?android/build.sh から実行してください}
        export CC="$bin/aarch64-linux-android29-clang" AR="$bin/llvm-ar" RANLIB="$bin/llvm-ranlib"
        set -- --host=aarch64-linux-android
        ;;
    darwin)
        MACOSX_DEPLOYMENT_TARGET=$(plutil -extract LSMinimumSystemVersion raw build/Info.plist)
        export MACOSX_DEPLOYMENT_TARGET
        ;;
    windows|linux) ;;
    *) exit 1 ;;
esac
version=1.6.1
sha=6ffcb593207be92584df15b32466ed64bbec99109f007c82205f0194572411a1
dest="$PWD/internal/media/opus/native/$target-$arch"
cache="$(go env GOCACHE)/sandwich/opus-$target-$arch-$sha${MACOSX_DEPLOYMENT_TARGET:+-$MACOSX_DEPLOYMENT_TARGET}"
if [[ ! -f "$cache/lib/libopus.a" ]]; then
    tmp=$(mktemp -d)
    trap 'rm -rf -- "$tmp"' EXIT
    (
        cd "$tmp"
        curl --proto '=https' -fsSL --retry 2 "https://downloads.xiph.org/releases/opus/opus-$version.tar.gz" -o opus.tar.gz
        node -e 'const hash = require("node:crypto").createHash("sha256").update(require("node:fs").readFileSync("opus.tar.gz")); if(hash.digest("hex") !== process.argv[1]) process.exit(1)' "$sha"
        tar xzf opus.tar.gz
        cd "opus-$version"
        ./configure --prefix="$tmp/out" --disable-shared --enable-static --with-pic --disable-doc --disable-extra-programs "$@"
        make -j4 install
        mkdir -p "$(dirname "$cache")"
        mv "$tmp/out" "$cache"
    )
fi
mkdir -p "$dest"
cp -R "$cache/include" "$cache/lib" "$dest/"
