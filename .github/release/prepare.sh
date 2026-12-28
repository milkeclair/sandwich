#!/usr/bin/env bash
set -euo pipefail
mkdir release
cp out/desktop-Windows/sandwich.exe out/desktop-Linux/sandwich out/signed-Android/sandwich.apk release/
cp out/signed-macOS/sandwich.{zip,dmg} release/
notices=out/desktop-Linux/THIRD_PARTY_NOTICES.txt
for file in out/desktop-*/THIRD_PARTY_NOTICES.txt; do cmp "$file" "$notices"; done
unzip -p release/sandwich.apk assets/THIRD_PARTY_NOTICES.txt | cmp - "$notices"
unzip -p release/sandwich.zip sandwich.app/Contents/Resources/THIRD_PARTY_NOTICES.txt | cmp - "$notices"
