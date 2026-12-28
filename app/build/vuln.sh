#!/usr/bin/env bash
set -euo pipefail

# Android 向けでも検査ツール自身はホスト向けに作り、解析には対象 OS の環境を使う。
bin=$(mktemp -d)
trap 'rm -rf -- "$bin"' EXIT
dest="$bin"
if [[ $(go env GOHOSTOS) == windows ]]; then dest=$(cygpath -m "$bin"); fi
env -u GOOS -u GOARCH CGO_ENABLED=0 GOBIN="$dest" \
  go install -p 1 golang.org/x/vuln/cmd/govulncheck@v1.11.0

GOMAXPROCS=1 "$bin/govulncheck" "$@" ./...
