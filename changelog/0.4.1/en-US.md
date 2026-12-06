# alonabot-adapter-onebot11 0.4.1 - Unreleased

### Changed

- Adopt the categorized SDK, generic Adapter Registry, and standard format senders. Platform actions and extension events use typed definitions, and the adapter registers the reverse WebSocket route through the SDK RegisterHTTP interface ([Core #384](https://github.com/AlonaBot/AlonaBot/pull/384)).
- This version uses protocol major version 2 and requires upgrading Core to v0.6.0-dev.0. Coordinate updates for Core and component combinations still using protocol 1. The Protobuf package remains `v1`, payload schemas remain at version 1, and Dependabot continues checking for SDK updates.

### Fixed

- Preserve cancellation matching and the complete redacted error when a forward WebSocket handshake is canceled. Deduplicate message IDs in first-seen order in send summaries while retaining platform values in every physical receipt.
