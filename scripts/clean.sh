#!/bin/sh
set -eu
CDPATH= cd -- "$(dirname -- "$0")/.."
for dir in bin dist; do
  if [ -L "$dir" ]; then
    printf 'Refusing to clean symbolic link: %s\n' "$dir" >&2
    exit 1
  fi
done
rm -f bin/alonabot-adapter-onebot11 bin/alonabot-adapter-onebot11.exe
version=$(sed -n 's/^version: //p' plugin.yaml)
for target in linux-amd64 linux-arm64 windows-amd64 darwin-amd64 darwin-arm64; do
  rm -f "dist/alonabot-adapter-onebot11-$version-$target.tar.gz"
done
