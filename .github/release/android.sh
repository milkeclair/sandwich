#!/usr/bin/env bash
set -euo pipefail
umask 077
: "${ANDROID_KEYSTORE:?署名用PKCS12が必要です}"
: "${ANDROID_PASSWORD:?署名用パスワードが必要です}"
[[ "${ANDROID_CERT_SHA256:-}" =~ ^[a-f0-9]{64}$ ]] || { echo '証明書のSHA-256を確認してください' >&2; exit 1; }
signer="$ANDROID_HOME/build-tools/36.0.0/apksigner"
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
printf '%s' "$ANDROID_KEYSTORE" | base64 --decode > "$tmp/key.p12"
unset ANDROID_KEYSTORE
"$signer" sign --ks "$tmp/key.p12" --ks-key-alias sandwich --ks-pass env:ANDROID_PASSWORD \
  --key-pass env:ANDROID_PASSWORD --out "$tmp/sandwich.apk" incoming/app-release-unsigned.apk
unset ANDROID_PASSWORD
digest=$("$signer" verify --print-certs "$tmp/sandwich.apk" | sed -n 's/^Signer #[0-9]* certificate SHA-256 digest: //p')
[[ "$digest" == "$ANDROID_CERT_SHA256" ]] || { echo '配布用の署名証明書と一致しません' >&2; exit 1; }
mv "$tmp/sandwich.apk" sandwich.apk
