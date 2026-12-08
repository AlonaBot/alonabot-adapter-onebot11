# alonabot-adapter-onebot11 0.4.1 - Unreleased

### Changed

- Adopt the categorized SDK, generic Adapter Registry, and standard format senders. Platform actions and extension events use typed definitions, and the adapter registers the reverse WebSocket route through the SDK RegisterHTTP interface ([Core #384](https://github.com/AlonaBot/AlonaBot/pull/384)).
- This version uses protocol major version 2 and requires Core v0.6.0. The Protobuf package remains `v1`, payload schemas remain at version 1, and Dependabot continues checking for SDK updates.
- Sessions start with the instance name, such as `qq1:group:9`, and message handles look like `qq1:group:9/42`. Core migrates session records in its state database on upgrade. For saved sessions and handles in plugins or scripts, follow [Sessions and message handles](../../docs/usage.md#sessions-and-message-handles).
- Removed the duplicate `*Definition` variables from the `event` package. Replace `event.PokeDefinition` with `event.Poke`, and the other events likewise.
- Plugins now read quotes with `c.GetSegments[message.ReferenceSegment]()` and forwards with `c.GetSegments[message.ForwardSegment]()`. Use `message.Text` for plain text. The existing text-entity restriction still applies.

### Fixed

- Preserve cancellation matching and the complete redacted error when a forward WebSocket handshake is canceled. Deduplicate message IDs in first-seen order in send summaries while retaining platform values in every physical receipt.
