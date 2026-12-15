#!/bin/sh
set -eu
CDPATH= cd -- "$(dirname -- "$0")/.."
export GOWORK=off
for file in scripts/*.sh scripts/hooks/commit-msg; do
  case "$(head -n 1 "$file")" in
    *bash) bash -n "$file" ;;
    *) sh -n "$file" ;;
  esac
done
for tool in golangci-lint alonabot; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    printf '%s is required; see docs/agent/development/README.md for the project toolchain.\n' "$tool" >&2
    exit 1
  fi
done
git diff --check
git diff --cached --check
# 文件清单及 Schema 检查只写入临时目录。
mkdir -p tmp
check_dir=$(mktemp -d "$PWD/tmp/check.XXXXXXXX")
trap 'rm -rf -- "$check_dir"' 0
trap 'exit 1' HUP INT TERM
git ls-files -z --cached --others --exclude-standard -- '*.go' > "$check_dir/go-files"
unformatted=$(xargs -0 sh -c '
  for file do
    if [ -f "$file" ]; then
      gofmt -l "./$file" || exit "$?"
    fi
  done
' -- < "$check_dir/go-files")
if [ -n "$unformatted" ]; then
  printf 'Unformatted Go files:\n%s\n' "$unformatted" >&2
  exit 1
fi
go run github.com/AlonaBot/AlonaBot/scripts/commentcheck@v0.6.0-dev.0.0.20261208002831-7576aec7ce8d .

# 执行与 go generate 相同的生成器，不触碰源码。
go build -mod=readonly -o "$check_dir/generate-schema" ./internal/schema
(cd "$check_dir" && ./generate-schema)
cmp adapter_config_schema.json "$check_dir/adapter_config_schema.json"

./scripts/check-deps.sh
go vet -mod=readonly ./...
golangci-lint run
for target in linux/amd64 linux/arm64 windows/amd64 darwin/amd64 darwin/arm64; do
  GOOS=${target%/*} GOARCH=${target#*/} CGO_ENABLED=0 go build -mod=readonly ./...
done
alonabot check .
./scripts/test.sh
alonabot test .
