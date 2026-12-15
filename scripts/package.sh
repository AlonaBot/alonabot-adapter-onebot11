#!/bin/sh
set -eu
CDPATH= cd -- "$(dirname -- "$0")/.."
if ! command -v alonabot >/dev/null 2>&1; then
  printf '%s\n' 'Build the CLI from the SDK version locked in go.mod and add alonabot to PATH. See docs/agent/development/README.md.' >&2
  exit 1
fi
export GOWORK=off
if [ "$#" -gt 1 ]; then
  printf '%s\n' 'Usage: package.sh [os/arch]' >&2
  exit 2
fi
if [ "$#" -eq 0 ]; then
  os=$(go env GOHOSTOS)
  arch=$(go env GOHOSTARCH)
  target=$os/$arch
else
  target=$1
fi
case "$target" in
  linux/amd64|linux/arm64|windows/amd64|darwin/amd64|darwin/arm64) ;;
  *) printf 'Unsupported release target: %s\n' "$target" >&2; exit 2 ;;
esac
alonabot check .
alonabot pack . --out dist --target "$target"
printf 'Packages: %s/dist\n' "$(pwd)"
