#!/usr/bin/env bash
set -euo pipefail

[[ $# == 0 || $# == 2 ]]
[[ $(go env GOOS) == linux && $(go env CGO_ENABLED) == 1 ]]
case "$(go env GOARCH):$(uname -m)" in
    amd64:x86_64) ssl_target=linux-x86_64; loader=ld-linux-x86-64.so.2 ;;
    arm64:aarch64) ssl_target=linux-aarch64; loader=ld-linux-aarch64.so.1 ;;
    *) exit 1 ;;
esac
# 画面・音声・入力はSandwichが扱う。開発機のICUや音声ドライバーに依存させない。
platform=(-DWITH_TIMEZONE_ICU=OFF -DWITH_UNICODE_BUILTIN=ON -DWITH_PULSE=OFF
    -DWITH_ALSA=OFF -DWITH_SYSTEMD=OFF -DWITH_FUSE=OFF -DWITH_URBDRC=OFF)
libs="-ldl -lpthread -lm"
source build/rdp-libs.sh

if [[ $# == 0 || ${CHECK_RDP:-0} == 1 ]]; then
    go test -count=1 -tags integration,freerdp,freerdp_static \
        . ./internal/transport/rdp ./internal/transport/peer ./internal/application/role/viewer
fi
binary="${1:-$root/sandwich}"
check_go
go build -p 1 -trimpath -tags production,freerdp -ldflags "${2:--s -w}" -o "$binary" .

export LC_ALL=C
readelf -d "$binary" | sed -n 's/.*Shared library: \[\(.*\)\]/\1/p' | sort > "$root/needed"
{
    if grep -Fxq "$loader" "$root/needed"; then echo "$loader"; fi
    if grep -Fxq libgcc_s.so.1 "$root/needed"; then echo libgcc_s.so.1; fi
    grep '^lib.*\.so\.' build/licenses/linux.txt
} | sort | diff -u - "$root/needed"
