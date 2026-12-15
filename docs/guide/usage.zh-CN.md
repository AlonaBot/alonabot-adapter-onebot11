# OneBot 11 使用与配置

[English](usage.md)

使用 Core v0.6.0 或更高版本，协议主版本为 2。安装入口见 [README](../../README.zh-CN.md)，SDK 与打包器固定到 `go.mod`。

## 配置实例

字段、默认值与适用条件见[配置字段参考](../reference/configuration.zh-CN.md)。

在 Core 的 `adapters.onebot11` 下指定 `package: "alonabot-adapter-onebot11"`，在 `instances` 中配置各实例：

```json
{
  "mode": "forward",
  "ws_url": "ws://127.0.0.1:3001",
  "access_token": "平台端设置的凭证"
}
```

正向连接启动时调用 `get_login_info`。重连后复核账号，账号改变时报告故障；已经写出的业务请求按结果未知返回。实现端应上报数组格式的消息。

反向连接配置如下，实例启动即返回并等待实现端连入：

```json
{"mode":"reverse","self_id":"123456789","access_token":"平台凭证"}
```

实现端连接 `<Core base_url>/plugins/alonabot-adapter-onebot11/ws/<instance_id>`，reverse 的 `access_token` 必须非空。实现端可用 `Authorization: Bearer <access_token>` 或 `access_token` 查询参数鉴权，并携带`X-Self-ID: <self_id>` 和 `X-Client-Role: Universal`。未知实例返回 404，凭证错误返回 401，身份或角色错误返回 403，重复连接返回 409。每次连入均通过 `get_login_info` 复核；离线期间发送与动作返回 `UNAVAILABLE`。正向和反向连接均仅在当前连接通过复核后开放业务请求（含查询与发送）；仅用于复核的 `get_login_info` 可在此之前发出，且仅发往待复核的连接。

## 会话与消息句柄

将 Core 配置中的实例名写在 SID 首段。例如实例 `qq1` 的群 9 是 `qq1:group:9`，私聊 7 是 `qq1:private:7`。旧的 `message.SID("onebot11", "group:9", "")` 改为 `message.SID("qq1", message.ChatGroup, "9", "")`。消息句柄由 `message.Ref(sid, messageID)` 生成，例如 `qq1:group:9/42`。

Core 升级时迁移状态库中的会话记录。若自己的插件或脚本保存了旧 SID 或带 `@实例` 的消息句柄，先从记录中确认原实例，再按新格式改写。旧字符串 `onebot11:group:9` 会指向名为 `onebot11` 的实例。

## 媒体部署

HTTPS URL 直接交给协议端，同实例的入站媒体使用平台文件标识复用。内联来源保留 `base64://`。上传的 `media_ref` 可选两条路径：

- **共享目录**：配置 `"media_dir":{"local":"/Adapter可见目录","remote":"/协议端可见目录"}`。`remote` 省略或留空时沿用 `local`。两个路径映射同一目录；Adapter 写随机文件，协议端通过 `file://` 读取，最后一次使用它的父操作结束后删除，包括失败、取消和结果未知。目录需预先存在，并允许两个进程读写。
- **隔离卷或远程协议端**：省略 `media_dir`，通过 Core 的临时媒体 URL 取件。配置 `media_url_base` 为协议端可达的 Core 地址；留空沿用 Core 配置。取件失败保留平台错误。

入站 image、video、record 和 file 转成 SDK 媒体片段。`url` 为 HTTP/HTTPS 时支持按需读取，调用取消会终止慢取件；文件只有 `file_id` 时保留片段及名称、大小、busid、file_hash，在读取时按来源群/私聊查询地址。其他缺少可读来源的媒体标记 `Unreadable`。完整原文始终保存在 `PlatformPayload`。

## 消息、事件与动作

支持文本、图片、视频、语音、文件、提及、引用、表情、全体提及与合并转发。发送先预检整链，再按顺序执行：连续普通片段合并，视频、语音、文件、转发各自分开。引用放在首条普通消息之前；文件或转发作为首操作时带引用会在请求前拒绝。通用 Markdown、富文本、按钮和文件说明等缺乏直接映射的内容返回 `UNSUPPORTED`。合并转发支持文件及递归节点，深度限制遵循当前协议端返回的错误；纯 node 数组直接提交，正文与子转发混合时先通过 `upload_forward_msg` 上传子资源，再发送父消息。节点文件随原生 `file` 段提交，避免独立文件上传动作产生额外聊天。

