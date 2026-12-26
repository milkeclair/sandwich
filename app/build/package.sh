#!/usr/bin/env bash
set -euo pipefail
source build/serial.sh
exec go run -p 1 ./build bundle "$@"
