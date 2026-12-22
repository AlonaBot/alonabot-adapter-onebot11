# OneBot 11 adapter architecture

[简体中文](../../zh-CN/architecture/README.md)

Start at the [maintainer guide](../README.md#find-your-task) for source and verification entry points. See [usage](../../../guide/en/usage.md) and [development](../development/README.md) for configuration and commands.

## Modules, state, and SDK boundary

| Module | Responsibilities and state |
| --- | --- |
| [Public entry](../../../../onebot11.go) | `New()` exposes the generic SDK Adapter and embeds component resources; `AdapterID` and `Instance` keep their public names. No OneBot protocol handling. |
| [Instance orchestration](../../../../internal/instance/) | Parses configuration, dials or accepts connections, handles reconnects and routes WebSocket frames. The Adapter owns the reverse instance table, each instance owns account, connection, echo sequence, queues and cancellation, and each connection owns its pending requests and account verification result. |
| [outbound/action](../../../../internal/outbound/action/) | Registers actions, validates trusted targets and calls the platform. Poke selects an endpoint by chat type. Reactions stay on one verified connection. |
| [protocol](../../../../internal/protocol/) | Shared message, target and error semantics; no connection or workflow state. |
| [inbound](../../../../internal/inbound/) | Normalizes reports and maps group history into SDK records. The instance owns ignored-event counts, queues and delivery. |
| [outbound](../../../../internal/outbound/) | Validates chains, plans and executes sends, records receipts. It also handles format policies, media staging and authorized retrieval. |
| [forward](../../../../internal/inbound/forward/) | Reads forwarded nodes and references, detects cycles on the current recursion path, and preserves readable results on partial failure. |
| [client](../../../../internal/client/) | Handles handshakes, authentication, redaction and downloads. Writes requests, matches echo replies and terminates pending requests when the connection fails. |
| [action](../../../../action/), [event](../../../../event/), [segment](../../../../segment/), [perm](../../../../perm/) | Public actions, events, segments and permissions. No connection or lifecycle ownership. |
| [Command](../../../../cmd/alonabot-adapter-onebot11/), [simulator](../../../../onebottest/), [integration tests](../../../../integration/) | Run through the public SDK entry, emulate the platform and verify public behavior. The [configuration schema](../../../../adapter_config_schema.json) is maintained directly and embedded by the public entry. |

The SDK supplies runtime interfaces, standard messages, actions and registry. The adapter reports through `adapter.Core`, not Core internals. Reverse WebSocket uses the SDK HTTP registrar and platform-token authentication; the adapter also verifies the platform account. Forward and reverse are connection modes of one adapter.

## Dependency rules

The command reaches `internal/instance` through the root package. The instance supplies a verified platform call to `inbound/forward` and a `ReadNodes` callback to `outbound`, keeping outbound independent of inbound. Public declarations remain independent of the implementation. See [Directory layout](../development/README.md#directory-layout) for allowed imports.

`./scripts/check-deps.sh` checks direct production imports in the active build configuration. Review state ownership, public method sets and SDK contracts in code and through public entry tests.

## How a group message reaches the host

The forward read loop starts before account verification so it can match the login echo. The loop handles echo per connection and puts reports into a bounded queue tagged with their source. Delivery waits for the account check; reports from a verified connection can drain after disconnection, but reports from failed verification are skipped. The instance verifies the account, uses `inbound.Post` for conversion and supplies group names, mentions and quote details. The adapter waits for each `Core.Emit` response before processing the next event; `accepted=false` does not trigger replay.

Filter diagnostics by `adapter_instance_id`. Initial forward login errors return before reconnection starts; in reverse mode check the route, token and account. A full queue logs `dropped` for newly dropped reports without blocking echo reads. Malformed reports are skipped with a warning, but unsupported string-form messages terminate reception with `FailedPrecondition`. The same code from the host also stops reception; other delivery errors are logged and processing continues. Use `TestReceiveLifecycle` for simulator evidence and verify live compatibility separately. Do not log message bodies or credentials.

## Outbound receipts

A definite platform rejection differs from an unconfirmed outcome after a write. Do not resend automatically on an unconfirmed result. Receipts track physical actions and original segment indexes. An accepted action stays recorded even when its message ID is missing or cleanup fails. The first failure stops later sends and preserves confirmed results and unattempted items.

## Group history and pagination

The [instance entry](../../../../internal/instance/history.go) implements SDK `adapter.HistoryReader` for group chat without probing the action. The instance calls `get_group_msg_history` through a verified connection and handles pagination. [History conversion](../../../../internal/inbound/history.go) maps each message to an archive record.

- Session selects the instance and group; the token holds only a positive `message_seq`, not account/group identity or authorization. Reuse it within the same session. Explicit conflicting group, chat type or account fields are rejected; absence of these optional fields is not a mismatch. Sender identity relative to the account determines message direction.
- The smallest valid same-session sequence before time filtering advances pagination toward older records. A short or empty page does not prove completion; `is_end=true` or `has_more=false` does. The time filter `[Since, Until)` does not replace the cursor.
- Distinguish a platform action failure, missing `messages`, and conversion or cursor progress failures. The latter can return usable records alongside `Unavailable`. Do not report those records as complete coverage. See [TestGroupHistoryPagination](../../../../integration/history_test.go).

## Extension event projection

[Public event types](../../../../event/event.go) and [projection](../../../../internal/inbound/extension_fields.go) share a definition table for registration and payload mapping. Typed projection rules are compiled in field declaration order at initialization and then read-only; generic notice/request bypasses them.

Projection includes exported fields with explicit `json` names, skips `json:"-"`, and does not make input fields optional through JSON options. `onebot:"account"` preserves precision through `json.Number` and emits a string; `UploadedFile` keeps only declared file fields; others retain raw values. Missing and invalid fields report the first error in declaration order. Before changing names, order, types or tags, review [compatibility](../standards/README.md#versioning-and-compatibility), verify offline registration and run affected delivery tests.
