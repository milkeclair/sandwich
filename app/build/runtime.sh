#!/usr/bin/env bash
set -euo pipefail
dest=${1:?起動部の保存先が必要です}
mkdir -p "$dest"
cd "$dest"
download() {
    curl -fsSL "$1" -o "$2"
    echo "$3  $2" | sha256sum -c -
}

# continuous の更新で、起動部と同梱ソースの版がずれたら配布を止める。
download https://github.com/AppImage/type2-runtime/releases/download/continuous/runtime-x86_64 \
    runtime 617aa77314d57c8b8e4fae9c3f0b35af7b30d5529cb69e98f64f92510ed98a46
mkdir sources
cd sources
download https://github.com/AppImage/type2-runtime/archive/fedfad51acc2860b2916a1eef32ba4a500ff31ef.tar.gz \
    type2-runtime.tar.gz e27ea3c837e9c660e1a9a2993b673ae93bbb53077330efba8654031e302d4e8e
download https://github.com/libfuse/libfuse/releases/download/fuse-3.15.0/fuse-3.15.0.tar.xz \
    fuse-3.15.0.tar.xz 70589cfd5e1cff7ccd6ac91c86c01be340b227285c5e200baa284e401eea2ca0
download https://github.com/vasi/squashfuse/archive/0.5.2.tar.gz \
    0.5.2.tar.gz db0238c5981dabbd80ee09ae15387f390091668ca060a7bc38047912491443d3
