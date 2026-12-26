#!/usr/bin/env bash
set -euo pipefail
exec go run -p 1 ./build bundle "$@"
