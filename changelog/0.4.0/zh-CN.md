# alonabot-adapter-onebot11 0.4.0 - 2026-11-30

### 新增

- 声明标准消息格式、媒体来源与组合规则；已有 OneBot 扩展提供用途和载荷例子，供 Agent 按需查询。 ([#21](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/21))
- 增加只读消息预检，复用发送计划，提前报告 Markdown、按钮、富文本实体、文件说明和引用组合的具体限制。 ([#21](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/21))

### 变更

- SDK 对齐 Core v0.5.0 发布版本，本版适配器需要 Core v0.5.0 及以上版本。 ([Core #370](https://github.com/AlonaBot/AlonaBot/pull/370))

### 修复

- 原消息读取先核对消息 ID 和群/私聊归属，缺少归属字段时返回具体错误；部分失败保留所有有效节点并继续后续读取。 ([#21](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/21))
- 贯通 `onebot11.segment` 原始消息段投递，保留完整 data 字段与整数精度；转发继续支持机器人自编节点和同会话已有消息混排。 ([#21](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/21))
