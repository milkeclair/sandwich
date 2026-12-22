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
cache="${RDP_CACHE:-$(go env GOCACHE)/sandwich/rdp}"
mkdir -p "$cache"
cache=$(cd "$cache" && pwd -P)
root=$(mktemp -d)
trap 'rm -rf -- "$root"' EXIT

source_archive() {
    local url="$1" digest="$2" dest="$3"
    local file="$cache/${url##*/}"
    if [[ ! -f "$file" ]]; then
        curl --proto '=https' -fsSL --retry 2 "$url" -o "$root/archive"
        echo "$digest  $root/archive" | shasum -a 256 -c -
        mv "$root/archive" "$file"
    fi
    echo "$digest  $file" | shasum -a 256 -c -
    mkdir "$root/$dest"
    tar -xzf "$file" --strip-components=1 -C "$root/$dest"
}

source_archive https://github.com/openssl/openssl/releases/download/openssl-3.5.10/openssl-3.5.10.tar.gz \
    809c73022dfbda5dc7c6c6908cb838d59cbbace61c02f4e6b5cbf0b3c456ca03 ssl
source_archive https://github.com/FreeRDP/FreeRDP/releases/download/3.35.0/freerdp-3.35.0.tar.gz \
    573106e98d0a5cc74d7321ac0966bc0a73a5e02f2c0acca72a2de30fbe39acb8 src

prefix="$root/prefix"
(
    cd "$root/ssl"
    ./Configure "darwin64-$arch-cc" no-shared no-tests no-module no-autoload-config --prefix="$prefix" --libdir=lib
    make -j4 build_libs
    make install_dev
)

export PKG_CONFIG_PATH="$prefix/lib/pkgconfig"
cmake -S "$root/src" -B "$root/static" -DCMAKE_BUILD_TYPE=Release \
    -DCMAKE_OSX_DEPLOYMENT_TARGET="$minimum" -DCMAKE_INTERPROCEDURAL_OPTIMIZATION=OFF \
    -DOPENSSL_ROOT_DIR="$prefix" -DOPENSSL_INCLUDE_DIR="$prefix/include" \
    -DOPENSSL_SSL_LIBRARY="$prefix/lib/libssl.a" -DOPENSSL_CRYPTO_LIBRARY="$prefix/lib/libcrypto.a" \
    -DOPENSSL_USE_STATIC_LIBS=TRUE -DWITH_JSON_DISABLED=ON -DWITH_AAD=OFF \
    -DWITH_SERVER=OFF -DWITH_SERVER_INTERFACE=OFF -DWITH_CLIENT=OFF -DWITH_CLIENT_COMMON=OFF \
    -DWITH_SAMPLE=OFF -DWITH_CHANNELS=OFF -DWITH_FFMPEG=OFF -DWITH_SWSCALE=OFF \
    -DWITH_CCACHE=OFF -DWITH_CLANG_FORMAT=OFF -DWITH_MANPAGES=OFF -DWITH_KRB5=OFF \
    -DWITH_MACAUDIO=OFF -DWITH_SMARTCARD=OFF -DWITH_CUPS=OFF -DWITH_PCSC=OFF \
    -DWITH_X11=OFF -DWITH_WAYLAND=OFF -DBUILD_SHARED_LIBS=OFF -DBUILD_TESTING=OFF
cmake --build "$root/static" --target freerdp -j4

for archive in "$root/static/libfreerdp/libfreerdp3.a" "$root/static/winpr/libwinpr/libwinpr3.a" "$prefix/lib/libssl.a" "$prefix/lib/libcrypto.a"; do
    versions=$(otool -l "$archive" | awk '$1=="minos" {print $2}' | sort -u)
    echo "${archive##*/} macOS $versions"
    [[ $versions == "$minimum" ]]
done

cat >"$root/freerdp3.pc" <<PC
Name: FreeRDP
Description: FreeRDP for macOS $minimum
Version: 3.35.0
Cflags: -I$root/src/include -I$root/src/winpr/include -I$root/static/include -I$root/static/winpr/include -I$prefix/include
Libs: $root/static/libfreerdp/libfreerdp3.a $root/static/winpr/libwinpr/libwinpr3.a $prefix/lib/libssl.a $prefix/lib/libcrypto.a -lz -framework VideoToolbox -framework CoreMedia -framework CoreVideo -framework CoreFoundation -framework Carbon -framework IOKit -framework Foundation -framework Security -lobjc
PC
export PKG_CONFIG_PATH="$root:$PKG_CONFIG_PATH"
# pkg-configの探索先だけを変えると以前の静的ライブラリの絶対パスがGoのキャッシュに残る。
export GOCACHE="$root/go-cache"
node build/notices.mjs "$root/notices.txt"
cmp ui/THIRD_PARTY_NOTICES.txt "$root/notices.txt"
grep -Fxq 'FreeRDP / WinPR / OpenSSL' "$root/notices.txt"
export CGO_CFLAGS="$(go env CGO_CFLAGS) -mmacosx-version-min=$minimum"
export CGO_CXXFLAGS="$(go env CGO_CXXFLAGS) -mmacosx-version-min=$minimum"
link="-extldflags=-mmacosx-version-min=$minimum"
binary="${1:-$root/sandwich}"
if [[ $# == 0 ]]; then
    go test -count=1 -tags freerdp,freerdp_static -ldflags="$link" \
        . ./internal/transport/rdp ./internal/application/role/viewer 2>&1 | tee "$root/test.log"
    if grep -Fq 'built for newer' "$root/test.log"; then exit 1; fi
fi

go build -p 1 -trimpath -tags production,freerdp -ldflags="${2:--s -w} $link" \
    -o "$binary" . 2>&1 | tee "$root/link.log"
if grep -Fq 'built for newer' "$root/link.log"; then echo "最低対応OSを超える依存があります" >&2; exit 1; fi
[[ $(otool -l "$binary" | awk '$1 == "minos" {print $2}') == "$minimum" ]]
# 開発機だけにあるライブラリが必要な状態で配布しない。
otool -L "$binary" | awk 'NR > 1 && $1 !~ /^\/(usr\/lib|System\/Library)\// { print $1; failed=1 } END {exit failed}'
echo "Macの復旧クライアントを確認しました (macOS $minimum)"
