# OneBot 11 维护入口

[English](../en/README.md)

按改动类型定位源码和验证方式。开始改动前，先核对[贡献指南](../../../CONTRIBUTING.zh-CN.md)与[编码规范](standards/README.md)；本地工具和命令见[开发指南](development/README.md)。

## 按任务定位

| 改什么 | 从哪里开始 | 验证与同步 |
| --- | --- | --- |
| 连接、配置或身份 | [config.go](../../../internal/instance/config.go)、[connection.go](../../../internal/instance/connection.go)、[lifecycle.go](../../../internal/instance/lifecycle.go)、[reverse.go](../../../internal/instance/reverse.go) | 核对生命周期与凭证脱敏集成测试；配置变化同步双语[配置指南](../../guide/zh-CN/configuration.md)、[配置参考](../../reference/zh-CN/configuration.md)及仓库中的配置 Schema。 |
| 转发节点查询 | 实例的 SDK `ReadNodes` 入口和 [forward](../../../internal/inbound/forward/) | 核对循环引用只阻止当前分支、兄弟节点可重复引用，以及部分失败时保留可读结果。 |
| 群历史读取 | [SDK 入口与分页边界](architecture/README.md#群历史读取与分页) | 运行 `go test ./integration -run '^TestGroupHistoryPagination$'`；核对账号、会话、游标及部分结果语义。 |
| 扩展事件字段或标签 | [载荷与投影](architecture/README.md#扩展事件投影) | 核对具体事件、通用载荷和错误顺序；运行 `alonabot test .` 验证注册，投影行为另由实际交付测试验证。 |
| 标准消息、扩展或动作 | [开发指南：维护平台声明](development/README.md#维护平台声明) | 核对离线 SDK Session 和受影响的公开行为测试；公开契约变化同步双语[使用指南](../../guide/zh-CN/usage.md)。 |
| 包依赖、状态或入口变化 | 先核对[模块、依赖与例外](architecture/README.md#依赖规则)，再改具体模块 | 按[开发指南](development/README.md#验证改动)运行检查，并同步架构说明中的边界、故障语义与源码路径。 |
| 打包或工具链 | [发行指南](releasing.md) | 核对 `go.mod` 锁定版本、组件检查和实际产物，工具入口变化同步开发指南。 |
