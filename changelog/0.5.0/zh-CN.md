# alonabot-adapter-onebot11 0.5.0 - 2026-12-09

### 新增

- 可以脱离 Core 直接运行：`go run ./cmd/alonabot-adapter-onebot11` 读取工作目录的 `bot.json` 启动一个账号，把收到的事件打印到标准输出，并可通过 HTTP 发送消息；Go 程序也可以用 `embedded.New().Adapter(onebot11.New())` 嵌入本适配器。在代码中配置反向 WebSocket 账号时须调用 `Listen`。 ([#30](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/30))
- 用 Core 0.6.0 构建后，适配器的日志自动归到对应的调用，可在管理端按调用查看。 ([#31](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/31), [Core #431](https://github.com/AlonaBot/AlonaBot/pull/431))

### 变更

- **需要 Core v0.6.0**：本版本使用组件协议 2.0，须与 Core 一起升级。 ([#29](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/29))
- 会话以实例名开头，例如 `qq1:group:9`，消息句柄为 `qq1:group:9/42`。Core 升级时迁移自身保存的会话记录；插件或脚本中保存的旧会话和句柄请按[会话与消息句柄](../../docs/guide/usage.zh-CN.md#会话与消息句柄)转换。 ([#29](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/29))
- 删除 `event` 包中与事件同值的 `*Definition` 变量，例如 `event.PokeDefinition` 改用 `event.Poke`。 ([#29](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/29))
- 插件读取引用改用 `c.GetSegments[message.ReferenceSegment]()`，读取转发改用 `c.GetSegments[message.ForwardSegment]()`；普通文本使用 `message.Text`，原有文本实体限制继续生效。 ([#29](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/29))

### 修复

- 正向 WebSocket 握手被取消时，返回可识别的取消错误并保留完整的脱敏原因。 ([#29](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/29))
