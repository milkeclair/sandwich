#!/usr/bin/env bash
set -euo pipefail

[[ $# == 0 || $# == 2 ]]
[[ $(go env GOOS) == windows && $(go env GOARCH) == amd64 && $(go env CGO_ENABLED) == 1 ]]
[[ $MSYSTEM == UCRT64 ]]
export PATH="/ucrt64/bin:/usr/bin:$PATH"
ucrt=$(cygpath -m /ucrt64)
export CC=gcc CXX=g++ AR=ar
export PKG_CONFIG="$ucrt/bin/pkg-config.exe"
ssl_target=mingw64
# MinGWのWinPRではPOSIXのthreads.hとdlfcn.hを使用できない。
platform=(-G "MinGW Makefiles" -DUSE_UNWIND=OFF -DCMAKE_C_FLAGS=-D__STDC_NO_THREADS__=1
    "-DCMAKE_C_COMPILER=$ucrt/bin/gcc.exe" "-DCMAKE_CXX_COMPILER=$ucrt/bin/g++.exe"
    "-DCMAKE_MAKE_PROGRAM=$ucrt/bin/mingw32-make.exe" "-DCMAKE_RC_COMPILER=$ucrt/bin/windres.exe"
    "-DPKG_CONFIG_EXECUTABLE=$PKG_CONFIG" "-DZLIB_LIBRARY=$ucrt/lib/libz.a" "-DZLIB_INCLUDE_DIR=$ucrt/include")
# FreeRDPのヘッダーは既定でDLLからのインポートを宣言する。
defines="-D__STDC_NO_THREADS__=1 -DFREERDP_EXPORTS"
libs="-lws2_32 -lcredui -lcfgmgr32 -lm -lntdll -lcrypt32 -lshlwapi -lpathcch -lncrypt -ldbghelp -lsecur32 -ladvapi32 -lrpcrt4 -lntdsapi -lbcrypt -lcryptui -luser32 -lgdi32 -lshell32 -lole32 -loleaut32 -luuid -lcomdlg32"
source build/rdp-libs.sh

export CGO_CFLAGS="$(go env CGO_CFLAGS) -std=gnu11"
export CGO_LDFLAGS="$(go env CGO_LDFLAGS) -static"
if [[ $# == 0 || ${CHECK_RDP:-0} == 1 ]]; then
    go test -count=1 -tags integration,freerdp,freerdp_static \
        . ./internal/transport/rdp ./internal/transport/peer ./internal/application/role/viewer
fi
binary="${1:-$root/sandwich.exe}"
if [[ ${CHECK_RDP:-0} == 1 ]]; then
    # forme は Windows 絶対パスで ZIP を展開するため、検査時は Windows 標準の tar を優先する。
    windows_system_dir=$(cygpath -S)
    forme_check_path="$windows_system_dir:$PATH" check_go
fi
go build -p 1 -trimpath -tags production,freerdp -ldflags "${2:--s -w -H windowsgui}" -o "$binary" .

LC_ALL=C objdump -p "$binary" | awk '/DLL Name:/ {sub(/\r$/, "", $3); print tolower($3)}' > "$root/imports"
grep -Fxq kernel32.dll "$root/imports"
if grep -E '^(lib)?(freerdp|winpr|ssl|crypto|zlib|gcc_s|winpthread|stdc\+\+)' "$root/imports"; then
    echo "外部DLLが必要なためWindows版を配布できません" >&2
    exit 1
fi
