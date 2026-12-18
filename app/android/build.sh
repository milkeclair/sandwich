set -euo pipefail
export GOMAXPROCS=2
go mod download
wails=$(go list -m -f '{{.Dir}}' github.com/wailsapp/wails/v3)
root="$PWD/android/out"
template="$wails/internal/commands/build_assets/android"
mkdir -p "$root/app/src/main"
cp -R "$template"/{build.gradle,settings.gradle,gradle,gradle.properties,gradlew} "$root/"
cp android/build.gradle "$root/app/"
chmod -R u+w "$root"
export ANDROID_NDK_HOME=$(find "$ANDROID_HOME/ndk" -mindepth 1 -maxdepth 1 -type d | sort -V | tail -1)
cc="$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android29-clang"
test -x "$cc"
bash build/vp9.sh android
test -f "$ANDROID_HOME/platforms/android-36/android.jar"
dest="$root/app/src/main"
mkdir -p "$dest/jniLibs/arm64-v8a"
# Pion が Android のインターフェース列挙に使う anet v0.0.5 は net.zoneCache を参照する。
CGO_ENABLED=1 GOOS=android GOARCH=arm64 CC="$cc" go build -p 1 -tags production -trimpath -ldflags=-checklinkname=0 -buildmode=c-shared -o "$dest/jniLibs/arm64-v8a/libwails.so" .
mkdir -p "$dest/assets"
if [[ "${EDITION:-generic}" == private ]]; then
    [[ "${SIGNALING_URL:-}" =~ ^https://[a-z0-9.-]+/$ ]] || exit 1
elif [[ -n "${SIGNALING_URL:-}" || "${EDITION:-generic}" != generic ]]; then
    exit 1
fi
if [[ "${EDITION:-generic}" == private ]]; then
    [[ "${RELEASES_URL:-}" =~ ^https://github.com/[a-zA-Z0-9_.-]+/[a-zA-Z0-9_.-]+/releases$ ]] || exit 1
    printf '%s' "$RELEASES_URL" > "$dest/assets/releases"
else
    printf '%s' https://github.com/milkeclair/sandwich/releases > "$dest/assets/releases"
fi
printf '%s' "${SIGNALING_URL:-}" > "$dest/assets/endpoint"
cp ui/screen.{html,css,js} "$dest/assets/"
node build/notices.mjs "$dest/assets/THIRD_PARTY_NOTICES.txt"
cmp ui/THIRD_PARTY_NOTICES.txt "$dest/assets/THIRD_PARTY_NOTICES.txt"
cp -R android/java/. "$dest/java/"
cp -R android/res "$dest/"
cp android/AndroidManifest.xml "$dest/"
cd "$root"
bash gradlew --no-daemon --max-workers=2 :app:assembleDebug
apk=app/build/outputs/apk/debug/app-debug.apk
unzip -p "$apk" assets/screen.html | cmp - "$dest/assets/screen.html"
unzip -p "$apk" assets/THIRD_PARTY_NOTICES.txt | cmp - "$dest/assets/THIRD_PARTY_NOTICES.txt"
webkit=$(unzip -p "$apk" META-INF/androidx.webkit_webkit.version)
grep -Fxq "androidx.webkit:webkit:$webkit" "$dest/assets/THIRD_PARTY_NOTICES.txt"
unzip -p "$apk" assets/endpoint | cmp - "$dest/assets/endpoint"
