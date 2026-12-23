# AlonaBot coding standards

[简体中文](../../zh-CN/standards/README.md)

Follow the parts of the [Core engineering standards](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/README.md) that apply to the adapter, not Core implementation rules. See [contributing](../../../../CONTRIBUTING.md) for workflow and [development](../development/README.md) for commands.

## Style baseline

- Follow [Google Go Style Guide](https://google.github.io/styleguide/go/), including [Style Decisions](https://google.github.io/styleguide/go/decisions) and [Best Practices](https://google.github.io/styleguide/go/best-practices). Load go-google-style-guide/go-google-style-decisions/go-google-best-practices when available.
- Follow code-commenting: explain what names/structure cannot, and use step comments for stages. This document takes priority, chiefly requiring Simplified Chinese code comments.
- Write for engineers with basic Go: clarity before brevity, no clever tricks or abstractions for hypothetical needs.
- Use the Go version in go.mod and gofmt.

## Names

Use the Core [glossary](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/concepts/glossary.md) and [naming rules](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/naming.md). Keep generated protocol identifiers as defined; do not add aliases.

## Organize files by responsibility

Follow [code structure and boundary validation](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/code-structure.md): organize by responsibility and validate only at trust boundaries such as protocol, platform, and file inputs. Prefer the SDK, existing implementations, and the standard library. Propagate cancellation, preserve error chains with `%w`, and log at the handling boundary. Add no retry, fallback, or extra limit without contract or reproduction evidence.

## Default logger and explicit dependencies

Follow [logging and output](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/logging-output.md). Use the SDK-configured default `log/slog` without adding logger parameters, fields or context values. Use standalone English log messages that explain the operation, outcome, and reason for a failure or state change. Keep structured fields for filtering, and exclude message bodies, credentials and other protected data.

<a id="pre-release-compatibility"></a>

## Versioning and compatibility

Follow the [compatibility rules](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/compatibility.md) for released public entry points and behavior. Update internal callers together without speculative compatibility layers. Record cross-component impact and upgrade requirements in the changelog.

## Program output uses English

- Logs/errors/CLI/panics/test failures/protocol safe_message use English. Error strings start lowercase without periods; %w context states the operation, e.g. open SQLite: %w.
- End-user UI/bot text uses i18n dictionaries with English source and Simplified Chinese translations.
- Code comments and internal maintenance instructions use Simplified Chinese. User and developer guides provide English and Simplified Chinese content; short pages may carry both languages together.

## Comments

Follow the [package documentation and comments rules](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/comments.md). Write code comments in Simplified Chinese. Document all named functions, including unexported functions, under the Core rules. When editing an existing file, update comments in the touched code without cleaning up the rest of the repository. Doc comments start with the identifier and explain behavior and relevant inputs, outputs and errors; avoid definitions such as “X is…” or openings such as `用于`. Use numbered step comments for complex stages, explain composite fields, and leave obvious fields and operations uncommented.

## Test submission rules

- Commit integration tests in `integration/` that drive the real adapter through its public entry against the `onebottest/` mock. Cover the main path and failures that must be checked across boundaries. Default to one main-path integration test per PR; explain additional tests.
- Keep unit, boundary and temporary checks in ignored `*_local_test.go` files or `tmp/test/`. Record inputs, commands, platform and results in the PR. See Core’s [test standards](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/tests.md).

## Repository differences

- The Core-state-uses-GORM rule applies only to Core. Storage here goes through the SDK's managed SQLite or `sdk/kv`.
- Tuning parameters, protocol and SDK APIs are defined by Core; use them without aliases or copied constants.
- The public entry is `onebot11.go` and the implementation lives in `internal/`; keep public import paths. `action/`, `segment/`, `event/` and `perm/` are the public API; `onebottest/` is the mock OneBot endpoint.
- The SDK derives platform capabilities from instance methods, format policies, and outbound extensions. Maintain format policies and combination rules in multiline `internal/outbound/declarations/*.json`, loaded with `go:embed` and `encoding/json`. Reuse SDK `StandardFormats` for standard schemas and examples; keep payload type bindings, registration order, dynamic values, and behavioral validation in Go. Each `Registry()` call creates an independent registry; `Freeze()` on an `adapter.Bind` binding freezes the Session's description and dispatch. Corrupt fixed resources fail explicitly with the resource path and original error. Store examples as JSON objects while preserving protocol-required string payloads such as `Raw.data`.
- Edit `adapter_config_schema.json` directly and validate it with the pinned SDK’s `alonabot check .`.
- Commands are defined in [development](../development/README.md).
