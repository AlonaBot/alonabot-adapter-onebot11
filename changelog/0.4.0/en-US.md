# alonabot-adapter-onebot11 0.4.0 - 2026-11-30

### Added

- Declare standard formats, media sources, and composition rules; existing OneBot extensions provide purposes and payload examples for on-demand Agent discovery. ([#21](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/21))
- Add readonly preflight that reuses the sending plan and reports concrete limits for Markdown, buttons, text entities, file captions, and quote combinations before delivery. ([#21](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/21))

### Changed

- Align the SDK with the Core v0.5.0 release; this adapter version requires Core v0.5.0 or later. ([Core #370](https://github.com/AlonaBot/AlonaBot/pull/370))

### Fixed

- Verify original message IDs and group/private ownership before reading contents, report missing ownership fields, and retain valid nodes while continuing after partial failures. ([#21](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/21))
- Enable delivery of complete `onebot11.segment` envelopes, preserving data fields and integer precision; forwards retain mixed bot-authored and same-session message-reference nodes. ([#21](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/21))
