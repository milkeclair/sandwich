#!/usr/bin/env bash
set -euo pipefail
source build/serial.sh

root=$(mktemp -d)
trap 'rm -rf -- "$root"' EXIT
# HOMEを切り替えても検査用のGo環境は共有する。
GOPATH=$(go env GOPATH)
GOCACHE=$(go env GOCACHE)
export GOPATH GOCACHE
export HOME="$root" XDG_RUNTIME_DIR="$root" XDG_DATA_HOME="$root/data"
export XDG_CONFIG_HOME="$root/config" XDG_CACHE_HOME="$root/cache"
unset GNOME_KEYRING_CONTROL GNOME_KEYRING_PID DBUS_SESSION_BUS_ADDRESS
dbus-run-session -- bash -seu <<'TEST'
gnome-keyring-daemon --foreground --unlock --components=secrets < <(printf 'sandwich-test') &
daemon=$!
cleanup() {
  kill "$daemon" 2>/dev/null || true
  wait "$daemon" || true
}
trap cleanup EXIT
gdbus wait --session --timeout 10 org.freedesktop.secrets
kill -0 "$daemon"
go test -count=1 -p 1 -tags integration ./internal/security/keystore ./internal/wailsapi
TEST
