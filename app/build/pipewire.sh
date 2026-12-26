#!/usr/bin/env bash
set -euo pipefail
source build/serial.sh
root=$(mktemp -d)
cleanup() {
  for pid in "${reader:-}" "${source_pid:-}" "${daemon:-}"; do
    if [[ -n "$pid" ]]; then
      kill "$pid" 2>/dev/null || true
      wait "$pid" 2>/dev/null || true
    fi
  done
  rm -rf -- "$root"
}
trap cleanup EXIT
go test -c -o "$root/portal" -tags integration ./internal/device/portal
export XDG_RUNTIME_DIR="$root" PIPEWIRE_RUNTIME_DIR="$root" PIPEWIRE_REMOTE=pipewire-0
pipewire > "$root/pipewire.log" 2>&1 &
daemon=$!
for ((i=0;i<100;i++)); do
  [[ -S "$root/pipewire-0" ]] && break
  sleep .03
done
for format in BGRA RGBA BGRx RGBx; do
  echo "$format"
  gst-launch-1.0 -q videotestsrc is-live=true pattern=red ! \
    "video/x-raw,format=$format,width=640,height=360,framerate=60/1" ! \
    pipewiresink mode=provide stream-properties="props,node.name=sandwich_test" &
  source_pid=$!
  for ((i=0;i<100;i++)); do
    node=$(pw-cli ls Node | awk '/id [0-9]+,/{id=$2} /sandwich_test/{print int(id)}')
    [[ -n "$node" ]] && break
    sleep .03
  done
  SANDWICH_TEST_NODE="${node:?}" dbus-run-session -- "$root/portal" -test.run '^TestPipeWire$' -test.v -test.timeout 8s &
  reader=$!
  for ((i=0;i<100;i++)); do
    input=$(pw-link -i | sed -n '1p')
    [[ -n "$input" ]] && break
    sleep .01
  done
  pw-link sandwich_test:output_1 "${input:?}"
  for ((i=0;i<100;i++)); do
    [[ -e "$root/stop" ]] && break
    sleep .03
  done
  rm -f "$root/stop"
  kill "$source_pid"
  wait "$source_pid" || true
  source_pid=
  wait "$reader"
  reader=
done
