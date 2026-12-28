#!/usr/bin/env bash
set -Eeuo pipefail
trap 'echo "Mac版の署名処理に失敗しました（mac.sh $LINENO 行目）" >&2' ERR
umask 077
[[ $MAC_SIGN_ID =~ ^[0-9A-Fa-f]{40}$ ]]
MAC_SIGN_ID=$(printf %s "$MAC_SIGN_ID" | tr a-f A-F)
tmp=$(mktemp -d)
chain="$tmp/mac.keychain-db"
mounted=no
cleanup() {
  if [[ -f $chain ]]; then security delete-keychain "$chain"; fi
  if [[ $mounted == yes ]]; then hdiutil detach "$tmp/disk"; fi
  rm -rf -- "$tmp"
}
trap cleanup EXIT
printf %s "${MAC_KEYSTORE:?}" | base64 -D > "$tmp/mac.p12"
unset MAC_KEYSTORE
password=$(openssl rand -hex 32)
security create-keychain -p "$password" "$chain"
security unlock-keychain -p "$password" "$chain"
security import "$tmp/mac.p12" -k "$chain" -P "${MAC_PASSWORD:?}" -T /usr/bin/codesign
unset MAC_PASSWORD
# 自己署名証明書も照合するため、信頼済みの項目だけに絞る -v は使わない。
has_identity() {
  security find-identity -p codesigning "$@" | awk -v id="$MAC_SIGN_ID" '$2 == id { found=1 } END { exit !found }'
}
if ! has_identity "$chain"; then
  echo '取り込んだ署名鍵と証明書の組に MAC_SIGN_ID が見つかりません。' >&2
  exit 1
fi
security set-key-partition-list -S apple-tool:,apple: -s -k "$password" "$chain" >/dev/null
# GitHubの使い捨てランナーでは、署名時の検索先を今回取り込んだ鍵だけに絞る。
if [[ ${RUNNER_ENVIRONMENT:-} == github-hosted ]]; then
  security list-keychains -d user -s "$chain"
  if ! has_identity; then
    echo '指定した証明書と秘密鍵の組が署名時の検索先にありません。' >&2
    exit 1
  fi
fi
mkdir "$tmp/root"
ditto -x -k incoming/sandwich.zip "$tmp/root"
app="$tmp/root/sandwich.app"
[[ $(plutil -extract CFBundleVersion raw "$app/Contents/Info.plist") == "${UPDATE_VERSION#v}" ]]
codesign --force --sign "$MAC_SIGN_ID" --keychain "$chain" "$app"

verify() {
  local fingerprint
  codesign --verify --strict "$1"
  codesign -d --extract-certificates="$tmp/$2" "$1"
  fingerprint=$(openssl x509 -inform DER -in "$tmp/${2}0" -noout -fingerprint -sha1 | cut -d= -f2 | tr -d :)
  [[ "$fingerprint" == "$MAC_SIGN_ID" ]]
}
verify "$app" original
mkdir "$tmp/output"
ditto -c -k --keepParent "$app" "$tmp/output/sandwich.zip"
ditto -x -k "$tmp/output/sandwich.zip" "$tmp/unpacked"
verify "$tmp/unpacked/sandwich.app" zip

hdiutil create -quiet -volname sandwich -srcfolder "$tmp/root" -format UDZO "$tmp/output/sandwich.dmg"
hdiutil verify "$tmp/output/sandwich.dmg"
hdiutil attach -readonly -nobrowse -mountpoint "$tmp/disk" "$tmp/output/sandwich.dmg"
mounted=yes
verify "$tmp/disk/sandwich.app" dmg
hdiutil detach "$tmp/disk"
mounted=no
mkdir signed
mv "$tmp/output/sandwich.zip" "$tmp/output/sandwich.dmg" signed/
