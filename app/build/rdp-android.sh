#!/usr/bin/env bash
set -euo pipefail

[[ $# == 0 || $# == 2 ]]
export ANDROID_NDK_ROOT="${ANDROID_NDK_HOME:?}"
export PATH="${ANDROID_BIN:?}:$PATH"
export GOOS=android GOARCH=arm64 CGO_ENABLED=1
export CC="$ANDROID_BIN/aarch64-linux-android29-clang"
export CXX="$ANDROID_BIN/aarch64-linux-android29-clang++"
ssl_target=android-arm64
platform=("-DCMAKE_TOOLCHAIN_FILE=$ANDROID_NDK_ROOT/build/cmake/android.toolchain.cmake"
    -DANDROID_ABI=arm64-v8a -DANDROID_PLATFORM=android-29
    -DWITH_TIMEZONE_ICU=OFF -DWITH_UNICODE_BUILTIN=ON -DWITH_PULSE=OFF
    -DWITH_ALSA=OFF -DWITH_SYSTEMD=OFF -DWITH_FUSE=OFF -DWITH_URBDRC=OFF)
libs="-ldl -llog -landroid -lm"
source build/rdp-libs.sh

check_go
binary="${1:-$root/libwails.so}"
# Pion が Android のインターフェース列挙に使う anet v0.0.5 は net.zoneCache を参照する。
go build -p 1 -trimpath -tags production,freerdp -buildmode=c-shared \
    -ldflags="-checklinkname=0 -extldflags=-Wl,--no-undefined ${2:-}" -o "$binary" .

"$ANDROID_BIN/llvm-readelf" -dW -lW "$binary" > "$root/elf"
awk '
    $1 == "LOAD" { loads++; if ($NF !~ /^0x[48]000$|^0x[1248]0000+$/) bad=1 }
    $2 == "(NEEDED)" { deps++; if ($NF !~ /^\[lib(android|c|dl|log|m|z)\.so\]$/) bad=1 }
    END { if (!loads || !deps || bad) exit 1 }
' "$root/elf" || { echo "Android 16 KBページ境界または共有ライブラリの依存を確認してください" >&2; exit 1; }
