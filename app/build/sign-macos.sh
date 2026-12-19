#!/usr/bin/env bash
set -euo pipefail
app=${1:?署名対象のアプリが必要です}
if [[ -z ${MAC_SIGN_ID+x} && -z ${MAC_SIGN_KEYCHAIN+x} ]]; then
    codesign --force --sign - "$app"
else
    # 空のCI変数でアドホック署名に戻ると、更新時に旧版の権限を引き継げなくなる。
    [[ ${MAC_SIGN_ID:-} =~ ^[0-9a-fA-F]{40}$ ]] || { echo 'MAC_SIGN_ID に証明書のSHA-1を指定してください。' >&2; exit 1; }
    args=()
    if [[ -n ${MAC_SIGN_KEYCHAIN+x} ]]; then
        test -f "$MAC_SIGN_KEYCHAIN"
        args=(--keychain "$MAC_SIGN_KEYCHAIN")
    fi
    codesign --force --sign "$MAC_SIGN_ID" ${args[@]+"${args[@]}"} "$app"
fi
codesign --verify --strict "$app"
