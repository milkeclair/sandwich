#!/usr/bin/env bash
set -euo pipefail
mkdir release
cp out/desktop-Windows/sandwich.exe out/desktop-Linux/sandwich sandwich.apk release/
cp signed/sandwich.{zip,dmg} release/
notices=out/desktop-Linux/THIRD_PARTY_NOTICES.txt
cmp out/desktop-Windows/THIRD_PARTY_NOTICES.txt "$notices"
cmp out/desktop-macOS/THIRD_PARTY_NOTICES.txt "$notices"
unzip -p release/sandwich.apk assets/THIRD_PARTY_NOTICES.txt | cmp - "$notices"
unzip -p release/sandwich.zip sandwich.app/Contents/Resources/THIRD_PARTY_NOTICES.txt | cmp - "$notices"
