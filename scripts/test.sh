#!/bin/sh
set -eu
CDPATH= cd -- "$(dirname -- "$0")/.."
export GOWORK=off
CGO_ENABLED=1 exec go test -mod=readonly -race ./...
