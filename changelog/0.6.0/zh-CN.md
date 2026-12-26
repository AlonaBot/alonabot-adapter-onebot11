# 0.6.0 - 2026-12-26

## 新增

- 可以给消息添加表情回应，动作为 `onebot11.add_reaction`。SnowLuma 只支持群聊。 ([#41](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/41))
- 可以读取群消息历史，动作为 `get_group_msg_history`。Agent 默认可以使用，不需要时可在配置文件中改为确认或拒绝。 ([#54](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/54))
- 账号断线时显示重连状态和原因。反向连接在实现端接入前显示「重连中」。 ([#47](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/47))
- QQ 语音转换为 MP3 后提供，支持语音的模型和常用程序可以直接读取。协议端无法转换时，仍提供原始格式。 ([#57](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/57))

## 变更

- **需要 Core v0.7.0**：使用组件协议 3.0，须与 Core 和其他组件一起升级。升级前请备份数据；旧版 Core 不能加载本版本，新版 Core 也不能加载旧包。 ([#42](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/42), [#53](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/53))
- 公开包 `client` 改名为 `action`，`segment` 改名为 `message`，构造函数直接接收参数，例如 `message.Face("14")`。无会话的通知和请求改用 `OnAccount` 订阅。引用这些包的 Go 插件需要修改，配置和已有数据不变。 ([#42](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/42), [#44](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/44), [#51](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/51))
- 使用 Go 1.27.5 构建，包含上游对标准库的安全修复。
- 缩小组件图标尺寸与文件体积（由 1024×1024 / 89 KB 降至 256×256 / 14 KB），加快 WebUI 组件列表加载。 ([#59](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/59))

## 修复

- 收到以 Base64 上报的大图片不再使适配器退出，图片、语音、视频和文件都可以正常读取。 ([#49](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/49))
- 用 `mface` 上报的商城表情按图片接收，机器人可以看到内容。 ([#55](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/55))
- 消息中有一个片段异常时，其余内容照常送达，不再丢弃整条消息。 ([#50](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/50))
- 服务器分段返回附件时不再提前截断。 ([#52](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/52))
- 查询群名、昵称或引用发送者较慢时，消息照常按顺序交付。 ([#36](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/36))
- `ws_url` 和 `self_id` 按连接模式标为必填，添加账号时不再漏填。 ([#46](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/46))
- 补全全部平台动作的参数说明并修正标签，使模型调用工具时能看到各参数的格式、来源和含义。 ([#58](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/58))
