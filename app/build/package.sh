#!/usr/bin/env bash
set -euo pipefail
node build/edition.mjs
bash build/vp9.sh
dest="${1:?出力先が必要です}"
mkdir -p "$dest"
dest=$(cd "$dest" && pwd)
source build/update.sh
flags="-s -w $update_flags"
if [[ "${EDITION:-generic}" == private ]]; then
    flags="$flags -X main.endpoint=$DEFAULT_SIGNALING_URL -X main.releases=$RELEASES_URL"
fi
node build/notices.mjs "$dest/THIRD_PARTY_NOTICES.txt"
cmp ui/THIRD_PARTY_NOTICES.txt "$dest/THIRD_PARTY_NOTICES.txt"
build() {
    go build -p 1 -trimpath -tags production -ldflags "$flags" -o "$1" .
}
case "$(go env GOOS)" in
windows)
    flags="$flags -H windowsgui"
    build "$dest/sandwich.exe"
    ;;
darwin)
    if [[ ${2:-} == --intermediate ]]; then
        [[ -n $update_flags && -z ${MAC_SIGN_ID+x} && -z ${MAC_SIGN_KEYCHAIN+x} ]] || exit 1
    elif [[ -n $update_flags ]]; then
        : "${MAC_SIGN_ID:?自動更新には固定の署名証明書が必要です}"
    fi
    minimum=$(plutil -extract LSMinimumSystemVersion raw build/Info.plist)
    # 環境変数だけでは Go が別の OS 向けの cgo キャッシュを再利用する。
    export CGO_CFLAGS="$(go env CGO_CFLAGS) -mmacosx-version-min=$minimum"
    export CGO_CXXFLAGS="$(go env CGO_CXXFLAGS) -mmacosx-version-min=$minimum"
    flags="$flags -extldflags=-mmacosx-version-min=$minimum"
    root="$(mktemp -d)"
    trap 'rm -rf -- "$root"' EXIT
    app="$root/sandwich.app"
    mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
    build "$app/Contents/MacOS/sandwich"
    [[ $(otool -l "$app/Contents/MacOS/sandwich" | awk '$1 == "minos" {print $2}') == "$minimum" ]]
    cp "$dest/THIRD_PARTY_NOTICES.txt" "$app/Contents/Resources/"
    cp build/Info.plist "$app/Contents/"
    plutil -replace CFBundleVersion -string "${UPDATE_BUILD:-${GITHUB_RUN_NUMBER:-1}}" "$app/Contents/Info.plist"
    # 中間ZIPは固定鍵を持つ署名ジョブにだけ渡し、配布用DMGはそこで作る。
    if [[ ${2:-} == --intermediate ]]; then
        ditto -c -k --keepParent "$app" "$dest/sandwich.zip"
        exit 0
    fi
    bash build/sign-macos.sh "$app"
    if [[ -n $update_flags ]]; then
        ditto -c -k --keepParent "$app" "$dest/sandwich.zip"
    fi
    hdiutil create -quiet -volname sandwich -srcfolder "$root" -format UDZO "$dest/sandwich.dmg"
    hdiutil verify "$dest/sandwich.dmg"
    ;;
linux)
    root="$(mktemp -d)"
    build "$root/AppRun"
    export LC_ALL=C
    readelf -d "$root/AppRun" | sed -n 's/.*Shared library: \[\(.*\)\]/\1/p' | sort > "$root/needed"
    case "$(go env GOARCH)" in
        amd64) loader=ld-linux-x86-64.so.2 ;;
        arm64) loader=ld-linux-aarch64.so.1 ;;
        *) exit 1 ;;
    esac
    {
        if grep -Fxq "$loader" "$root/needed"; then echo "$loader"; fi
        grep '^lib.*\.so\.' build/licenses/linux.txt
    } | diff -u - "$root/needed"
    rm "$root/needed"
    chmod 0755 "$root"
    cp "$dest/THIRD_PARTY_NOTICES.txt" build/sandwich.{desktop,png} "$root/"
    tool=$(mktemp)
    curl -fsSL https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage -o "$tool"
    echo "e8c1169c4af66c3184d7ee110713d4be04befe671fa358e2c1591ee840553b03  $tool" | sha256sum -c -
    chmod +x "$tool"
    work=$(mktemp -d)
    trap 'rm -rf -- "$work" "$root" "$tool"' EXIT
    bash build/runtime.sh "$work"
    cp -R "$work/sources" "$root/"
    ARCH=x86_64 "$tool" --appimage-extract-and-run --runtime-file "$work/runtime" "$root" "$dest/sandwich.AppImage"
    cd "$work"
    "$dest/sandwich.AppImage" --appimage-extract
    diff -r sources squashfs-root/sources
    cmp "$root/sandwich.png" squashfs-root/.DirIcon
    cmp squashfs-root/THIRD_PARTY_NOTICES.txt "$dest/THIRD_PARTY_NOTICES.txt"
    ;;
*) exit 1 ;;
esac
