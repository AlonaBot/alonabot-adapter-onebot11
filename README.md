<p align="center">
  English · <a href="README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <img src="assets/onebot.png" alt="OneBot logo" width="128">
</p>

<h1 align="center">AlonaBot OneBot 11 Adapter</h1>

<p align="center">Connect OneBot 11 implementations to AlonaBot over forward or reverse Universal WebSocket.</p>

<p align="center">
  <a href="https://github.com/AlonaBot/alonabot-adapter-onebot11/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/AlonaBot/alonabot-adapter-onebot11/ci.yml?branch=main&amp;label=CI" alt="CI status"></a>
  <a href="https://github.com/AlonaBot/alonabot-adapter-onebot11/releases/latest"><img src="https://img.shields.io/github/v/release/AlonaBot/alonabot-adapter-onebot11" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/AlonaBot/alonabot-adapter-onebot11" alt="MIT License"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/AlonaBot/alonabot-adapter-onebot11?branch=main" alt="Go version from go.mod"></a>
</p>

## Features

- **Two connection modes**: forward and reverse Universal WebSocket, with bot account verification on connection and automatic reconnection in forward mode.
- **Private and group chats**: send and receive text, images, videos, voice recordings, and files, with mentions, OneBot faces, and group-wide mentions.
- **Replies and forwarded messages**: send quoted replies, read original messages, and send, receive, and recursively expand forwarded message nodes.
- **Flexible media delivery**: deliver uploaded files through temporary Core media URLs or a shared directory, and read incoming media on demand.
- **Events and platform actions**: receive recalls, member joins and departures, and OneBot notices and requests; provide plugins with typed APIs for group management, approvals, and message queries.
- **Message preflight**: declare supported formats and combinations, check message chains before sending, and retain receipts and errors when a send partially succeeds.

## Installation

Use AlonaBot Core v0.6.0 or later and a running OneBot 11 implementation. Enable **Universal WebSocket** on the implementation and configure it to report messages in **array format**.

In the WebUI, open **Plugins → Store**, find **OneBot 11**, and install it with one click. Alternatively, run this on the machine hosting Core:

```fish
alonabot install alonabot-adapter-onebot11
```

To install directly from the official repository:

```fish
alonabot install --source AlonaBot/alonabot-adapter-onebot11 --yes
```

Then add a **OneBot11** account, choose a connection mode, and enter the settings below. The component ID is `alonabot-adapter-onebot11`; the platform ID is `onebot11`.

## Configuration

Configure these fields for each account instance. The table follows the [configuration schema](adapter_config_schema.json), which declares a default only for `mode`. The descriptions explain what happens when other fields are left empty.

| Field | Description | Default |
| --- | --- | --- |
| `mode` | `forward`: the adapter connects to the implementation; `reverse`: the implementation connects to Core | `forward` |
| `ws_url` | Required in forward mode: the implementation's `ws://` or `wss://` Universal WebSocket endpoint | Unset |
| `access_token` | Connection token matching the implementation; required in reverse mode, optional in forward mode; stored as a secret | Unset |
| `self_id` | Required in reverse mode: the bot account ID as a decimal string | Unset |
| `media_url_base` | Core media endpoint reachable by the implementation; uses Core's configuration when empty | Unset |
| `media_dir.local` | Shared directory path visible to the adapter; required when using a shared directory, which must already exist | Unset |
| `media_dir.remote` | Path to the same shared directory as seen by the implementation; uses `media_dir.local` when empty | Unset |

**Forward connection**: enter the implementation's endpoint and token in the account instance, for example:

```json
{
  "mode": "forward",
  "ws_url": "ws://127.0.0.1:3001",
  "access_token": "replace-with-your-implementation-token"
}
```

**Reverse connection**: enter the bot account ID and token, for example:

```json
{
  "mode": "reverse",
  "self_id": "123456789",
  "access_token": "replace-with-your-implementation-token"
}
```

Set the implementation's reverse WebSocket endpoint to `<Core base_url>/plugins/alonabot-adapter-onebot11/ws/<instance_id>`, using the actual instance ID. Include `Authorization: Bearer <access_token>`, `X-Self-ID: <self_id>`, and `X-Client-Role: Universal`. The token can also be passed as the `access_token` query parameter.

When `media_dir` is omitted, uploaded media is delivered through temporary Core URLs. For remote or container deployments, ensure the implementation can reach `media_url_base`. When using a shared directory, `local` and `remote` must map to the same directory, with read/write access for both processes. See the [usage and configuration guide](docs/usage.md) for more examples.

## Platform capabilities

Availability depends on the OneBot 11 implementation and account permissions. See [declarations](internal/onebot11/declarations/) for format and combination details.

| Capability | Support |
| --- | --- |
| Conversation types | Private and group chats; channels and threads are not yet supported |
| Incoming and outgoing messages | Plain text, images, videos, voice recordings, files, mentions, OneBot faces, and group-wide mentions |
| Media | HTTPS URLs, Core media references, incoming media reuse, and inline Base64; uploaded media uses temporary URLs or a shared directory |
| Quoted replies | One reference from the same conversation and instance, attached to the first ordinary message (including video or voice); replies on an initial file or forward operation, and replies inside forward nodes, are not yet supported |
| Forwarded messages | Mix authored nodes with existing messages from the same conversation and instance; supports recursive nodes, files within nodes, and original-message queries |
| Recall and editing | Message recall and recall events supported; editing is not yet supported |
| Markdown and rich text | Generic outgoing Markdown and rich text are not yet supported; incoming Markdown is parsed, and sending the `onebot11.markdown` extension depends on the implementation |
| Buttons and interaction callbacks | Not yet supported |
| Platform command menus | Not yet supported |
| Events and actions | Member joins and departures, notices, and requests; platform actions for group management, friend and group approvals, message queries, and file URL queries |

File uploads, extended message segments, and nested forwards vary by implementation. See [known platform issues](docs/usage.md#known-platform-issue).

## Development

[Documentation index](docs/README.md) · [First check from a clean checkout](docs/development.md#first-check-from-a-clean-checkout)

- [Run OneBot 11 directly with `bot.json`](docs/development.md#run-the-adapter-directly)
- [Development and checks](docs/development.md) · [Contribution guide](CONTRIBUTING.md)
- [Packaging and releases](docs/releasing.md)
- [AlonaBot documentation](https://alonabot.github.io/) · [Core repository](https://github.com/AlonaBot/AlonaBot) · [Core documentation index](https://github.com/AlonaBot/AlonaBot/blob/main/docs/README.md)

License: [MIT](LICENSE). The [OneBot logo](https://github.com/botuniverse/onebot/blob/d533f0fca3bd14781d4461776dba8d907d9de253/specs/assets/images/logo.png) is by OneBot Community and is used unchanged under the MIT License; its copyright notice is included in [LICENSE](LICENSE).
