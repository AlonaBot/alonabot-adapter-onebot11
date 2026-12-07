# alonabot-adapter-onebot11 0.4.1 - 未发布

### 变更

- 适配分类 SDK、泛型 Adapter Registry 和标准格式发送入口；平台动作与扩展事件通过类型化定义注册，反向 WebSocket 路由通过 SDK 的 RegisterHTTP 接口登记 ([Core #384](https://github.com/AlonaBot/AlonaBot/pull/384))。
- 此版本使用协议主版本 2，需配套升级至 Core v0.6.0。Protobuf 包 `v1` 和载荷 Schema 版本 1 保持，SDK 依赖继续由 Dependabot 自动检查更新。
- 会话以实例名开头，例如 `qq1:group:9`，消息句柄为 `qq1:group:9/42`。Core 升级时迁移其状态库中的会话记录。若插件或脚本保存了旧会话或句柄，请按[会话与消息句柄](../../docs/usage.zh-CN.md#会话与消息句柄)中的规则转换。
- 删除 `event` 包中与事件同值的 `*Definition` 变量，`event.PokeDefinition` 改用 `event.Poke`，其余事件相同。
- 插件读取引用时改用 `c.GetSegments[message.ReferenceSegment]()`，读取转发改用 `c.GetSegments[message.ForwardSegment]()`。普通文本使用 `message.Text`，原有文本实体限制继续生效。

### 修复

- 正向 WebSocket 握手取消后保留取消判断和完整脱敏错误；发送汇总按首次出现顺序去重消息 ID，各物理操作回执继续保留平台原值。
