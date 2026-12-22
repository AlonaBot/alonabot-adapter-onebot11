# OneBot 11 实例配置

[English](../en/configuration.md) · [文档索引](../../README.md)

以下字段用于配置单个实例。[配置 Schema](../../../adapter_config_schema.json) 声明字段类型、显示条件及默认模式，[启动校验](../../../internal/instance/config.go) 按模式检查必填项。配置示例见[实例配置](../../guide/zh-CN/configuration.md)。

| 字段 | JSON 类型 | 适用模式 / 是否必填 | 默认值、空值行为与限制 |
| --- | --- | --- | --- |
| `mode` | 字符串 | 两种模式 / 可选 | 省略或填空字符串时使用 `forward`。仅接受 `forward` 和 `reverse`。 |
| `ws_url` | 字符串 | 正向 / 必填 | 无默认值。必须是带主机名的 `ws://` 或 `wss://` URL，不允许非空片段（fragment）。反向模式不使用此字段连接，但提供时仍须能解析为 URL。 |
| `self_id` | 字符串 | 反向 / 必填 | 无默认值。须能解析为正的十进制有符号 64 位整数。握手的 `X-Self-ID` 和 `get_login_info` 返回的账号 ID 都必须与配置原字符串完全相同。正向模式从 `get_login_info` 获取账号 ID。 |
| `access_token` | 字符串（密钥） | 正向 / 可选；反向 / 必填 | 无默认值。正向模式为空时不通过此字段设置 Bearer 请求头。反向模式必须非空，并与 Bearer 令牌完全匹配；未提供授权请求头时则检查 `access_token` 查询参数。 |
| `media_url_base` | 字符串 | 两种模式 / 可选 | 省略或填空字符串时由 Core 选择基础 URL。仅在未启用共享目录且使用 `media_ref` 时生效；适配器在启动时不校验该 URL，使用时传给 Core。 |
| `media_dir` | 对象 | 两种模式 / 可选 | 省略、填 `{}` 或两个路径均为空时禁用共享目录；此时 `media_ref` 使用 Core 临时 URL。 |
| `media_dir.local` | 字符串 | 两种模式 / 启用共享目录时必填 | 无默认值。任一路径非空时，此字段必须非空。发送时，适配器在此目录中创建临时媒体文件。 |
| `media_dir.remote` | 字符串 | 两种模式 / 可选 | 省略或填空字符串时使用 `local`。填写 OneBot 实现看到的同一个共享目录路径；适配器以此路径生成 `file://` URL。 |

请使用表中所列 JSON 类型。适配器启动解析配置时，`ws_url` 和 `access_token` 即使不必填也拒绝显式的 JSON `null`。其他字段（包括两个嵌套路径）的 `null` 按省略处理，仍需满足对应模式的必填要求。
