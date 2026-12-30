# 0.7.1 - 2026-12-30

## Added

- Read recent private messages or page back from a specific message. You can also remove your own emoji reactions, list who reacted to a group message, and decode reaction changes. ([#74](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/74))
- Move and rename group files, look up group honors and muted members, manage highlighted messages and group announcements, and decode changes to group nicknames and highlighted messages. ([#75](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/75))

## Fixed

- Single-message lookups now verify the message ID and conversation. Group history no longer returns unverified messages when a query or conversation check fails. ([#78](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/78))

## Compatibility notes

- On NapCat, a single-message lookup fails if `get_msg` omits the recipient of a private message sent by the bot. To page back, use a verifiable message from the other participant. If the entire page consists of such outgoing messages, you cannot page back from it. ([#74](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/74), [#78](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/78))
