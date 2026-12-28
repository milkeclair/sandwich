#!/usr/bin/env bash
set -euo pipefail
umask 077
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
export UPDATE_SIGNING_FILE="$tmp/key.pem"
printf %s "${UPDATE_SIGNING_KEY:?}" | base64 --decode > "$UPDATE_SIGNING_FILE"
unset UPDATE_SIGNING_KEY
publish() {
  local platform=$1 file=$2
  ./publisher publish "$platform" "release/$file" "$tmp/signed"
  cmp "release/$file" "$tmp/signed/$platform.bin"
  cp "$tmp/signed/$platform.txt" release/
}
publish windows-amd64 sandwich.exe
publish linux-amd64 sandwich
publish darwin-arm64 sandwich.zip
publish android-arm64 sandwich.apk
