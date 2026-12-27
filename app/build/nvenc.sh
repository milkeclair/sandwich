#!/usr/bin/env bash
set -euo pipefail
dir=internal/device/capture/platform/native
mkdir -p "$dir"
header="$dir/nvEncodeAPI.h"
hash=8776fddcb8febc6aec4d73989b1f21831eb30306bc583da55b4bf0c14a1dc228
if [[ ! -f $header ]]; then
    tmp=$(mktemp)
    trap 'rm -f -- "$tmp"' EXIT
    curl -fsSL https://raw.githubusercontent.com/FFmpeg/nv-codec-headers/n13.1.15.0/include/ffnvcodec/nvEncodeAPI.h -o "$tmp"
    echo "$hash  $tmp" | sha256sum -c -
    mv "$tmp" "$header"
fi
echo "$hash  $header" | sha256sum -c -
