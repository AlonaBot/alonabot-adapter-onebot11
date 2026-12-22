# OneBot 11 适配器架构

[English](../../en/architecture/README.md)

本文描述适配器的当前实现。改动前先在[维护入口](../README.md#按任务定位)查找源码和验证方式。使用与命令分别见[使用指南](../../../guide/zh-CN/usage.md)和[开发指南](../development/README.md)。

## 模块、状态与 SDK 边界

| 入口与模块 | 职责与状态 |
| --- | --- |
| [公开入口](../../../../onebot11.go) | `New()` 交出泛型 SDK Adapter 并提供嵌入资源；`AdapterID` 和 `Instance` 保留公开名称。不在这里处理 OneBot 协议。 |
| [运行实例](../../../../internal/instance/onebot11.go) | 管理账号、连接、队列和取消；Adapter 持有反向模式实例表，实例持有当前连接与 echo 序号，单条连接持有待应答请求和账号复核结果。这些是进程内状态。 |
| [实例编排](../../../../internal/instance/) | `config.go` 解析配置；`lifecycle.go`、`reverse.go` 管理正向拨号、反向握手与连接切换；`connection.go` 运行读循环并将帧分流到请求或上报队列。`inbound.go` 和 `send.go` 把 SDK 入口接到对应领域。`action.go` 把实例提供的调用函数交给统一的动作注册器。 |
| [outbound/action](../../../../internal/outbound/action/) | 注册动作，按可信会话核对目标并调用平台。戳一戳按会话路由，表情回应始终使用同一条已复核连接。 |
| [protocol](../../../../internal/protocol/) | 共享消息、目标和错误语义，不管理连接或业务流程。 |
| [inbound](../../../../internal/inbound/) | 归一化上报，实例负责忽略计数、队列及宿主交付。也负责把群历史响应转换成 SDK 归档记录。 |
| [outbound](../../../../internal/outbound/) | 整链预检、规划与执行，调用媒体处理并记录逐项发送回执；负责格式策略、媒体落盘与授权取件。 |
| [forward](../../../../internal/inbound/forward/) | 查询转发资源与消息引用，按当前递归路径防止循环，保留可读节点并返回部分错误。 |
| [client](../../../../internal/client/) | 负责握手、鉴权、脱敏、媒体下载和单连接写请求、关联 echo、解码应答，并在连接失效时结束在途请求。 |
| [action](../../../../action/)、[event](../../../../event/)、[segment](../../../../segment/)、[perm](../../../../perm/) | 供调用方使用的 OneBot 动作、事件、消息段与权限 API；不管理连接或适配器生命周期。 |
| [独立命令](../../../../cmd/alonabot-adapter-onebot11/)、[模拟端](../../../../onebottest/)、[集成测试](../../../../integration/) | 命令通过公开入口和 SDK 独立运行；模拟端提供 OneBot 测试对端；集成测试通过公开入口验证消息流。[配置 Schema](../../../../adapter_config_schema.json) 直接维护并随公开入口嵌入。 |

SDK 提供运行时接口、标准消息/动作契约、注册表和 `adapter.Core`。适配器经该接口向宿主上报，不直接调用 Core 内部实现。反向 WebSocket 通过 SDK HTTP Registrar 注册平台令牌保护的路由；实现侧仍需校验平台连接身份。前向与反向都是同一个适配器的连接模式，不是独立部署单元。

## 依赖规则

独立命令通过根包进入 `internal/instance`。实例向 `inbound/forward` 提供已复核连接的调用函数，向 `outbound` 提供 `ReadNodes` 回调，出站包无需导入入站包。公开声明独立于内部实现。各层允许的导入见[目录结构](../development/README.md#目录结构)。

`./scripts/check-deps.sh` 检查当前构建配置下生产包的直接导入。状态归属、公开方法集和 SDK 契约由代码审查和公开入口测试核对。

## 一条群消息怎样到达宿主

1. 正向 `Start` 先启动读循环，再用登录 API 复核平台账号。带 `echo` 的 WebSocket 帧归还给同一连接的请求；普通事件进入有界队列并携带来源连接。
2. `deliverEvents` 等这条连接通过账号复核，再由实例校验账号，调用 `inbound.Post` 转换消息，按顺序补充群名、提及和引用信息。未复核成功的连接上报不交付；已复核连接断开后，其排队上报仍可交付。
3. 逐条等待 `Core.Emit` 应答后再取下一条。即使宿主返回 `accepted=false` 也继续；OneBot 上报不会重放。

排障先按 `adapter_instance_id` 找日志。正向首次拨号或登录失败会直接返回，尚未进入重连；反向则先查路由、平台令牌和账号复核。读循环不因宿主消费慢而阻塞 echo：队列满时丢弃新上报并记录 `dropped`；格式损坏有跳过警告，字符串消息不是支持的数组载荷，会报告 `FailedPrecondition` 并结束接收。Core 返回 `FailedPrecondition` 时也停止接收；其他交付错误记录后继续。用 `TestReceiveLifecycle` 检查模拟端收发链路，平台兼容性另测；不在日志记录真实正文或凭证。

## 出站回执

连接回执按同一连接的 echo 匹配，平台明确拒绝与发出后无法确认分别处理；后者不代表没有发送，不能据此自动重发。出站回执按物理动作记录，并保留原始片段下标。动作已被平台接受时，即使平台没有提供消息 ID，或后续发生清理错误，也保留已接受事实。首次失败后不继续发送，保留此前已确认的结果及后续未尝试项。

## 群历史读取与分页

[实例入口](../../../../internal/instance/history.go)实现 SDK `adapter.HistoryReader`。能力声明只识别群聊，不探测平台实现是否支持历史动作。实例在已复核连接上请求 `get_group_msg_history` 并处理分页，[历史转换](../../../../internal/inbound/history.go)逐条生成归档记录。

- 请求的实例与群号由 `Session` 校验；续页 token 只编码正整数 `message_seq`，不携带账号或群号，也不是鉴权凭证。调用方应在同一实例与会话继续分页。返回项声明了群号、消息类别或账号时，明确不匹配的记录被拒绝；缺少可选标识不能据此判定跨会话。发送方向按当前账号与发送者比较。
- 分页依据同一会话、时间过滤前的最小有效序号。下一页必须向更早的序号推进；空页或短页本身不证明到头，只有 `is_end=true` 或 `has_more=false` 才确认结束。时间过滤是 `[Since, Until)`，不替代平台游标。
- 排障时先区分请求或平台动作失败、响应没有 `messages`、以及逐条转换失败。转换或推进失败时可能同时返回可用记录和 `Unavailable`，不要把这类结果当作完整归档。验证入口见 [TestGroupHistoryPagination](../../../../integration/history_test.go)。

## 扩展事件投影

[公开载荷](../../../../event/event.go)与[投影规则](../../../../internal/inbound/extension_fields.go)共同约定平台字段如何进入 SDK。注册和投影共用事件定义表；具体载荷的规则在初始化时按结构体字段声明顺序生成，之后只读。通用 notice/request 不使用这套投影。

投影只纳入已导出且具有显式 `json` 名的字段，跳过 `json:"-"`；JSON 选项不会把输入字段变成可选项。`onebot:"account"` 以 `json.Number` 保留账号精度并输出字符串；`UploadedFile` 仅保留公开文件字段，其他字段原样投影。缺字段或转换失败按声明顺序报告首个错误。调整字段名、顺序、类型或标签前，按[版本与兼容性](../standards/README.md#版本与兼容性)核对已有载荷与错误语义，并运行离线 Session 注册和受影响的事件交付测试。
