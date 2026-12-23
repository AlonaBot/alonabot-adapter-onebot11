# alonabot-adapter-onebot11 0.5.0 - 2026-12-09

### Added

- The adapter can run without Core: `go run ./cmd/alonabot-adapter-onebot11` reads `bot.json` from the working directory, starts one account, prints received events to standard output, and can send messages over HTTP. Go programs can also embed it with `embedded.New().Adapter(onebot11.New())`. Call `Listen` when a reverse WebSocket account is configured in code. ([#30](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/30))
- When built with Core 0.6.0, adapter logs are attributed to the matching call and can be viewed per call in management clients. ([#31](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/31), [Core #431](https://github.com/AlonaBot/AlonaBot/pull/431))

### Changed

- **Requires Core v0.6.0**: this version uses component protocol 2.0 and must be upgraded together with Core. ([#29](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/29))
- Sessions start with the instance name, such as `qq1:group:9`, and message handles look like `qq1:group:9/42`. Core migrates the session records it stores on upgrade; convert sessions and handles saved by plugins or scripts as described in [Sessions and message handles](../../docs/guide/en/usage.md#sessions-and-message-handles). ([#29](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/29))
- Removed the `*Definition` variables that duplicated events in the `event` package; for example, replace `event.PokeDefinition` with `event.Poke`. ([#29](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/29))
- Plugins read quotes with `c.GetSegments[message.ReferenceSegment]()` and forwards with `c.GetSegments[message.ForwardSegment]()`; use `message.Text` for plain text. The existing text-entity restriction still applies. ([#29](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/29))

### Fixed

- A canceled forward WebSocket handshake returns a recognizable cancellation error and keeps the complete redacted cause. ([#29](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/29))
