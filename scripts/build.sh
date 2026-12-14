#!/bin/sh
set -eu
CDPATH= cd -- "$(dirname -- "$0")/.."
export GOWORK=off
name=alonabot-adapter-onebot11
target=$(go env GOOS)
case "$target" in windows) name=$name.exe ;; esac
mkdir -p bin
CGO_ENABLED=0 go build -mod=readonly -o "bin/$name" ./cmd/alonabot-adapter-onebot11
printf 'Built %s/bin/%s\n' "$(pwd)" "$name"
