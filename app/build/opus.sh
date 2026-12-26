#!/usr/bin/env bash
set -euo pipefail
source build/serial.sh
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
source build/native-cache.sh
required=(lib/libopus.a include/opus/opus.h)
if [[ -n ${SANDWICH_NATIVE_CACHE:-} ]]; then
    cache=$(native_cache_dir opus "$target")
fi
if [[ -n ${SANDWICH_NATIVE_CACHE:-} ]] && native_cache_hit "$cache" "${required[@]}"; then
    :
elif [[ -n ${SANDWICH_NATIVE_CACHE:-} || ! -f "$cache/lib/libopus.a" ]]; then
    tmp=$(mktemp -d)
    trap 'rm -rf -- "$tmp"' EXIT
    (
        cd "$tmp"
        curl --proto '=https' -fsSL --retry 2 "https://downloads.xiph.org/releases/opus/opus-$version.tar.gz" -o opus.tar.gz
        node -e 'const hash = require("node:crypto").createHash("sha256").update(require("node:fs").readFileSync("opus.tar.gz")); if(hash.digest("hex") !== process.argv[1]) process.exit(1)' "$sha"
        tar xzf opus.tar.gz
        cd "opus-$version"
        ./configure --prefix="$tmp/out" --disable-shared --enable-static --with-pic --disable-doc --disable-extra-programs "$@"
        make -j"$build_jobs" install
        if [[ -n ${SANDWICH_NATIVE_CACHE:-} ]]; then
            stage=$(mktemp -d "$(dirname "$cache")/.build.XXXXXXXX")
            trap 'rm -rf -- "$stage"' EXIT
            mkdir -p "$stage/include" "$stage/lib"
            cp -RL "$tmp/out/include/." "$stage/include/"
            cp "$tmp/out"/lib/*.a "$stage/lib/"
            native_cache_publish "$stage" "$cache" "${required[@]}"
            rm -rf -- "$stage"
        else
            mkdir -p "$(dirname "$cache")"
            mv "$tmp/out" "$cache"
        fi
    )
fi
if [[ -n ${SANDWICH_NATIVE_CACHE:-} ]]; then
    node build/native-cache.mjs verify "$cache"
    for required_file in "${required[@]}"; do [[ -s "$cache/$required_file" ]]; done
fi
mkdir -p "$dest"
cp -R "$cache/include" "$cache/lib" "$dest/"
