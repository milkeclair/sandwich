set -euo pipefail
[[ $# == 0 || ( $# == 1 && $1 == --check-rdp ) ]]
export GOMAXPROCS=2
source build/serial.sh
node build/edition.mjs
source build/update.sh
go mod download
export ANDROID_NDK_HOME=$(find "$ANDROID_HOME/ndk" -mindepth 1 -maxdepth 1 -type d | sort -V | tail -1)
# Apple Silicon でも NDK のホスト名は darwin-x86_64。
host=$(go env GOHOSTOS)
export ANDROID_BIN="$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/$host-x86_64/bin"
test -x "$ANDROID_BIN/aarch64-linux-android29-clang"
bash build/vp9.sh android
if [[ $# == 1 ]]; then
    exec bash build/rdp-android.sh
fi
wails=$(go list -m -f '{{.Dir}}' github.com/wailsapp/wails/v3)
root="$PWD/android/out"
template="$wails/internal/commands/build_assets/android"
mkdir -p "$root/app/src/main"
cp -R "$template"/{build.gradle,settings.gradle,gradle,gradle.properties,gradlew} "$root/"
cp android/build.gradle "$root/app/"
chmod -R u+w "$root"
test -f "$ANDROID_HOME/platforms/android-36/android.jar"
dest="$root/app/src/main"
mkdir -p "$dest/jniLibs/arm64-v8a"
bash build/rdp-android.sh "$dest/jniLibs/arm64-v8a/libwails.so" "$update_flags"
mkdir -p "$dest/assets"
if [[ "${EDITION:-generic}" == private ]]; then
    printf '%s' "$RELEASES_URL" > "$dest/assets/releases"
else
    printf '%s' https://github.com/milkeclair/sandwich/releases > "$dest/assets/releases"
fi
printf '%s' "${DEFAULT_SIGNALING_URL:-}" > "$dest/assets/endpoint"
cp ui/screen.{html,css,js} "$dest/assets/"
node build/notices.mjs "$dest/assets/THIRD_PARTY_NOTICES.txt"
cmp ui/THIRD_PARTY_NOTICES.txt "$dest/assets/THIRD_PARTY_NOTICES.txt"
cp -R android/java/. "$dest/java/"
cp -R android/res "$dest/"
cp android/AndroidManifest.xml "$dest/"
tasks=(:app:assembleDebug)
apks=(app/build/outputs/apk/debug/app-debug.apk)
if [[ -n $update_flags ]]; then
    cp android/updates.xml "$root/app/src/updates.xml"
    tasks+=(:app:assembleRelease)
    apks+=(app/build/outputs/apk/release/app-release-unsigned.apk)
fi
gradle_jobs=2
if [[ $build_jobs == 1 ]]; then gradle_jobs=1; fi
cd "$root"
bash gradlew --no-daemon --max-workers="$gradle_jobs" "${tasks[@]}"
apk=${apks[0]}
"$ANDROID_HOME/build-tools/36.0.0/aapt2" dump permissions "$apk" | grep -F "name='android.permission.POST_NOTIFICATIONS'"
unzip -p "$apk" assets/screen.html | cmp - "$dest/assets/screen.html"
unzip -p "$apk" assets/THIRD_PARTY_NOTICES.txt | cmp - "$dest/assets/THIRD_PARTY_NOTICES.txt"
webkit=$(unzip -p "$apk" META-INF/androidx.webkit_webkit.version)
grep -Fxq "androidx.webkit:webkit:$webkit" "$dest/assets/THIRD_PARTY_NOTICES.txt"
unzip -p "$apk" assets/endpoint | cmp - "$dest/assets/endpoint"

aapt="$ANDROID_HOME/build-tools/36.0.0/aapt2"
for apk in "${apks[@]}"; do
    echo "更新設定を検査中 $apk"
    manifest=$("$aapt" dump xmltree --file AndroidManifest.xml "$apk")
    if [[ -n $update_flags ]]; then
        grep -Fq 'android.permission.REQUEST_INSTALL_PACKAGES' <<< "$manifest"
        grep -Fq 'android.permission.UPDATE_PACKAGES_WITHOUT_USER_ACTION' <<< "$manifest"
        grep -Fq 'com.wails.app.Updates$Result' <<< "$manifest"
    elif grep -Eq 'REQUEST_INSTALL_PACKAGES|UPDATE_PACKAGES_WITHOUT_USER_ACTION|Updates\$Result' <<< "$manifest"; then
        echo '自動更新を無効にしたAPKに更新設定があります' >&2
        exit 1
    fi
done
