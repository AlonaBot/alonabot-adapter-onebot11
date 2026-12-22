# OneBot 11 maintainer guide

[Simplified Chinese](../zh-CN/README.md)

Find the owning source and the checks for your change. Start with [contributing](../../../CONTRIBUTING.md) and [coding standards](standards/README.md); see [development](development/README.md) for local tooling.

## Find your task

| Change | Start here | Verify and update |
| --- | --- | --- |
| Connections, configuration, or identity | [Configuration parser](../../../internal/instance/config.go), [connection I/O](../../../internal/instance/connection.go), [lifecycle](../../../internal/instance/lifecycle.go), [reverse endpoint](../../../internal/instance/reverse.go) | Check lifecycle and credential-redaction tests. Update both languages of the [configuration guide](../../guide/en/configuration.md) and [reference](../../reference/en/configuration.md), and edit the checked-in schema directly. |
| Forwarded nodes | The instance’s SDK `ReadNodes` entry and [forward](../../../internal/inbound/forward/) | Cycles block only the current branch; siblings can repeat references. Verify readable results survive partial failures. |
| Group history | [SDK entry and pagination boundaries](architecture/README.md#group-history-and-pagination) | Run `go test ./integration -run '^TestGroupHistoryPagination$'`; verify account, session, cursor and partial-result behavior. |
| Extension event fields or tags | [Payload projection](architecture/README.md#extension-event-projection) | Check typed and generic payloads and error order. Run `alonabot test .` for registration and event delivery tests for projection behavior. |
| Standard messages, extensions, or actions | [Platform declarations](development/README.md#maintain-platform-declarations) | Verify offline SDK registration and the affected public behavior. Update both languages of the [usage guide](../../guide/en/usage.md) if the public contract changes. |
| Package imports, state, or entry points | [Dependency rules](architecture/README.md#dependency-rules) | Run the [checks](development/README.md#verify-a-change); update architecture notes for boundaries, failure behavior or source locations that changed. |
| Packaging or tooling | [Releases](releasing.md) | Check the version pinned in `go.mod`, the component checks and actual artifacts. Update the development guide when commands change. |
