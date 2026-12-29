# Development

[简体中文](../zh-CN/README.md)

## Find your task

| Change | Start here | Verify and update |
| --- | --- | --- |
| Connections, configuration, or identity | [Configuration parser](../../../internal/instance/config.go), [connection I/O](../../../internal/instance/connection.go), [lifecycle](../../../internal/instance/lifecycle.go), [reverse endpoint](../../../internal/instance/reverse.go) | Check the connection lifecycle and credential redaction. Update both languages of the [configuration guide](../../guide/en/configuration.md) and [reference](../../reference/en/configuration.md), and edit the checked-in schema directly. |
| Forwarded nodes | The instance’s SDK `ReadNodes` entry and [forward](../../../internal/inbound/forward/) | Cycles block only the current branch; siblings can repeat references. Verify readable results survive partial failures. |
| Group history | [Group history action](../../architecture/en/README.md#group-history-action) | Check the first page, a negative starting ID and missing-action errors. |
| Extension event fields or tags | [Payload projection](../../architecture/en/README.md#extension-event-projection) | Check typed and generic payloads and error order. Run `alonabot test .` for registration and event delivery tests for projection behavior. |
| Standard messages, extensions, or actions | [Platform declarations](#maintain-platform-declarations) | Verify offline SDK registration and the affected public behavior. Update both languages of the [usage guide](../../guide/en/usage.md) if the public contract changes. |
| Package imports, state, or entry points | [Dependency rules](../../architecture/en/README.md#dependency-rules) | Run the [checks](#verify-a-change); update architecture notes for boundaries, failure behavior or source locations that changed. |
| Packaging or tooling | [Releases](releasing.md) | Check the version pinned in `go.mod`, the component checks and actual artifacts. Update the development guide when commands change. |

## First check from a clean checkout

Use the Go version in `go.mod` and run these commands from the repository root. Download all locked module dependencies first. Race tests require CGO enabled and a working C compiler.

```fish
go mod download
env CGO_ENABLED=1 go test -race ./...
```

No OneBot platform, account credentials, or AlonaBot CLI is required.

## Tools for the full check

The full local check requires an `alonabot` built from the SDK pinned in `go.mod` on PATH and golangci-lint v2.15.0, matching CI. Build the CLI with:

```fish
env GOTOOLCHAIN=(go env GOVERSION) go -C (go list -m -f '{{.Dir}}' github.com/AlonaBot/AlonaBot) install ./cmd/alonabot
```

Keep the Go bin directory on PATH. For cross-repository development, a local `go.work` may select the corresponding Core checkout; verify releases using the locked SDK.

See [Releases](releasing.md) for packaging.

## Run the adapter directly

Create `bot.json` in the working directory. This example connects to a forward Universal WebSocket and provides a local HTTP API:

```json
{
  "instance": "mybot",
  "config": {
    "mode": "forward",
    "ws_url": "ws://127.0.0.1:3001",
    "access_token": "<OneBot platform token>"
  },
  "listen": "127.0.0.1:8090",
  "token": "<bot HTTP API token>"
}
```

```fish
go run ./cmd/alonabot-adapter-onebot11
```

To run a compiled executable, use `go build -o bin/alonabot-adapter-onebot11 ./cmd/alonabot-adapter-onebot11`, then run it from the directory containing `bot.json`. Received events are printed to standard output. Press Ctrl+C to stop. Send text with `POST /send`, the header `Authorization: Bearer <bot HTTP API token>`, and a JSON body such as `{"to":"mybot:private:123456","text":"Hello"}`.

For reverse WebSocket, set `config.mode` to `reverse` and supply `config.self_id` and `config.access_token`. Point the OneBot implementation at `ws://127.0.0.1:8090/ws/mybot`, adjusting the address and instance ID to match your configuration. Use the platform credentials and headers from the [reverse connection instructions](../../../README.md#configuration).

When supplying a reverse WebSocket account in Go with `adapter.NewBot(onebot11.New()).Instance(...)`, call `.Listen(address, apiToken)` before `.Run()` so the platform has an address to connect to. With `.Start(ctx)`, mount `bot.Handler(apiToken)` on the host HTTP server.

`onebot11.New()` supplies the embedded manifest, account Schema, translations, and assets to the SDK. `alonabot pack` generates its own component entry point and gives CLI-injected project resources priority.

## Verify a change

Choose hooks as described in [Contributing](../../../CONTRIBUTING.md#commit-hooks). If a hook modifies staged Go files, review and restage the changes.

Select checks by the affected behavior. CI runs the following Go checks for Go, dependency, `action/i18n/*.json`, and CI gate changes; component resources and checking workflows also trigger both CLI gates. Run `alonabot check .` to check the component, then `alonabot test .` to verify offline Session registration without a live OneBot platform. CI reuses the same CLI built from the SDK locked in `go.mod`. PR runs omit race detection and five-target builds. Release and manual runs enable race detection; release packaging builds the five targets.

```fish
gofmt -l (git ls-files '*.go')
go run github.com/AlonaBot/AlonaBot/scripts/commentcheck .
./scripts/check-deps.sh
go vet ./...
golangci-lint run
go test -race ./...
for target in linux/amd64 linux/arm64 windows/amd64 darwin/amd64 darwin/arm64
    set -l parts (string split / $target)
    env GOOS=$parts[1] GOARCH=$parts[2] CGO_ENABLED=0 go build ./...
end
alonabot check .
alonabot test .
```

Edit `adapter_config_schema.json` directly; `alonabot check .` validates it with the pinned SDK.

For documentation and GitHub metadata, check the changed links, YAML and scripts, plus `git diff --check`. In CI, Repository compares the event base SHA with HEAD; docs-only changes skip Go checks. Record actual commands, platform, failures, and unrun checks in the PR.

## Maintain platform declarations

The SDK derives platform capabilities from instance methods, format policies, and outbound extensions. Register format policies in `Registry()` in `internal/instance/onebot11.go`. Edit combination rules in `internal/outbound/combinations.go` and extension descriptions and examples in `message/definition.go`.

`Registry()` registers the supported standard formats and media sources. The SDK derives format support from the instance's standard Sender methods and reuses standard schemas/examples. `internal/outbound/declarations.go` keeps extension type bindings. Event registration and field projection live in `internal/inbound/extension_fields.go`, which derives its rules from the `json` and `onebot` tags in `event/event.go`. `action/action.go` declares action names, parameter and result types, and scopes. `internal/outbound/action/register.go` binds target policies and execution. Poke routing lives in `internal/outbound/action/poke.go`; the handler for `onebot11.add_reaction` lives in `internal/outbound/action/reaction.go`. Preflight lives in `internal/outbound/check.go`, and forward assembly in `internal/outbound/forward_send.go`; check those behavior owners when changing descriptions.

Each `Registry()` call parses resources again and creates an independent registry. `Freeze()` on an `adapter.Bind` binding freezes the description and dispatch for a Session. In `RegisterHTTP(web.Registrar)`, the Adapter registers the reverse WebSocket route with `routes.HTTP(method, path).Permission(request.Check(a.checkReverse)).Handle(handler)`. A fixed-resource parse failure panics with the resource path and wraps the original error with `%w`. Keep examples structured in JSON while preserving the payload meaning of protocol strings such as `Raw.data`.

Before migrating declarations, capture the complete Descriptor or a real Session's REGISTER locally. SDK extensions, events, and actions contain private fields that plain `json.Marshal` would omit. Use a local reflection check or real REGISTER to compare names, versions, status, schemas, descriptions, examples, sources, limits, and order; compare HTTP route metadata only. Mutating one returned declaration must leave a later result equal to the fixed baseline. Keep new verification in ignored `*_local_test.go` files or `tmp/test/`, then run the gates above and `alonabot test .` for real offline Session registration.

Copy for `ButtonsText` and `GetGroupMessageHistoryDef` lives in `action/i18n/en-US.json` (English source) and `action/i18n/zh-CN.json` (Chinese translation). Core's `contracts/i18n.Parse` validates keys and placeholders, then `Format` formats the text. `ButtonsText` retains its default Chinese output independently of a component Session; preserve punctuation, URL parentheses, and row/column whitespace when editing resources. A resource change alone also triggers Go and component checks.

## Directory layout

- `adapter.go` exposes `New()` and embeds resources. `cmd/alonabot-adapter-onebot11/` starts the standalone process. `plugin.yaml` declares component identity and packaging.
- `action/`, `event/`, `perm/` and `message/` expose declarations independent of internal packages. Production code never imports the `onebottest/` simulator.
- `internal/instance/` registers the adapter and owns configuration, connection lifecycle, queues and permissions. It may import all four other layers.
- `internal/inbound/` converts reports. `forward/` reads forwarded nodes through an instance callback. Its only internal dependency is `protocol`.
- `internal/outbound/` owns format declarations, preflight, send plans, media preparation and receipts. Its `action/` package registers actions, checks targets and executes calls. Outbound may import `client` and `protocol`.
- `internal/client/` handles handshakes, authentication, redaction, requests, replies and downloads. Its only internal dependency is `protocol`. `internal/protocol/` defines wire structures and codecs independently of other internal packages.

Subpackages follow their layer’s rules. `inbound` and `protocol` avoid direct HTTP and WebSocket imports. Run `./scripts/check-deps.sh` to check direct production imports. See [architecture](../../architecture/en/README.md) for state ownership and receipts.

[Core development](https://github.com/AlonaBot/AlonaBot/blob/main/docs/development/README.md) · [Component developer docs](https://alonabot.github.io/en/docs/tutorial/project)

Local checks have covered typed handlers for complete notices/requests, reverse authentication and account rechecks through Core HTTP, SDK media URL/shared-path lease cleanup, and slow-fetch cancellation. Simulator checks and real-platform acceptance provide separate evidence. See the [recorded SnowLuma issue](../../guide/en/deployment.md#known-platform-issue).

For cross-repository rich-message development, keep a dedicated `tmp/go.work` in the ignored directory, listing only this repository and its Core checkout, and set `GOWORK` explicitly. Set `GOWORK=off` when validating the remote SDK pinned in `go.mod`. `alonabot test .` uses a real offline Session to validate extension purpose/example/schema registration.

The current CLI development build uses `-modfile`, which conflicts with workspace mode. To validate against a local Core candidate, copy a source snapshot under `tmp/`, add a local SDK `replace` only to that snapshot’s `go.mod`, and run `alonabot test` or `alonabot run` with `GOWORK=off`. Keep absolute paths and the snapshot in the ignored directory.
