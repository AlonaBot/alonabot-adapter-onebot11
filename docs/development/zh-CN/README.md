# 源码开发

[English](../en/README.md)

## 按任务定位

| 改什么 | 从哪里开始 | 验证与同步 |
| --- | --- | --- |
| 连接、配置或身份 | [config.go](../../../internal/instance/config.go)、[connection.go](../../../internal/instance/connection.go)、[lifecycle.go](../../../internal/instance/lifecycle.go)、[reverse.go](../../../internal/instance/reverse.go) | 核对生命周期与凭证脱敏行为；配置变化同步双语[配置指南](../../guide/zh-CN/configuration.md)、[配置参考](../../reference/zh-CN/configuration.md)及仓库中的配置 Schema。 |
| 转发节点查询 | 实例的 SDK `ReadNodes` 入口和 [forward](../../../internal/inbound/forward/) | 核对循环引用只阻止当前分支、兄弟节点可重复引用，以及部分失败时保留可读结果。 |
| 群历史读取 | [群历史动作](../../architecture/zh-CN/README.md#群历史动作) | 核对首页、负数消息 ID 续页与动作缺失错误。 |
| 扩展事件字段或标签 | [载荷与投影](../../architecture/zh-CN/README.md#扩展事件投影) | 核对具体事件、通用载荷和错误顺序；运行 `alonabot test .` 验证注册，投影行为另由实际交付测试验证。 |
| 标准消息、扩展或动作 | [维护平台声明](#维护平台声明) | 核对离线 SDK Session 和受影响的公开行为测试；公开契约变化同步双语[使用指南](../../guide/zh-CN/usage.md)。 |
| 包依赖、状态或入口变化 | 先核对[模块、依赖与例外](../../architecture/zh-CN/README.md#依赖规则)，再改具体模块 | 按[验证改动](#验证改动)运行检查，并同步架构说明中的边界、故障语义与源码路径。 |
| 打包或工具链 | [发行指南](releasing.md) | 核对 `go.mod` 锁定版本、组件检查和实际产物，工具入口变化同步开发指南。 |

## 干净检出的最短验证

在仓库根目录使用 `go.mod` 声明的 Go 版本。首次检出先下载全部锁定依赖；竞态测试需要启用 CGO 并准备可用的 C 编译器。

```fish
go mod download
env CGO_ENABLED=1 go test -race ./...
```

不需要 OneBot 平台、账号凭据或 AlonaBot CLI。

## 完整检查的工具

本地完整检查需要 PATH 中有按 `go.mod` 锁定 SDK 构建的 `alonabot`，以及与 CI 同版的 golangci-lint v2.15.0。使用以下命令构建 CLI：

```fish
env GOTOOLCHAIN=(go env GOVERSION) go -C (go list -m -f '{{.Dir}}' github.com/AlonaBot/AlonaBot) install ./cmd/alonabot
```

将 Go bin 目录加入 PATH。跨仓开发可用本地 `go.work` 指向对应 Core checkout；发行验证使用锁定的 SDK。

打包见[发行指南](releasing.md)。

## 直接运行适配器

在工作目录创建 `bot.json`。下面的配置连接正向 Universal WebSocket，同时开放本机 HTTP API。

```json
{
  "instance": "mybot",
  "config": {
    "mode": "forward",
    "ws_url": "ws://127.0.0.1:3001",
    "access_token": "<OneBot 平台令牌>"
  },
  "listen": "127.0.0.1:8090",
  "token": "<bot HTTP API 令牌>"
}
```

```fish
go run ./cmd/alonabot-adapter-onebot11
```

也可用 `go build -o bin/alonabot-adapter-onebot11 ./cmd/alonabot-adapter-onebot11` 编译，再从 `bot.json` 所在目录运行生成的程序。收到的事件打印到标准输出，按 Ctrl+C 停止。发送文本时请求 `POST /send`，附加 `Authorization: Bearer <bot HTTP API 令牌>`，请求正文可用 `{"to":"mybot:private:123456","text":"你好"}`。

使用反向 WebSocket 时，将 `config.mode` 设为 `reverse`，并填写 `config.self_id` 和 `config.access_token`。实现端连到 `ws://127.0.0.1:8090/ws/mybot`，地址和实例 ID 按实际配置填写，平台凭证与请求头见 [反向连接说明](../../../README.zh-CN.md#配置)。

用 `adapter.NewBot(onebot11.New()).Instance(...)` 在 Go 代码中传入反向 WebSocket 账号时，必须在 `.Run()` 前调用 `.Listen(address, apiToken)`，否则实现端没有地址可连。使用 `.Start(ctx)` 时，由宿主将 `bot.Handler(apiToken)` 挂到自己的 HTTP 服务上。

`onebot11.New()` 向 SDK 提供嵌入的清单、账号 Schema、翻译和资源。`alonabot pack` 生成自己的组件启动入口，优先使用 CLI 注入的工程资源。

## 验证改动

按[贡献指南](../../../CONTRIBUTING.zh-CN.md#提交钩子)选择提交钩子。若钩子修改了暂存的 Go 文件，检查差异后重新暂存。

按影响选择检查。Go、依赖、`action/i18n/*.json` 和 CI 门禁变更触发以下 Go 检查；组件资源和检查工作流变更也触发两步 CLI 检查：先运行 `alonabot check .` 检查组件，再运行 `alonabot test .` 验证离线 Session 注册，无需连接真实 OneBot 平台。CI 复用按 `go.mod` 锁定的 SDK 构建的同一 CLI。PR 不启用 race，也不构建五个平台；发布流程和手动触发启用 race，五平台构建由发布打包完成。

```fish
gofmt -l (git ls-files '*.go')
go run github.com/AlonaBot/AlonaBot/scripts/commentcheck .
./scripts/check-deps.sh
go vet ./...
golangci-lint run
go test -race ./...
for target in linux/amd64 linux/arm64 windows/amd64 darwin/amd64 darwin/arm64
    set -l parts (string split / $target)
    env GOOS=$parts[1] GOARCH=$parts[2] CGO_ENABLED=0 go build ./...
end
alonabot check .
alonabot test .
```

直接维护 `adapter_config_schema.json`，用锁定 SDK 的 `alonabot check .` 校验。

文档和 GitHub 元数据检查改动链接、YAML、脚本及 `git diff --check`。CI 的 Repository 比较事件 base SHA 与 HEAD；纯文档改动跳过 Go 检查。PR 记录实际命令、平台、失败与未运行项。

## 维护平台声明

SDK 根据实例方法、格式策略和出站扩展推导平台能力。格式策略在 `internal/instance/onebot11.go` 的 `Registry()` 登记，组合规则维护在 `internal/outbound/combinations.go`，扩展说明与示例位于 `message/definition.go`。

`Registry()` 登记支持的标准格式与媒体来源，SDK 根据实例的标准 Sender 方法推导格式支持，复用标准 Schema 与例子。`internal/outbound/declarations.go` 保留扩展类型绑定，事件注册和字段投影位于 `internal/inbound/extension_fields.go`，投影规则来自 `event/event.go` 的 `json` 和 `onebot` 标签。`action/action.go` 声明动作名、参数、结果类型与作用域，`internal/outbound/action/register.go` 绑定目标策略和执行逻辑。戳一戳的路由在 `internal/outbound/action/poke.go`；`onebot11.add_reaction` 的处理函数在 `internal/outbound/action/reaction.go`。预检在 `internal/outbound/check.go`，转发装配在 `internal/outbound/forward_send.go`；修改说明时核对这些行为所有者。

每次调用 `Registry()` 都重新解析资源并创建独立注册表；`adapter.Bind` 的 `Freeze()` 为 Session 冻结描述和分发。Adapter 在 `RegisterHTTP(web.Registrar)` 中通过 `routes.HTTP(method, path).Permission(request.Check(a.checkReverse)).Handle(handler)` 登记反向 WebSocket 路由。固定资源解析失败会 panic，错误含资源路径并用 `%w` 保留原始原因。JSON 中的例子保留结构，`Raw.data` 等协议字符串保持其原始载荷含义。

迁移声明前先在本地固定完整 Descriptor 或真实 Session 的 REGISTER；SDK 扩展、事件、动作包含私有字段，直接 `json.Marshal` 会丢失信息。使用本地反射验证或真实 REGISTER 比对名称、版本、状态、Schema、说明、例子、来源、限额与顺序；HTTP 只比对路由元数据。修改一次返回的可变声明后，再次获取仍应与固定基线一致。新增验证留在已忽略的 `*_local_test.go` 或 `tmp/test/`，然后运行上述门禁和 `alonabot test .` 检验离线真实 Session 注册。

`ButtonsText` 和 `GetGroupMessageHistoryDef` 的文案由 `action/i18n/en-US.json`（英文源）与 `action/i18n/zh-CN.json`（中文翻译）维护，经 Core 的 `contracts/i18n.Parse` 校验键和占位符，再由 `Format` 格式化。`ButtonsText` 沿用默认中文输出，独立于组件 Session；修改资源时保留原有标点、URL 括号及行列空白。资源单独变更也触发 Go 与组件检查。

## 目录结构

- `adapter.go` 提供 `New()` 并嵌入组件资源，`cmd/alonabot-adapter-onebot11/` 启动独立进程，`plugin.yaml` 声明组件身份与打包内容。
- `action/`、`event/`、`perm/`、`message/` 提供公开声明，独立于内部实现。生产代码不导入 `onebottest/` 模拟端。
- `internal/instance/` 注册适配器，管理配置、连接生命周期、收发队列与权限，可调用其余四层。
- `internal/inbound/` 转换上报，`forward/` 通过实例传入的调用函数读取转发节点。内部依赖仅限 `protocol`。
- `internal/outbound/` 维护格式声明、预检、发送计划、媒体准备和回执，`action/` 登记动作、核对目标并执行。可依赖 `client` 与 `protocol`。
- `internal/client/` 负责握手鉴权、脱敏、请求应答与下载，内部仅依赖 `protocol`。`internal/protocol/` 定义平台结构与编解码，独立于其余内部包。

子包沿用所属层的依赖规则。`inbound` 与 `protocol` 不直接使用 HTTP 或 WebSocket。运行 `./scripts/check-deps.sh` 检查生产代码的直接导入，状态归属与回执语义见[架构说明](../../architecture/zh-CN/README.md)。

[Core 源码开发](https://github.com/AlonaBot/AlonaBot/blob/main/docs/development/README.md) · [组件开发文档](https://alonabot.github.io/docs/tutorial/project)

本地验证曾覆盖完整通知/请求的类型化 Handler、Core HTTP 入口的反向鉴权与账号复核、SDK 媒体 URL 与共享路径的租约回收，以及慢取件取消。模拟端检查与真实平台验收分别记录。见[SnowLuma 实测问题](../../guide/zh-CN/deployment.md#已知平台问题)。

富消息跨仓联编使用忽略目录下的专用 `tmp/go.work`，只列本仓和对应 Core checkout，并为命令显式设置 `GOWORK`。验证 `go.mod` 固定的远端 SDK 时，设置 `GOWORK=off`。`alonabot test .` 通过离线真实 Session 验证扩展用途、示例与 Schema 注册。

现行 CLI 的开发构建使用 `-modfile`，与 workspace 模式冲突。需要本地 Core 候选时，在 `tmp/` 中复制源码快照，仅给快照的 `go.mod` 添加本地 SDK `replace`，以 `GOWORK=off` 运行 `alonabot test` 或 `alonabot run`。本地绝对路径与快照均留在忽略目录。
