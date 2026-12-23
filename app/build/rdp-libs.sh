#!/usr/bin/env bash
# OSごとの起動元で OpenSSL のターゲット、CMake の引数とリンク先を指定する。
set -euo pipefail

cache="${RDP_CACHE:-$(go env GOCACHE)/sandwich/rdp}"
digest_tool=(shasum -a 256)
if [[ $ssl_target == mingw64 ]]; then
    cache=$(cygpath -u "$cache")
    digest_tool=(sha256sum)
fi
mkdir -p "$cache"
cache=$(cd "$cache" && pwd -P)
root=$(mktemp -d)
trap 'rm -rf -- "$root"' EXIT

source_archive() {
    local url="$1" digest="$2" dest="$3"
    local file="$cache/${url##*/}"
    if [[ ! -f "$file" ]]; then
        curl --proto '=https' -fsSL --retry 2 "$url" -o "$root/archive"
        echo "$digest  $root/archive" | "${digest_tool[@]}" -c -
        mv "$root/archive" "$file"
    fi
    echo "$digest  $file" | "${digest_tool[@]}" -c -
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
    set -- "$ssl_target"
    if [[ $ssl_target == android-arm64 ]]; then set -- "$@" -D__ANDROID_API__=29; fi
    if [[ $ssl_target == mingw64 ]]; then set -- "$@" no-asm; fi
    ./Configure "$@" no-shared no-tests no-module no-autoload-config --prefix="$prefix" --libdir=lib
    make -j4 build_libs
    make install_dev
)

# MSYSのPerlとmakeにはPOSIXパス、Windows版のCMakeとGoにはドライブ付きのパスを渡す。
if [[ $ssl_target == mingw64 ]]; then
    root=$(cygpath -m "$root")
    prefix="$root/prefix"
fi
export PKG_CONFIG_PATH="$prefix/lib/pkgconfig"
cmake -S "$root/src" -B "$root/static" -DCMAKE_BUILD_TYPE=Release \
    "${platform[@]}" -DCMAKE_INTERPROCEDURAL_OPTIMIZATION=OFF \
    -DOPENSSL_ROOT_DIR="$prefix" -DOPENSSL_INCLUDE_DIR="$prefix/include" \
    -DOPENSSL_SSL_LIBRARY="$prefix/lib/libssl.a" -DOPENSSL_CRYPTO_LIBRARY="$prefix/lib/libcrypto.a" \
    -DOPENSSL_USE_STATIC_LIBS=TRUE -DWITH_JSON_DISABLED=ON -DWITH_AAD=OFF \
    -DWITH_SERVER=OFF -DWITH_SERVER_INTERFACE=OFF -DWITH_CLIENT=OFF -DWITH_CLIENT_COMMON=OFF \
    -DWITH_SAMPLE=OFF -DWITH_CHANNELS=OFF -DWITH_FFMPEG=OFF -DWITH_SWSCALE=OFF \
    -DWITH_CCACHE=OFF -DWITH_CLANG_FORMAT=OFF -DWITH_MANPAGES=OFF -DWITH_KRB5=OFF \
    -DWITH_MACAUDIO=OFF -DWITH_SMARTCARD=OFF -DWITH_CUPS=OFF -DWITH_PCSC=OFF \
    -DWITH_X11=OFF -DWITH_WAYLAND=OFF -DBUILD_SHARED_LIBS=OFF -DBUILD_TESTING=OFF
cmake --build "$root/static" --target freerdp -j4

archives="$root/static/libfreerdp/libfreerdp3.a $root/static/winpr/libwinpr/libwinpr3.a $prefix/lib/libssl.a $prefix/lib/libcrypto.a"
if [[ $ssl_target == mingw64 ]]; then
    archives="-L$root/static/libfreerdp -L$root/static/winpr/libwinpr -L$prefix/lib -lfreerdp3 -lwinpr3 -lssl -lcrypto"
fi
cat >"$root/freerdp3.pc" <<PC
Name: FreeRDP
Description: FreeRDP for $ssl_target
Version: 3.35.0
Cflags: ${defines:-} -I$root/src/include -I$root/src/winpr/include -I$root/static/include -I$root/static/winpr/include -I$prefix/include
Libs: $archives -lz $libs
PC
if [[ $ssl_target == mingw64 ]]; then
    export PKG_CONFIG_PATH="$root"
else
    export PKG_CONFIG_PATH="$root:$PKG_CONFIG_PATH"
fi
# pkg-configの探索先だけを変えると以前の静的ライブラリの絶対パスがGoのキャッシュに残る。
export GOCACHE="$root/go-cache"
node build/notices.mjs "$root/notices.txt"
cmp ui/THIRD_PARTY_NOTICES.txt "$root/notices.txt"
grep -Fxq 'FreeRDP / WinPR / OpenSSL' "$root/notices.txt"

# FreeRDPのヘッダーとpkg-config設定はこのビルド中だけ利用できる。
check_go() {
    [[ ${CHECK_RDP:-0} == 1 ]] || return 0
    local failed=0
    GOFLAGS=-tags=integration frontend/node_modules/.bin/forme check go || failed=1
    GOFLAGS=-tags=integration,freerdp,freerdp_static frontend/node_modules/.bin/forme check go || failed=1
    return "$failed"
}
