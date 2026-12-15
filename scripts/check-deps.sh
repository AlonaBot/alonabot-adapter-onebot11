#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
module=$(go list -mod=readonly -m)

# 只检查生产代码的直接导入，不读取 TestImports 或 XTestImports。
go list -mod=readonly -f '{{.ImportPath}}{{range .Imports}} {{.}}{{end}}' ./... |
  awk -v prefix="$module/" '
    function layer(path, parts) {
      split(path, parts, "/")
      if (parts[1] == "internal") return parts[2]
      return ""
    }
    {
      source = index($1, prefix) == 1 ? substr($1, length(prefix) + 1) : ""
      domain = layer(source)
      for (i = 2; i <= NF; i++) {
        target = index($i, prefix) == 1 ? substr($i, length(prefix) + 1) : ""
        forbidden = 0
        if (domain ~ /^(protocol|inbound|outbound|transport|nodes|actions|dispatch)$/) {
          dependency = layer(target)
          actionDispatch = (domain == "actions" && dependency == "dispatch")
          forbidden = (target ~ /^internal(\/|$)/ && dependency != domain && dependency != "protocol" && !actionDispatch) ||
                      (domain != "transport" && $i ~ /^github[.]com\/coder\/websocket(\/|$)/)
        }
        if (forbidden || (source ~ /^(client|event|segment|perm)(\/|$)/ && target ~ /^internal(\/|$)/) ||
            (source !~ /^onebottest(\/|$)/ && target ~ /^onebottest(\/|$)/)) {
          printf "Forbidden dependency: %s imports %s\n", $1, $i > "/dev/stderr"
          failed = 1
        }
      }
    }
    END { exit failed }
  '
