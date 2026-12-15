# First message with OneBot 11

[Simplified Chinese](../zh-CN/quickstart.md) · [Guide index](../README.md)

1. Start AlonaBot Core v0.6.0 or later (component protocol major version 2) and a logged-in OneBot 11 implementation. Enable the implementation's **Universal WebSocket** and select **array format** for message reports.
2. In Core WebUI, open **Plugins → Store** and install **OneBot 11**. From the machine hosting Core, the equivalent CLI route is:

   ```fish
   alonabot install alonabot-adapter-onebot11
   ```

   For direct installation from the official repository:

   ```fish
   alonabot install --source AlonaBot/alonabot-adapter-onebot11 --yes
   ```

3. Add a **OneBot11** account with a recognizable instance name, such as `qq1`. For the simplest same-machine setup, use [forward WebSocket](configuration.md#forward-websocket) with the implementation's actual endpoint and token. If the implementation must dial Core, use the [reverse setup](configuration.md#reverse-websocket) instead.
4. From another account, send a text like `hello-onebot` to the bot in a private chat or a shared test group. Confirm a new event for `qq1` reaches Core (for example, in a handler that already listens for messages). If a reply handler is configured, also verify that its reply appears in the original chat. The adapter itself does not echo messages. If no event arrives, [check the first failing boundary](deployment.md#troubleshoot-connection-and-delivery).
5. To stop the test, stop the account or the Core process that started it. In reverse mode, stop the implementation's dial as well if it keeps retrying while Core is stopped.

Without a live account, you can run this simulator test from the source checkout. See [Development](../../agent/en/development/README.md) for the toolchain. It does not verify store installation, Core account setup, or a live platform.

```sh
go test -race ./integration -run '^TestReceiveLifecycle$' -count=1
```

Next: [use the adapter](usage.md) or [follow one message end to end](workflow.md).