`SendResult.PartResults` 包含子资源上传与父消息发送，保留每个物理操作对应的片段索引、平台消息 ID、明确拒绝、结果未知及未尝试状态。中途失败时保留已经成功的回执，整体返回 `PARTIAL`；文件上传和异步响应可以成功且没有消息 ID。撤回按输入顺序调用 `delete_msg`。

`segment` 包提供 `Face`、`JSON`、`XML`、`Music`、`Share`、`Location`、`Contact`、`Empty` 和 `Raw` 载荷，以及 `NewFace`、`AtAll`、`NewJSON`、`NewXML`、`NewMusic`、`NewShare`、`NewLocation`、`RPS`、`Dice`、`Shake`、`NewContact` 构造函数。`Raw.Data` 保存完整 data JSON 字符串，SDK 声明按字符串传输以保留全部字段与数字精度。`onebot11.face` 与 `onebot11.at_all` 支持收发；json、xml、music、share、location、rps、dice、shake、contact、markdown 通过对应声明的 extension 保留完整 `data`，也可交给协议端发送。未知段保存在可收发的 `onebot11.segment` 扩展中。入站 forward 保留平台资源标识，通过 `c.GetSegments[message.ForwardSegment]()` 展开；发送使用 SDK `ForwardItem`。`segment.ForwardRef(id)` 为 OneBot 专有资源引用，Adapter 在发送前自行查询，并按目标重建节点。

### 补拉群聊历史

插件可通过 `history.Pull` 读取群聊历史。NapCat 和 Lagrange.OneBot 提供 `get_group_msg_history` 扩展，具体可用性取决于版本和账号权限。私聊不支持。`history.SupportsPull` 查询实例声明的会话能力；实现端缺少动作时，拉取返回 `errcode.Unsupported`。

将 `NextToken` 原样传给同一会话下一次请求的 `Token`。续页依赖消息中的 `message_seq`。短页、空页或缺少游标时，请检查 `Coverage.Complete`；只有实现端明确告知到头且本页转换成功时才标记完整。遇到错误时也请读取返回页中的有效记录。

### 查询出站格式

适配器提供按目标查询的格式、来源和组合声明。标准字段 Schema 由 SDK `message.StandardFormats` 提供；Adapter 补充平台条件，每个已有扩展都提供用途、同一 Schema 下的载荷例子和原有版本 1。

在 Handler 中调用 `c.GetMessageFormats(c.Session())` 查询格式、平台扩展和组合规则；在后台用 `send.GetMessageFormats(ctx, sid)`。原先调用 `CheckMessage` 的代码可直接发送并处理回执和错误，Core 会在投递前预检。

`Send` 和 `SendTo` 默认直接发送。需要当前会话的回复配置时，用 `c.Reply(content)`，或用 `c.Send(content, send.Options{ReplyConfig: true})` 同时取得回执。

- `text` 仅支持普通文字，带 `entities` 时由 `onebot11.plain_text` 拒绝；标准 `markdown`、`buttons` 由 `onebot11.unsupported_formats` 拒绝。
- 图片、视频、语音的 caption 转成跟随的文本段；文件 caption 和图片 alt 由 `onebot11.media` 拒绝。来源声明为 `https_url`、`media_ref`、`incoming`、`inline_base64`；Core 负责媒体授权与发送时的来源准备，并保留 `platform_file` 供内部交付给 Adapter。
- `onebot11.reply_first` 要求至多一个同目标、同实例的引用，并且首操作为普通消息（包括视频、语音）；文件或转发作为首操作时拒绝，节点内引用同样拒绝。
- `onebot11.forward_nodes` 支持机器人自编节点与同目标、同实例已有消息句柄混排。Agent 自编节点使用机器人账号和昵称；SDK 显式提供的来源与时间仍按既有契约保留。节点允许递归转发和文件，混合正文/子节点时沿用子资源先上传的顺序。

预检复用发送计划，只读检查格式与组合；媒体取件、平台请求、租约、按钮签发和历史均留在各自既有操作。`segment.ForwardRef` 的内容依赖平台查询，结构通过后返回 `unknown`，发送阶段查询并重建；同链其他已知违规仍返回具体错误。最终发送继续执行完整校验并返回平台实际结果。

