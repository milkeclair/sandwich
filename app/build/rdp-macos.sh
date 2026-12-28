#!/usr/bin/env bash
set -euo pipefail

[[ $# == 0 || $# == 2 ]]
[[ $(go env GOOS) == darwin && $(go env CGO_ENABLED) == 1 ]]
case $(go env GOARCH) in
    arm64) arch=arm64 ;;
    amd64) arch=x86_64 ;;
    *) exit 1 ;;
esac
[[ $(uname -m) == "$arch" ]]
minimum=$(plutil -extract LSMinimumSystemVersion raw build/Info.plist)
export MACOSX_DEPLOYMENT_TARGET="$minimum"
ssl_target="darwin64-$arch-cc"
platform=("-DCMAKE_OSX_DEPLOYMENT_TARGET=$minimum")
libs="-framework VideoToolbox -framework CoreMedia -framework CoreVideo -framework CoreFoundation -framework Carbon -framework IOKit -framework Foundation -framework Security -lobjc"
source build/rdp-libs.sh

for archive in "$rdp/static/libfreerdp/libfreerdp3.a" "$rdp/static/winpr/libwinpr/libwinpr3.a" "$prefix/lib/libssl.a" "$prefix/lib/libcrypto.a"; do
    versions=$(otool -l "$archive" | awk '$1=="minos" {print $2}' | sort -u)
    echo "${archive##*/} macOS $versions"
    [[ $versions == "$minimum" ]]
done

export CGO_CFLAGS="$(go env CGO_CFLAGS) -mmacosx-version-min=$minimum"
export CGO_CXXFLAGS="$(go env CGO_CXXFLAGS) -mmacosx-version-min=$minimum"
link="-extldflags=-mmacosx-version-min=$minimum"
binary="${1:-$root/sandwich}"
if [[ $# == 0 || ${CHECK_RDP:-0} == 1 ]]; then
    go test -count=1 -tags integration,freerdp,freerdp_static -ldflags="$link" \
        . ./internal/transport/rdp ./internal/application/role/viewer 2>&1 | tee "$root/test.log"
    if grep -Fq 'built for newer' "$root/test.log"; then exit 1; fi
fi

check_go
go build -p 1 -trimpath -tags production,freerdp -ldflags="${2:--s -w} $link" \
    -o "$binary" . 2>&1 | tee "$root/link.log"
if grep -Fq 'built for newer' "$root/link.log"; then echo "最低対応OSを超える依存があります" >&2; exit 1; fi
[[ $(otool -l "$binary" | awk '$1 == "minos" {print $2}') == "$minimum" ]]
# 開発機だけにあるライブラリが必要な状態で配布しない。
otool -L "$binary" | awk 'NR > 1 && $1 !~ /^\/(usr\/lib|System\/Library)\// { print $1; failed=1 } END {exit failed}'
echo "Macの復旧クライアントを確認しました (macOS $minimum)"
