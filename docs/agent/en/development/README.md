# Development

[简体中文](../../zh-CN/development/README.md)

## First check from a clean checkout

Use the Go version in `go.mod` and run these commands from the repository root. Download all locked module dependencies first. Race tests require CGO enabled and a working C compiler.

```sh
go mod download
./scripts/test.sh
```

No OneBot platform, account credentials, or AlonaBot CLI is required. A passing run prints `ok` for the `integration` package and exits with status 0. `./scripts/setup.sh` checks the Go toolchain and cached dependencies offline; it does not replace the initial download.

## Tools for the full check

The full local check requires an `alonabot` built from the SDK pinned in `go.mod` on PATH and golangci-lint v2.15.0, matching CI. Build the CLI with:

```fish
env GOTOOLCHAIN=(go env GOVERSION) go -C (go list -m -f '{{.Dir}}' github.com/AlonaBot/AlonaBot) install ./cmd/alonabot
```

Keep the Go bin directory on PATH. For cross-repository development, a local `go.work` may select the corresponding Core checkout; verify releases using the locked SDK.

## Local scripts

| Command | Purpose |
| --- | --- |
| `./scripts/setup.sh` | Check the local toolchain without installing hooks by default. |
| `./scripts/start.sh <config-directory>` | Check, build, then start in the directory containing `bot.json`. |
| `./scripts/build.sh` | Build `bin/alonabot-adapter-onebot11` (`.exe` on Windows). |
| `./scripts/test.sh` | Run Go tests with race detection. |
| `./scripts/check.sh` | Run local checks, including import boundaries, tests, and component CLI checks. |
| `./scripts/check-deps.sh` | Check direct production imports under the current Go build configuration. |
| `./scripts/clean.sh` | Remove the build and packaging outputs owned by these scripts. |

See [Releases](../releasing.md) for packaging.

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