`onebot11.segment` 的 `Raw.Data` 接收完整 `{type,data}` 对象，其中 `type` 非空、`data` 为对象；Adapter 按原段类型发送，保留扩展字段和整数精度，平台支持情况由响应确定。例如：

```go
raw := message.Extension("onebot11", "onebot11.segment", 1, segment.Raw{
    Data: `{"type":"poke","data":{"type":"1","id":"1"}}`,
})
```

`event` 包提供可直接传给 `p.On` 的类型化事件：`Poke`、`LuckyKing`、`Honor`、`GroupAdmin`、`GroupBan`、`GroupUpload`、`FriendAdd`、`FriendRequest`、`GroupRequest`、`InputStatus`、`Notice`、`Request`，及其类型化载荷。事件名为 `onebot11.<snake_case>`，版本均为 1；末两项的 `Raw` 字段保留未知通知、请求的完整 JSON 原文字符串。未知上报没有群号或用户号时保留账号身份，`Session` 为空。群文件通知按声明提取文件字段，实现端附加字段仍保留在 `PlatformPayload`。标准消息、撤回和成员进退群使用 SDK 标准事件。

普通插件导入 `github.com/AlonaBot/alonabot-adapter-onebot11/client`，独立 client 包只依赖 SDK：

```go
bound, err := client.From(c)
if err != nil {
    return err
}
result, err := bound.GetGroupInfo(client.GetGroupInfoParams{NoCache: true})
if err != nil {
    return err
}
c.Logger().Info("group queried", "name", result.Value.GroupName)
```

类型化方法覆盖群管理、好友和群审批、群/成员/好友/陌生人查询、消息和转发查询、群及私聊文件 URL 查询、戳一戳与点赞。查询的 `Result[T]` 同时保留 `Value` 和完整 JSON `Raw`。`Call("get_msg", params)` 只接受声明的 API 名；Core 继续执行声明范围、实例、权限和父调用检查。业务调用沿用 Handler 的取消与期限。异步动作仍保留响应 `data`，包括对象、数组与 `null`；异步发送标记消息 ID 不可用。

### 设置或清除成员专属头衔

在群消息 Handler 中，通过绑定当前会话的客户端设置成员头衔：

```go
_, err = bound.SetGroupSpecialTitle(client.SetGroupSpecialTitleParams{
    UserID:       "123456789",
    SpecialTitle: "热心群友",
})
if err != nil {
    return err
}
```

将 `SpecialTitle` 设为 `""` 即可清除头衔，群号由当前可信会话提供。省略 `Duration` 时采用 OneBot 11 默认值 `-1`（永久）；显式指定有效期时，传入以秒为单位的整数指针：

```go
duration := int64(3600)
_, err = bound.SetGroupSpecialTitle(client.SetGroupSpecialTitleParams{
    UserID:       "123456789",
    SpecialTitle: "热心群友",
    Duration:     &duration,
})
if err != nil {
    return err
}
```

显式有效期（包括 `0` 和 `-1`）均原样转发，实际生效情况取决于 OneBot 实现端。动作声明为 `onebot11.set_group_special_title`，版本为 1。后端权限不足、动作不受支持等失败会将响应数据和错误详情返回插件。

### 查询提及昵称与引用内容

会话标题取私聊发送者昵称，群名在进程内首次遇到时查询一次，失败记诊断并缓存空结果。入站提及会优先使用事件发送者与已验证的账号昵称，其余通过群成员或陌生人查询补充 `MentionSegment.Display`；同一事件中的重复提及共用查询结果。查询失败记录 `onebot mention display lookup failed`，原消息和提及仍交付。插件也可调用 `GetGroupMemberInfo` 或 `GetStrangerInfo` 按需取得最新资料。每条入站事件的群名、提及昵称和引用发送者查询共用 1 秒预算。保留已取得的结果；未取到的群名和提及显示名留空，未确认发送者的引用不作为 `ToMe` 的依据。事件仍按序交付。

在支持 `GetSegments` 的消息或命令回调中，用它替代 `client.ReadReply` 读取直接引用的正文和媒体。部分内容读取失败时，`Snapshot` 仍保留已读内容。先处理可用内容，再用错误中的片段下标定位失败项。

