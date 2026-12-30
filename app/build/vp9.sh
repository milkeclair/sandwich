#!/usr/bin/env bash
set -euo pipefail
source build/serial.sh
# Linux はディストリビューションの静的ライブラリを使用する。
target=${1:-$(go env GOOS)}
if [[ $target == windows || $target == linux ]]; then bash build/nvenc.sh; fi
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
source build/native-cache.sh
required=(lib/libvpx.a lib/libyuv.a include/vpx/vpx_codec.h include/libyuv/convert.h)
if [[ -n ${SANDWICH_NATIVE_CACHE:-} ]]; then
    cache=$(native_cache_dir vp9 "$target")
fi
if [[ -n ${SANDWICH_NATIVE_CACHE:-} ]] && native_cache_hit "$cache" "${required[@]}"; then
    :
elif [[ -n ${SANDWICH_NATIVE_CACHE:-} || ! -f "$cache/lib/libyuv.a" ]]; then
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
        export CC="$bin/aarch64-linux-android34-clang" CXX="$bin/aarch64-linux-android34-clang++"
        export AS="$CC" LD="$CC" AR="$bin/llvm-ar" NM="$bin/llvm-nm" STRIP="$bin/llvm-strip" RANLIB="$bin/llvm-ranlib"
        ;;
      *) echo "対象外のビルド環境 $target-$arch" >&2;exit 1 ;;
    esac
    src/configure --target="$build" --prefix="$tmp/out" --disable-examples --disable-tools --disable-docs --disable-unit-tests --enable-realtime-only --disable-vp8 --enable-vp9 --enable-pic
    make -j"$build_jobs" install
    # libvpx が同梱する libyuv から画面の色変換に必要な処理をリンクする。
    mkdir yuv
    cd yuv
    yuv=../src/third_party/libyuv
    "${CXX:-c++}" -std=c++17 -fPIC -O3 -fno-exceptions -fno-rtti -I"$yuv/include" -c "$yuv"/source/{convert,convert_argb,convert_from,convert_from_argb,cpu_id,planar_functions,rotate*,row*,scale*,video_common}.cc
    "${AR:-ar}" rcs ../out/lib/libyuv.a ./*.o
    cp -R "$yuv/include/libyuv" ../out/include/
    if [[ -n ${SANDWICH_NATIVE_CACHE:-} ]]; then
        stage=$(mktemp -d "$(dirname "$cache")/.build.XXXXXXXX")
        trap 'rm -rf -- "$stage"' EXIT
        mkdir -p "$stage/include" "$stage/lib"
        cp -RL "../out/include/." "$stage/include/"
        cp "../out"/lib/*.a "$stage/lib/"
        native_cache_publish "$stage" "$cache" "${required[@]}"
        rm -rf -- "$stage"
    else
        mkdir -p "$(dirname "$cache")"
        mv "../out" "$cache"
    fi
    )
fi
if [[ -n ${SANDWICH_NATIVE_CACHE:-} ]]; then
    native_tool verify "$cache"
    for required_file in "${required[@]}"; do [[ -s "$cache/$required_file" ]]; done
fi
mkdir -p "$dest"
cp -R "$cache/include" "$cache/lib" "$dest/"