For reverse WebSocket, set `config.mode` to `reverse` and supply `config.self_id` and `config.access_token`. Point the OneBot implementation at `ws://127.0.0.1:8090/ws/mybot`, adjusting the address and instance ID to match your configuration. Use the platform credentials and headers from the [reverse connection instructions](../../../../README.md#configuration).

When supplying a reverse WebSocket account in Go with `adapter.NewBot(onebot11.New()).Instance(...)`, call `.Listen(address, apiToken)` before `.Run()` so the platform has an address to connect to. With `.Start(ctx)`, mount `bot.Handler(apiToken)` on the host HTTP server.

`onebot11.New()` supplies the embedded manifest, account Schema, translations, and assets to the SDK. `alonabot pack` generates its own component entry point and gives CLI-injected project resources priority.

## Verify a change

With pre-commit and golangci-lint available, run `./scripts/setup.sh --hooks` to opt in to pre-commit and commit-message checks. An existing custom `core.hooksPath` or unrelated hook is reported and not overwritten. See the [pre-commit configuration](../../../../.pre-commit-config.yaml) for the staged checks. If a hook modifies staged Go files, review and restage the changes. Run `./scripts/check.sh` for the full local checks.

Select checks by the affected behavior. CI runs the following Go checks for Go, dependency, `internal/outbound/declarations/*.json`, `action/i18n/*.json`, and CI gate changes; component resources and checking workflows also trigger both CLI gates. Run `alonabot check .` to check the component, then `alonabot test .` to verify offline Session registration without a live OneBot platform. CI reuses the same CLI built from the SDK locked in `go.mod`.

```fish
gofmt -l (git ls-files '*.go')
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

The SDK derives platform capabilities from instance methods, format policies, and outbound extensions. Edit format policies in `internal/outbound/declarations/formats.json`, combination rules in `internal/outbound/declarations/combinations.json`, and extension descriptions and examples in `segment/definition.go`.

`internal/outbound/formats.go` registers media sources and quote policies with the generic Registry. The SDK derives format support from the instance's standard Sender methods and reuses standard schemas/examples. `internal/outbound/declarations.go` keeps extension type bindings. Event registration and field projection live in `internal/inbound/extension_fields.go`, which derives its rules from the `json` and `onebot` tags in `event/event.go`. `action/action.go` declares action names, parameter and result types, and scopes. `internal/outbound/action/register.go` binds target policies and execution. Poke routing lives in `internal/outbound/action/poke.go`; the handler for `onebot11.add_reaction` lives in `internal/outbound/action/reaction.go`. Preflight lives in `internal/outbound/check.go`, and forward assembly in `internal/outbound/forward_send.go`; check those behavior owners when changing descriptions.

Each `Registry()` call parses resources again and creates an independent registry. `Freeze()` on an `adapter.Bind` binding freezes the description and dispatch for a Session. In `RegisterHTTP(web.Registrar)`, the Adapter registers the reverse WebSocket route with `routes.HTTP(method, path).Auth(web.AuthPlatformToken).Handle(handler)`. A fixed-resource parse failure panics with the resource path and wraps the original error with `%w`. Keep examples structured in JSON while preserving the payload meaning of protocol strings such as `Raw.data`.

Before migrating declarations, capture the complete Descriptor or a real Session's REGISTER locally. SDK extensions, events, and actions contain private fields that plain `json.Marshal` would omit. Use a local reflection check or real REGISTER to compare names, versions, status, schemas, descriptions, examples, sources, limits, and order; compare HTTP route metadata only. Mutating one returned declaration must leave a later result equal to the fixed baseline. Keep new verification in ignored `*_local_test.go` files or `tmp/test/`, then run the gates above and `alonabot test .` for real offline Session registration. A declaration JSON change alone triggers Go and component checks in CI; ordinary documentation keeps its existing checks.

`ButtonsText` copy lives in `action/i18n/en-US.json` (English source) and `action/i18n/zh-CN.json` (Chinese translation). Core's `contracts/i18n.Parse` validates keys and placeholders, then `Format` formats the text. This pure helper retains its default Chinese output independently of a component Session; preserve punctuation, URL parentheses, and row/column whitespace when editing resources. A resource change alone also triggers Go and component checks.

## Directory layout

- `onebot11.go` exposes `New()` and embeds resources. `cmd/alonabot-adapter-onebot11/` starts the standalone process. `plugin.yaml` declares component identity and packaging.
- `action/`, `event/`, `perm/` and `segment/` expose declarations independent of internal packages. `integration/` exercises the public entry with `onebottest/`. Production code never imports the simulator.
- `internal/instance/` registers the adapter and owns configuration, connection lifecycle, queues, permissions and history cursors. It may import all four other layers.
- `internal/inbound/` converts reports and history records. `forward/` reads forwarded nodes through an instance callback. Its only internal dependency is `protocol`.
- `internal/outbound/` owns format declarations, preflight, send plans, media preparation and receipts. Its `action/` package registers actions, checks targets and executes calls. Outbound may import `client` and `protocol`.
- `internal/client/` handles handshakes, authentication, redaction, requests, replies and downloads. Its only internal dependency is `protocol`. `internal/protocol/` defines wire structures and codecs independently of other internal packages.

Subpackages follow their layer’s rules. `inbound` and `protocol` avoid direct HTTP and WebSocket imports. Run `./scripts/check-deps.sh` to check direct production imports. See [architecture](../architecture/README.md) for state ownership and receipts.

[Core development](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/development/README.md) · [Component developer docs](https://alonabot.github.io/en/docs/tutorial/project)

Local checks have covered typed handlers for complete notices/requests, reverse authentication and account rechecks through Core HTTP, SDK media URL/shared-path lease cleanup, and slow-fetch cancellation. Simulator checks and real-platform acceptance provide separate evidence. See the [recorded SnowLuma issue](../../../guide/en/deployment.md#known-platform-issue).

For cross-repository rich-message development, keep a dedicated `tmp/go.work` in the ignored directory, listing only this repository and its Core checkout, and set `GOWORK` explicitly. Set `GOWORK=off` when validating the remote SDK pinned in `go.mod`. `alonabot test .` uses a real offline Session to validate extension purpose/example/schema registration. `TestRichMessageDelivery` drives the public adapter and `onebottest` to verify bot-authored/message-reference nodes and raw extension delivery.

The current CLI development build uses `-modfile`, which conflicts with workspace mode. To validate against a local Core candidate, copy a source snapshot under `tmp/`, add a local SDK `replace` only to that snapshot’s `go.mod`, and run `alonabot test` or `alonabot run` with `GOWORK=off`. Keep absolute paths and the snapshot in the ignored directory.
