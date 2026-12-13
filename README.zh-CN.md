<p align="center">
  <a href="README.md">English</a> · 简体中文
</p>

<p align="center">
  <img src="assets/onebot.png" alt="OneBot 标识" width="128">
</p>

<h1 align="center">AlonaBot OneBot 11 适配器</h1>

<p align="center">通过正向或反向 Universal WebSocket，将 OneBot 11 实现端接入 AlonaBot。</p>

<p align="center">
  <a href="https://github.com/AlonaBot/alonabot-adapter-onebot11/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/AlonaBot/alonabot-adapter-onebot11/ci.yml?branch=main&amp;label=CI" alt="CI 状态"></a>
  <a href="https://github.com/AlonaBot/alonabot-adapter-onebot11/releases/latest"><img src="https://img.shields.io/github/v/release/AlonaBot/alonabot-adapter-onebot11" alt="最新 Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/AlonaBot/alonabot-adapter-onebot11" alt="MIT License"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/AlonaBot/alonabot-adapter-onebot11?branch=main" alt="go.mod 中的 Go 版本"></a>
</p>

## 功能

- **双向接入**：支持正向与反向 Universal WebSocket，连接时复核机器人账号身份，正向连接断开后自动重连。
- **私聊与群聊**：收发文本、图片、视频、语音和文件，支持提及、OneBot 表情与全体提及。
- **引用与合并转发**：发送引用回复，读取原消息，收发并递归展开合并转发中的子节点。
- **灵活交付媒体**：通过 Core 临时媒体 URL 或共享目录交付上传文件，按需读取入站媒体。
- **事件与平台动作**：接收撤回、成员进退群及 OneBot 通知和请求；向插件提供群管理、审批、消息查询等类型化 API。
- **发送前预检**：声明支持的消息格式和组合规则，发送前检查消息链，发送中保留部分成功的回执与具体错误。

## 安装

使用 AlonaBot Core v0.6.0 或更高版本，并准备运行中的 OneBot 11 实现端。实现端需启用 **Universal WebSocket**，并以**数组格式**上报消息。

在 WebUI 的「插件 → 商店」中找到 **OneBot 11**，一键安装。也可在运行 Core 的机器上执行：

```fish
alonabot install alonabot-adapter-onebot11
```

直接从官方仓库安装：

```fish
alonabot install --source AlonaBot/alonabot-adapter-onebot11 --yes
```

安装后添加 **OneBot11** 账号，选择连接模式并填写下方配置。组件 ID 为 `alonabot-adapter-onebot11`，平台标识为 `onebot11`。

## 配置

以下字段配置在每个账号实例中，依据 [配置 Schema](adapter_config_schema.json) 列出。Schema 仅为 `mode` 声明默认值；其余字段的留空行为见说明。

| 字段 | 说明 | 默认值 |
| --- | --- | --- |
| `mode` | `forward`：Adapter 连接实现端；`reverse`：实现端连接 Core | `forward` |
| `ws_url` | 正向模式必填，实现端的 `ws://` 或 `wss://` Universal WebSocket 地址 | 未设置 |
| `access_token` | 与实现端一致的连接凭证；反向模式必填，正向模式可选；按密钥保存 | 未设置 |
| `self_id` | 反向模式必填，机器人账号的十进制 ID 字符串 | 未设置 |
| `media_url_base` | 实现端可访问的 Core 媒体入口地址；留空沿用 Core 配置 | 未设置 |
| `media_dir.local` | 共享目录在 Adapter 侧的路径；配置共享目录时必填，目录需预先存在 | 未设置 |
| `media_dir.remote` | 同一共享目录在实现端侧的路径；留空沿用 `media_dir.local` | 未设置 |

**正向连接**：在账号实例中填写实现端的地址与凭证，例如：

```json
{
  "mode": "forward",
  "ws_url": "ws://127.0.0.1:3001",
  "access_token": "替换为实现端的凭证"
}
```

**反向连接**：填写机器人账号与凭证，例如：

```json
{
  "mode": "reverse",
  "self_id": "123456789",
  "access_token": "替换为实现端的凭证"
}
```

将实现端的反向 WebSocket 地址设为 `<Core base_url>/plugins/alonabot-adapter-onebot11/ws/<instance_id>`，使用该实例的实际 ID，并携带 `Authorization: Bearer <access_token>`、`X-Self-ID: <self_id>` 与 `X-Client-Role: Universal`。也可通过 `access_token` 查询参数传入凭证。

省略 `media_dir` 时，上传媒体通过 Core 临时 URL 交付；远程或容器部署需确保实现端可访问 `media_url_base`。使用共享目录时，`local` 与 `remote` 应映射到同一目录，并允许两个进程读写。更多示例见[使用与配置指南](docs/usage.zh-CN.md)。

## 平台能力

实际可用性取决于 OneBot 11 实现端及账号权限；格式与组合声明见 [declarations](internal/onebot11/declarations/)。

| 能力 | 支持情况 |
| --- | --- |
| 会话类型 | 私聊、群聊；频道和话题暂不支持 |
| [历史补拉](docs/usage.zh-CN.md#补拉群聊历史) | 仅群聊，需实现端提供 `get_group_msg_history`；私聊不支持 |
| 收发消息 | 普通文本、图片、视频、语音、文件、提及、OneBot 表情、全体提及 |
| 媒体 | HTTPS URL、Core 媒体引用、入站媒体复用、内联 Base64；上传媒体支持临时 URL 或共享目录交付 |
| 引用回复 | 支持同会话、同实例的一条引用，附在首条普通消息上（含视频、语音）；首个操作为文件或转发、以及转发节点内引用暂不支持 |
| 合并转发 | 支持自编节点与同会话、同实例的已有消息混排、递归节点、节点内文件及原消息查询 |
| 撤回与编辑 | 支持撤回及撤回事件；消息编辑暂不支持 |
| Markdown 与富文本 | 通用出站 Markdown 和富文本暂不支持；入站 Markdown 可解析，`onebot11.markdown` 扩展发送取决于实现端 |
| 按钮与交互回调 | 暂不支持 |
| 平台命令菜单 | 暂不支持 |
| 事件与动作 | 成员进退群、通知和请求；群管理、好友与加群审批、消息和文件地址查询等平台动作 |

协议端的文件上传、扩展消息段和嵌套转发支持存在差异，详见[已知平台问题](docs/usage.zh-CN.md#已知平台问题)。

## 开发

- [用 `bot.json` 直接运行 OneBot 11](docs/development.zh-CN.md#直接运行适配器)
- [开发与检查](docs/development.zh-CN.md) · [贡献指南](CONTRIBUTING.zh-CN.md)
- [打包与发布](docs/releasing.zh-CN.md)
- [AlonaBot 文档站](https://alonabot.github.io/) · [Core 仓库](https://github.com/AlonaBot/AlonaBot) · [Core 文档索引](https://github.com/AlonaBot/AlonaBot/blob/main/docs/index.md)

许可：[MIT](LICENSE)。[OneBot 标识](https://github.com/botuniverse/onebot/blob/d533f0fca3bd14781d4461776dba8d907d9de253/specs/assets/images/logo.png)由 OneBot Community 提供，以 MIT 许可原样使用；版权声明已保留在 [LICENSE](LICENSE) 中。
