#!/usr/bin/env bash
set -euo pipefail
umask 077

runtime=${XDG_RUNTIME_DIR:?}
socket="$runtime/sandwich-wayvnc.sock"

wayvnc --config=/etc/sandwich/wayvnc.conf --socket="$runtime/sandwich-wayvncctl.sock" "unix:$socket" &
wayvnc_pid=$!
bridge_pid=

cleanup() {
  if [[ -n "$bridge_pid" ]]; then
    kill "$bridge_pid" 2>/dev/null || true
    wait "$bridge_pid" 2>/dev/null || true
  fi
  kill "$wayvnc_pid" 2>/dev/null || true
  wait "$wayvnc_pid" 2>/dev/null || true
}
trap cleanup EXIT
trap 'exit 0' HUP INT TERM

while kill -0 "$wayvnc_pid" 2>/dev/null; do
  if [[ -S "$socket" ]]; then
    /usr/local/bin/sandwich --recovery-seat greeter &
    bridge_pid=$!
    wait "$bridge_pid" || true
    bridge_pid=
  fi
  sleep 5
done

wait "$wayvnc_pid"
