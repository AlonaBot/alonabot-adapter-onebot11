# 0.6.0 - 2026-12-26

## Added

- Reactions can be added to messages with `onebot11.add_reaction`. SnowLuma supports this only in groups. ([#41](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/41))
- Group message history can be read with the `get_group_msg_history` action. The Agent can use it by default; set it to confirm or deny in the profile if you do not want this. ([#54](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/54))
- Accounts show their reconnecting state and the reason while disconnected. Reverse connections show Reconnecting until the implementation connects. ([#47](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/47))
- QQ voice messages are provided as MP3, so models with audio support and common programs can read them directly. If the implementation cannot convert them, the original format is provided. ([#57](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/57))

## Changed

- **Requires Core v0.7.0**: this release uses component protocol 3.0 and must be upgraded together with Core and the other components. Back up your data first. Older Core versions cannot load this package, and Core v0.7.0 cannot load older packages. ([#42](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/42), [#53](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/53))
- The public package `client` is renamed to `action` and `segment` to `message`, and constructors take their arguments directly, for example `message.Face("14")`. Notices and requests without a chat are received through `OnAccount`. Go plugins using these packages need changes. Settings and data are unchanged. ([#42](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/42), [#44](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/44), [#51](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/51))
- Built with Go 1.27.5, which includes upstream security fixes in the standard library.
- Reduced the component icon size (from 1024×1024 / 89 KB to 256×256 / 14 KB) so the WebUI component list loads faster. ([#59](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/59))

## Fixed

- Large images reported as Base64 no longer crash the adapter, and images, voice, video, and files sent this way can be read. ([#49](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/49))
- Store stickers reported as `mface` are received as images, so the bot can see them. ([#55](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/55))
- When one part of a message is malformed, the rest is still delivered instead of dropping the whole message. ([#50](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/50))
- Attachments are no longer cut short when the server returns them in parts. ([#52](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/52))
- Messages are delivered in order even when looking up group names, nicknames, or quoted senders is slow. ([#36](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/36))
- `ws_url` and `self_id` are marked as required according to the connection mode, so they are not missed when adding an account. ([#46](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/46))
- Platform action parameters now expose complete descriptions to models, making their formats, sources, and meanings visible when calling tools. ([#58](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/58))
