#!/usr/bin/env bash
set -euo pipefail
target="${1:-$(go env GOOS)}"
if [[ $target == android ]]; then
    export ANDROID_NDK_HOME=$(find "$ANDROID_HOME/ndk" -mindepth 1 -maxdepth 1 -type d | sort -V | tail -1)
    export ANDROID_BIN="$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/$(go env GOHOSTOS)-x86_64/bin"
fi
source build/native-cache.sh
native_tool key "$target"
