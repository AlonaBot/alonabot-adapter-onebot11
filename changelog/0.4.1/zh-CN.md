# alonabot-adapter-onebot11 0.4.1 - 未发布

### 变更

- 适配分类 SDK、泛型 Adapter Registry 和标准格式发送入口；平台动作与扩展事件通过类型化定义注册，反向 WebSocket 路由通过 SDK 的 RegisterHTTP 接口登记 ([Core #384](https://github.com/AlonaBot/AlonaBot/pull/384))。
- 此版本使用协议主版本 2，升级时需配套更新至 Core v0.6.0-dev.0；仍使用协议 1 的 Core 与组件组合需协调更新。Protobuf 包 `v1` 和载荷 Schema 版本 1 保持，SDK 依赖继续由 Dependabot 自动检查更新。

### 修复

- 正向 WebSocket 握手取消后保留取消判断和完整脱敏错误；发送汇总按首次出现顺序去重消息 ID，各物理操作回执继续保留平台原值。