```go
quotes, err := c.GetSegments[message.ReferenceSegment]()
for _, quote := range quotes {
    if quote.Snapshot != nil {
        c.Logger().Info("quoted message queried", "content", quote.Snapshot.Chain.Text())
    }
}
if err != nil {
    return err
}
```

`client.From` 接收实现 `client.Caller` 的 SDK Context，绑定当前可信实例与会话的动作客户端。

这里 `message` 指 `github.com/AlonaBot/AlonaBot/sdk/message`，`bound` 沿用 `client.From(c)` 的结果。`GetForwardMessage` 的标准响应通过 `Value.Message` 取得 `ForwardNode` 序列：`node.Data.UserID` 使用 `json.Number` 保留十进制字符串或整数 ID 的精度，`Nickname` 保存昵称，`Content` 保留消息段数组或 CQ 码字符串的原始 JSON。SnowLuma 的 `messages` 响应继续通过 `Value.Messages` 取得类型化消息；两种响应的完整原文和扩展字段均保留在 `Raw`。

### 节点、Markdown 与显式文本转换

```go
forwards, err := c.GetSegments[message.ForwardSegment]()
```

查询同时支持标准 `message: []ForwardNode` 和 SnowLuma `messages: []Message`；节点中的 CQ 字符串仅在查询入口解析。查询中的旧式 XML 转发卡片按资源 ID 展开；卡片缺少资源 ID 时保留原段并返回带路径的错误。资源 ID 与消息 ID 分开使用；展开成功的节点使用 Chain，原消息引用 ID 由原始查询保留。发送者、时间和整数精度保持原值。子资源与消息引用递归展开，循环错误包含具体节点路径，合法的重复兄弟节点保留。Adapter 在节点失败后继续读取后续节点，`GetSegments` 在 `Items` 中保留已读节点，同时返回具体错误。SDK 返回的媒体由 Core 按当前调用授权。`GetMessage`、`GetForwardMessage` 继续提供 `Result[T]{Value, Raw}` 原始查询能力。

Adapter 按消息 ID 读取原消息时，在展开正文和媒体前核对 `get_msg` 返回的 `message_id`、`message_type` 与当前会话。群聊还要求 `group_id` 匹配；私聊按实际 `sender.user_id` 核对对端，机器人发出的私聊消息需要实现端提供 `target_id`。缺少归属字段或目标不符会返回具体错误。

```go
groupFile, err := bound.GetGroupFileURL(client.GetGroupFileURLParams{FileID: fileID})
privateFile, err := bound.GetPrivateFileURL(client.GetPrivateFileURLParams{FileID: fileID, FileHash: fileHash})
```

文件查询的目标来自当前可信会话。群文件可通过 `BusID: &busID` 传入业务编号；两个方法均保留完整响应及错误。

入站 markdown 的 `data.markdown` 或 `data.content` 文本映射为通用 `message.MarkdownSegment`，模板字段继续保存在 `onebot11.markdown` 扩展和事件 `PlatformPayload`。显式调用 `md.PlainText()` 可得到可发送的普通文本。旧代码中的 Markdown 格式字段改用 `message.Markdown(text)`；普通文本使用 `message.Text(text)`。

```go
md := message.Markdown("**标题**\n正文")
plain := md.PlainText()
buttonText := client.ButtonsText(buttons)
sentences := client.SplitSentences(text)
```

`ButtonsText` 保留标签和 URL，并给回调按钮添加「无法交互」提示。`SplitSentences` 一次性按句末标点或换行切分，连接全部结果可还原原文；发送仍使用既有 `Send` / `Stream`。

## 已知平台问题

SnowLuma v2.4.2 的实测记录显示，接收端可能将部分嵌套资源返回为 `m_resid=""` 的 XML，导致对应正文与子节点缺失。此时 `GetSegments[message.ForwardSegment]()` 同时返回仍可读的节点和读取错误。该协议端问题影响部分群聊反向发送及混合正文/子转发的完整读取。

协议字段依据 [OneBot 11 消息段](https://github.com/botuniverse/onebot-11/blob/master/message/segment.md)和[公开 API](https://github.com/botuniverse/onebot-11/blob/master/api/public.md)，上传文件、poke 和 markdown 的具体支持取决于实现端响应。

[开发与验证](../agent/development/README.zh-CN.md) · [打包与发布](../agent/releasing.zh-CN.md)
