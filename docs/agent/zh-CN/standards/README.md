# AlonaBot 编码规范

[English](../../en/standards/README.md)

本仓采用 [Core 工程规范](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/README.md) 中适用于适配器的规则，不套用 Core 内部实现约定。流程见[贡献指南](../../../../CONTRIBUTING.zh-CN.md)，命令见[开发指南](../development/README.md)。

## 风格基线

- Go 代码遵循 [Google Go Style Guide](https://google.github.io/styleguide/go/)，包括 [Style Decisions](https://google.github.io/styleguide/go/decisions) 和 [Best Practices](https://google.github.io/styleguide/go/best-practices)。可用时加载 `go-google-style-guide`、`go-google-style-decisions` 和 `go-google-best-practices` 技能。
- 注释遵循 `code-commenting` 技能的原则：只写名字和结构表达不出来的东西，多阶段流程写 step 注释。本文件与上述资料冲突时，以本文件为准，主要差异是注释用简体中文。
- 代码要让只有 Go 基础的工程师也能读懂：清楚优先于简短，不炫技，不为将来可能的需求预留抽象。
- 使用 `go.mod` 指定的 Go 版本和 `gofmt`。

## 命名

沿用 Core [术语表](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/concepts/glossary.md)与[命名规则](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/naming.md)。生成协议名称以原定义为准，不另加别名。

## 按职责分文件

遵循[代码结构与边界校验](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/code-structure.md)：按职责组织文件，只在协议、平台、文件等信任边界校验；优先复用 SDK、已有实现和标准库。传递取消信号，用 `%w` 保留错误链，只在处理错误的层记录日志。没有契约或复现证据，不加重试、兜底或额外限制。

## 日志用默认 Logger，依赖显式传递

遵循[日志与输出](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/logging-output.md)。使用 SDK 设置的默认 `log/slog`，不新增 logger 参数、字段或 context 值。日志用可独立读懂的英文句子说明操作、结果及失败或状态变化的原因；结构化字段用于筛选，不输出消息正文、凭据等受保护数据。

<a id="首次发布前不写兼容层"></a>

## 版本与兼容性

参照[兼容性规范](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/compatibility.md)保护已发布的公开入口与行为；未发布的内部签名变化同步改调用方，不预加兼容层。涉及跨组件的影响与升级要求写入变更日志。

## 程序输出用英文

- 日志、错误字符串、CLI 输出、panic 消息、测试失败消息，以及协议中的 safe_message 一律用英文。错误字符串按 Go 惯例小写开头、不加句号，用 `%w` 包装时前面写清正在做什么，例如 `open SQLite: %w`。
- 面向最终用户的文字（WebUI 界面、机器人发给用户的回复）不写在代码里，通过 i18n 词典提供，源语言为英文，另附简体中文。
- 代码注释与内部维护说明用简体中文。用户使用与开发指南提供中英内容，短页可以同页并列两语。

## 注释

遵循[包文档与注释](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/comments.md)。代码注释用简体中文。所有具名函数（含私有）按 Core 规则写注释；修改已有文件时补齐触及部分，不顺带全库补齐。文档注释以标识符开头，说明行为以及适用的参数、返回值与错误，不写「X 是……」或以「用于」开头。复杂流程用编号 step 注释，复合字段说明职责；不要给显而易见的字段和操作补注释。

## 测试提交规则

- 提交在 `integration/` 中通过公开入口驱动真实适配器与 `onebottest/` 模拟端的集成测试，覆盖主路径与必须跨边界验证的失败。一个 PR 默认提交一个主路径集成测试；多个测试需要说明理由。
- 单元、边界与临时验证使用忽略的 `*_local_test.go` 或 `tmp/test/`，在 PR 中记录输入、命令、平台与结果。 参见 [Core 测试规范](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/tests.md)。

## 本仓差异

- 「Core 状态库不写 SQL」只约束 Core。本仓需要存储时经 SDK 的受管 SQLite 或 `sdk/kv`。
- 可调参数、协议与 SDK 接口由 Core 定义，本仓只使用，不另起别名或常量副本。
- 公开入口是 `onebot11.go`，实现位于 `internal/`，保留公共导入路径。`action/`、`segment/`、`event/`、`perm/` 是公开 API；`onebottest/` 是模拟 OneBot 端。
- SDK 根据实例方法、格式策略和出站扩展推导平台能力。格式策略和组合规则维护在 `internal/outbound/declarations/*.json`，使用多行 JSON，经 `go:embed` 与 `encoding/json` 读取。标准 Schema 与例子复用 SDK `StandardFormats`；载荷类型绑定、注册顺序、动态数值和行为校验留在 Go。每次 `Registry()` 调用创建独立注册表，`adapter.Bind` 绑定的 `Freeze()` 冻结 Session 的描述与分发。固定资源损坏时携带资源路径及原始错误显式失败。示例保存为 JSON 对象，协议要求的字符串载荷（如 `Raw.data`）保留字符串。
- 直接维护 `adapter_config_schema.json`，用锁定 SDK 的 `alonabot check .` 校验，不需要生成。
- 检查命令以[开发指南](../development/README.md)为准。
