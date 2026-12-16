# OneBot 11 adapter architecture

[简体中文](../../zh-CN/architecture/README.md)

Start at the [maintainer guide](../README.md#find-your-task) for source and verification entry points. See [usage](../../../guide/en/usage.md) and [development](../development/README.md) for configuration and commands.

## Modules, state, and SDK boundary

| Module | Responsibilities and state |
| --- | --- |
| [Public entry](../../../../onebot11.go) | `New()` exposes the generic SDK Adapter and embeds component resources; `AdapterID` and `Instance` keep their public names. No OneBot protocol handling. |
| [Instance orchestration](../../../../internal/) | Parses configuration, dials or accepts connections, handles reconnects and routes WebSocket frames. The Adapter owns the reverse instance table, each instance owns account, connection, echo sequence, queues and cancellation, and each connection owns its pending requests and account verification result. |
| [actions](../../../../internal/actions/) | [register.go](../../../../internal/actions/register.go) declares SDK actions, binding ordinary actions directly to shared [dispatch](../../../../internal/dispatch/) policies and platform calls. Poke keeps its platform routing in a separate package; reaction uses a single verified connection supplied by the instance. |
| [protocol](../../../../internal/protocol/) | Shared message, target and error semantics; no connection or workflow state. |
| [inbound](../../../../internal/inbound/) | Normalizes reports, counts ignored events and maps group history into SDK records. The parent instance owns queues and delivery. |
| [outbound](../../../../internal/outbound/) | Validates chains, plans and executes sends, records receipts. The parent owns media storage and authorized retrieval. |
| [nodes](../../../../internal/nodes/) | Reads forwarded nodes and references, detects cycles on the current recursion path, and preserves readable results on partial failure. |
| [transport](../../../../internal/transport/) | Writes requests, matches echo replies and terminates pending requests when the connection fails. |
| [client](../../../../client/), [event](../../../../event/), [segment](../../../../segment/), [perm](../../../../perm/) | Public actions, events, segments and permissions. No connection or lifecycle ownership. |
| [Command](../../../../cmd/alonabot-adapter-onebot11/), [simulator](../../../../onebottest/), [integration tests](../../../../integration/) | Run through the public SDK entry, emulate the platform and verify public behavior. The [configuration schema](../../../../adapter_config_schema.json) is maintained directly and embedded by the public entry. |

The SDK supplies runtime interfaces, standard messages, actions and registry. The adapter reports through `adapter.Core`, not Core internals. Reverse WebSocket uses the SDK HTTP registrar and platform-token authentication; the adapter also verifies the platform account. Forward and reverse are connection modes of one adapter.

## Dependency rules

Arrows describe static Go imports, not runtime data flow.

- Command → root package → implementation. The root alias, constant and delegation preserve the public entry; review method sets, resource binding and generic types when changing them.
- Implementation → public platform contracts, not the reverse. Public packages do not orchestrate platform I/O.
- Parent orchestration → `actions`, `inbound`, `outbound`, `transport`, `protocol`, `nodes`. Each subtree can import its own subtree, shared `protocol` and public contracts, not the parent or other internal peers. `actions` may also import `dispatch`. Only `transport` imports WebSocket within those subtrees; the parent still handles dialing, handshakes and reads. The parent supplies node lookup to `outbound` by callback.
- Integration tests use public entry points and the simulator. Production packages outside the simulator do not import it.

`./scripts/check-deps.sh` checks direct production imports in the active Go build configuration. It excludes `*_test.go`, does not cover every platform or tag, and cannot enforce state ownership or compatibility. Follow [contributing](../../../../CONTRIBUTING.md) before adding dependencies.

## How a group message reaches the host

The forward read loop starts before account verification so it can match the login echo. The loop handles echo per connection and puts reports into a bounded queue tagged with their source. Delivery waits for the account check; reports from a verified connection can drain after disconnection, but reports from failed verification are skipped. The inbound normalizer validates and enriches the report with group name, mentions and quotes. The adapter waits for each `Core.Deliver` response before processing the next event; `accepted=false` does not trigger replay.

Filter diagnostics by `adapter_instance_id`. Initial forward login errors return before reconnection starts; in reverse mode check the route, token and account. A full queue logs `dropped` for newly dropped reports without blocking echo reads. Malformed reports are skipped with a warning, but unsupported string-form messages terminate reception with `FailedPrecondition`. The same code from the host also stops reception; other delivery errors are logged and processing continues. Use `TestReceiveLifecycle` for simulator evidence and verify live compatibility separately. Do not log message bodies or credentials.

## Outbound receipts

A definite platform rejection differs from an unconfirmed outcome after a write. Do not resend automatically on an unconfirmed result. Receipts track physical actions and original segment indexes. An accepted action stays recorded even when its message ID is missing or cleanup fails. The first failure stops later sends and preserves confirmed results and unattempted items.

## Group history and pagination

The [instance entry](../../../../internal/history.go) implements SDK `adapter.HistoryReader` for group chat without probing the action. [History conversion](../../../../internal/inbound/history.go) calls `get_group_msg_history` through a verified connection, independently of live delivery.

- Session selects the instance and group; the token holds only a positive `message_seq`, not account/group identity or authorization. Reuse it within the same session. Explicit conflicting group, chat type or account fields are rejected; absence of these optional fields is not a mismatch. Sender identity relative to the account determines message direction.
- The smallest valid same-session sequence before time filtering advances pagination toward older records. A short or empty page does not prove completion; `is_end=true` or `has_more=false` does. The time filter `[Since, Until)` does not replace the cursor.
- Distinguish a platform action failure, missing `messages`, and conversion or cursor progress failures. The latter can return usable records alongside `Unavailable`. Do not report those records as complete coverage. See [TestGroupHistoryPagination](../../../../integration/history_test.go).

## Extension event projection

[Public event types](../../../../event/event.go) and [projection](../../../../internal/inbound/extension_fields.go) share a definition table for registration and payload mapping. Typed projection rules are compiled in field declaration order at initialization and then read-only; generic notice/request bypasses them.

Projection includes exported fields with explicit `json` names, skips `json:"-"`, and does not make input fields optional through JSON options. `onebot:"account"` preserves precision through `json.Number` and emits a string; `UploadedFile` keeps only declared file fields; others retain raw values. Missing and invalid fields report the first error in declaration order. Before changing names, order, types or tags, review [compatibility](../standards/README.md#versioning-and-compatibility), verify offline registration and run affected delivery tests.
