#!/usr/bin/env bash
set -euo pipefail
# Linux はディストリビューションの静的ライブラリを使用する。
target=${1:-$(go env GOOS)}
bash build/opus.sh "$target"
arch=$(go env GOARCH)
case "$target" in
  linux) exit 0 ;;
  android) arch=arm64 ;;
esac
commit=6df3ec34557879fff673706f4a1d9fbd0f3a6f0e
dest="$PWD/internal/media/vp9/native/$target-$arch"
cache="${VP9_CACHE:-$(go env GOCACHE)/sandwich}/$target-$arch-$commit-v1"
if [[ "$target" == darwin ]]; then
    MACOSX_DEPLOYMENT_TARGET=$(plutil -extract LSMinimumSystemVersion raw build/Info.plist)
    export MACOSX_DEPLOYMENT_TARGET
    cache="$cache-$MACOSX_DEPLOYMENT_TARGET"
fi
if [[ ! -f "$cache/lib/libyuv.a" ]]; then
    tmp=$(mktemp -d)
    trap 'rm -rf -- "$tmp"' EXIT
    (
    cd "$tmp"
    git clone -q --depth=1 --branch v1.17.0 https://github.com/webmproject/libvpx.git src
    [[ $(git -C src rev-parse HEAD) == "$commit" ]]
    case "$target-$arch" in
      darwin-arm64) build=arm64-darwin25-gcc ;;
      darwin-amd64) build=x86_64-darwin25-gcc ;;
      windows-amd64) build=x86_64-win64-gcc ;;
      android-arm64)
        build=arm64-android-gcc
        bin="${ANDROID_BIN:?android/build.sh から実行してください}"
        export CC="$bin/aarch64-linux-android29-clang" CXX="$bin/aarch64-linux-android29-clang++"
        export AS="$CC" LD="$CC" AR="$bin/llvm-ar" NM="$bin/llvm-nm" STRIP="$bin/llvm-strip" RANLIB="$bin/llvm-ranlib"
        ;;
      *) echo "対象外のビルド環境 $target-$arch" >&2;exit 1 ;;
    esac
    src/configure --target="$build" --prefix="$tmp/out" --disable-examples --disable-tools --disable-docs --disable-unit-tests --enable-realtime-only --disable-vp8 --enable-vp9 --enable-pic
    make -j4 install
    # libvpx が同梱する libyuv から画面の色変換に必要な処理をリンクする。
    mkdir yuv
    cd yuv
    yuv=../src/third_party/libyuv
    "${CXX:-c++}" -std=c++17 -fPIC -O3 -fno-exceptions -fno-rtti -I"$yuv/include" -c "$yuv"/source/{convert,convert_argb,convert_from,convert_from_argb,cpu_id,planar_functions,rotate*,row*,scale*,video_common}.cc
    "${AR:-ar}" rcs ../out/lib/libyuv.a ./*.o
    cp -R "$yuv/include/libyuv" ../out/include/
    mkdir -p "$(dirname "$cache")"
    mv ../out "$cache"
    )
fi
mkdir -p "$dest"
cp -R "$cache/include" "$cache/lib" "$dest/"
