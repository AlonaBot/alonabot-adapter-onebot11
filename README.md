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

## Install

Requires AlonaBot Core with component protocol 3.0 and a running OneBot 11 implementation. In WebUI, choose **Plugins → Store → OneBot 11**, or run this on the machine hosting Core:

```sh
alonabot plugin install alonabot-adapter-onebot11
```

Follow the [quickstart](docs/guide/en/quickstart.md) to enable Universal WebSocket, add the account, and verify the first connection. Component ID: `alonabot-adapter-onebot11`; platform ID: `onebot11`.

## Configuration

See the [instance configuration guide](docs/guide/en/configuration.md) for forward and reverse WebSocket settings, or the [configuration reference](docs/reference/en/configuration.md) for fields and defaults.

## Platform capabilities

- Forward and reverse WebSocket connections with account verification; forward mode reconnects automatically. The account shows **Reconnecting** with the reason until the implementation is connected.
- Private and group messaging, including media, quoted replies, and nested forwards. Uploaded media can use temporary Core URLs or a shared directory.
- Message preflight and partial send receipts, plus typed event and action APIs for plugins.

See the [platform capabilities](docs/guide/en/usage.md) for implementation-dependent features and unsupported operations.

## Documentation

[Message constructors](message/) · [User guides](docs/guide/en/usage.md) · [Development](docs/development/en/README.md) · [All documentation](docs/README.md)

License: [MIT](LICENSE). The [OneBot logo](https://github.com/botuniverse/onebot/blob/d533f0fca3bd14781d4461776dba8d907d9de253/specs/assets/images/logo.png) is by OneBot Community and is used unchanged under the MIT License; its copyright notice is included in [LICENSE](LICENSE).
