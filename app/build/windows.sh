#!/usr/bin/env bash

set -euo pipefail

bash build/vp9.sh
# 後続のGit Bashではランナー標準のMinGWが優先され、VP9とCランタイムが異なる。
cygpath -w /ucrt64/bin >> "$GITHUB_PATH"
cc=$(cygpath -m /ucrt64/bin/gcc.exe)
cxx=$(cygpath -m /ucrt64/bin/g++.exe)
{
  echo "CC=$cc"
  echo "CXX=$cxx"
} >> "$GITHUB_ENV"
