# 收到第一条 OneBot 11 消息

[English](quickstart.md) · [指南索引](README.md)

1. 启动 AlonaBot Core v0.6.0 或更高版本（组件协议主版本为 2）和已登录的 OneBot 11 实现端。在实现端启用 **Universal WebSocket**，将消息上报格式设为**数组**。
2. 在 Core WebUI 的「插件 → 商店」中安装 **OneBot 11**。也可以在 Core 所在的机器执行：

   ```fish
   alonabot install alonabot-adapter-onebot11
   ```

   如需直接从官方仓库安装：

   ```fish
   alonabot install --source AlonaBot/alonabot-adapter-onebot11 --yes
   ```

3. 添加 **OneBot11** 账号，取一个容易识别的实例名，如 `qq1`。同机测试先选[正向连接](configuration.zh-CN.md#正向-websocket)，填写实现端真实地址与凭证；需要让实现端主动连接 Core 时选[反向连接](configuration.zh-CN.md#反向-websocket)。
4. 用另一个账号在私聊或测试群里发一条 `hello-onebot`，确认 Core 收到了 `qq1` 的新事件，例如让已配置的消息处理器观察这条消息。若配置了回复处理器，再确认回复出现在原会话。适配器自身不会自动回显。如果没收到新消息，从[连接和交付排查](deployment.zh-CN.md#排查连接与交付)开始定位。
5. 测试完停止该账号或承载它的 Core 进程。若反向实现端还在反复拨号，也停止实现端的反向连接。

没有真实账号时，可以先从源码运行下面的模拟端测试；工具链见[开发指南](../agent/development/README.zh-CN.md)。这不验证插件商店安装、Core 实例配置或真实平台。

```sh
go test -race ./integration -run '^TestReceiveLifecycle$' -count=1
```

接下来：[日常使用](usage.zh-CN.md)或[理解一次收发流程](workflow.zh-CN.md)。
