#!/bin/sh
set -eu
if [ "$#" -ne 1 ]; then
  printf '%s\n' 'Usage: start.sh <directory containing bot.json>' >&2
  exit 2
fi
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
CDPATH= cd -- "$1"
if [ ! -f bot.json ] || [ ! -r bot.json ]; then
  printf 'Missing or unreadable bot.json in %s. See docs/agent/development/README.md for a configuration example.\n' "$(pwd)" >&2
  exit 1
fi
"$root/scripts/setup.sh"
GOOS=$(go -C "$root" env GOHOSTOS)
GOARCH=$(go -C "$root" env GOHOSTARCH)
export GOOS GOARCH
"$root/scripts/build.sh"
name=alonabot-adapter-onebot11
case "$GOOS" in windows) name=$name.exe ;; esac
exec "$root/bin/$name"
