# OneBot 11 维护入口

按改动类型定位源码和验证方式。开始改动前，先核对[贡献指南](../../CONTRIBUTING.zh-CN.md)与[编码规范](standards/README.zh-CN.md)；本地工具和命令见[开发指南](development/README.zh-CN.md)。

## 按任务定位

| 改什么 | 从哪里开始 | 验证与同步 |
| --- | --- | --- |
| 连接、配置或身份 | [config.go](../../internal/onebot11/config.go)、[connection.go](../../internal/onebot11/connection.go)、[lifecycle.go](../../internal/onebot11/lifecycle.go)、[reverse.go](../../internal/onebot11/reverse.go) | 核对生命周期与凭证脱敏集成测试；配置变化同步双语[使用指南](../guide/usage.zh-CN.md)、[配置参考](../reference/configuration.zh-CN.md)和生成 Schema。 |
| 转发节点查询 | 父包 SDK `ReadNodes` 入口和 [nodes](../../internal/onebot11/nodes/) | 核对循环引用只阻止当前分支、兄弟节点可重复引用，以及部分失败时保留可读结果。 |
| 标准消息、扩展或动作 | [开发指南：维护平台声明](development/README.zh-CN.md#维护平台声明) | 核对离线 SDK Session 和受影响的公开行为测试；公开契约变化同步双语[使用指南](../guide/usage.zh-CN.md)。 |
| 包依赖、状态或入口变化 | 先核对[模块、依赖与例外](architecture/README.md#依赖规则)，再改具体模块 | 按[开发指南](development/README.zh-CN.md#验证改动)运行检查，并同步架构说明中的边界、故障语义与源码路径。 |
| 打包或工具链 | [发行指南](releasing.zh-CN.md) | 核对 `go.mod` 锁定版本、组件检查和实际产物，工具入口变化同步开发指南。 |
