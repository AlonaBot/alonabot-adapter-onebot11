#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
module=$(go list -mod=readonly -m)

# 只检查生产代码的直接导入，不读取 TestImports 或 XTestImports。
go list -mod=readonly -f '{{.ImportPath}}{{range .Imports}} {{.}}{{end}}' ./... |
  awk -v prefix="$module/" '
    {
      source = index($1, prefix) == 1 ? substr($1, length(prefix) + 1) : ""
      for (i = 2; i <= NF; i++) {
        if (index($i, prefix) != 1) continue
        target = substr($i, length(prefix) + 1)
        if ((source ~ /^(client|event|segment|perm)(\/|$)/ && target ~ /^internal(\/|$)/) ||
            (source !~ /^onebottest(\/|$)/ && target ~ /^onebottest(\/|$)/)) {
          printf "Forbidden dependency: %s imports %s\n", $1, $i > "/dev/stderr"
          failed = 1
        }
      }
    }
    END { exit failed }
  '
