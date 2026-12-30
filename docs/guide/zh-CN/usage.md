# OneBot 11 日常使用

[English](../en/usage.md) · [文档索引](../../README.md)

账号尚未连通时，请先[跑通第一条消息](quickstart.md)。本页用于查询功能及插件中的操作方式。

## 配置实例

正向、反向配置示例见[场景配置](configuration.md)。

## 会话与消息句柄

将 Core 配置中的实例名写在 SID 首段。例如实例 `qq1` 的群 9 是 `qq1:group:9`，私聊 7 是 `qq1:private:7`。旧的 `sdkmessage.SID("onebot11", "group:9", "")` 改为 `sdkmessage.SID("qq1", sdkmessage.ChatGroup, "9", "")`。消息句柄由 `sdkmessage.Ref(sid, messageID)` 生成，例如 `qq1:group:9/42`。

Core 升级时迁移状态库中的会话记录。若自己的插件或脚本保存了旧 SID 或带 `@实例` 的消息句柄，先从记录中确认原实例，再按新格式改写。旧字符串 `onebot11:group:9` 会指向名为 `onebot11` 的实例。

## 媒体部署

临时 URL、共享目录及入站读取见[媒体部署](deployment.md#媒体部署)。

## 消息、事件与动作

支持文本、图片、视频、语音、文件、提及、引用、表情、全体提及与合并转发。发送先预检整链，再按顺序执行：连续普通片段合并，视频、语音、文件、转发各自分开。引用放在首条普通消息之前；文件或转发作为首操作时带引用会在请求前拒绝。通用 Markdown、富文本、按钮和文件说明等缺乏直接映射的内容返回 `UNSUPPORTED`。合并转发支持文件及递归节点，深度限制遵循当前协议端返回的错误；纯 node 数组直接提交，正文与子转发混合时先通过 `upload_forward_msg` 上传子资源，再发送父消息。节点文件随原生 `file` 段提交，避免独立文件上传动作产生额外聊天。

`SendResult.PartResults` 包含子资源上传与父消息发送，保留每个物理操作对应的片段索引、平台消息 ID、明确拒绝、结果未知及未尝试状态。中途失败时保留已经成功的回执，整体返回 `PARTIAL`；文件上传和异步响应可以成功且没有消息 ID。撤回按输入顺序调用 `delete_msg`，只有同步成功才确认撤回。异步回执记为结果未知，后续条目保持未尝试。

从 `github.com/AlonaBot/alonabot-adapter-onebot11/message` 导入 `message`，将 SDK 消息包命名为 `sdkmessage`。可直接调用 `Face`、`AtAll`、`JSON`、`XML`、`Music`、`CustomMusic`、`Share`、`Location`、`Contact`、`RPS`、`Dice`、`Shake`、`ForwardRef`、`Raw`。`Music` 接收曲库名和曲目 ID，`CustomMusic` 接收链接、音频地址、标题、简介和封面地址，后两项可传空字符串。

`onebot11.face` 与 `onebot11.at_all` 支持收发；json、xml、music、share、location、rps、dice、shake、contact、markdown 通过对应声明的 extension 保留完整 `data`，也可交给协议端发送。未知段保存在可收发的 `onebot11.segment` 扩展中。入站 forward 保留平台资源标识，通过 `c.GetSegments[sdkmessage.ForwardSegment]()` 展开；发送使用 SDK `ForwardItem`。`message.ForwardRef(id)` 为 OneBot 专有资源引用，Adapter 在发送前自行查询，并按目标重建节点。

### 查询群聊历史

插件在群聊中调用 `action.GetGroupMessageHistory` 可读取当前群的一页消息。群号由 Core 提供的会话确定。查询需要实现端支持 `get_group_msg_history` 且账号有读取权限。私聊或实现端缺少该动作时返回 `errcode.Unsupported`。

首页将 `GetGroupMessageHistoryParams.MessageID` 留空，读取最新消息。`Count` 为 0 时使用实现端默认条数。续页时，在 `MessageHistory.Messages` 中按 `Time` 找到最早的消息，将它的 `MessageID` 转成十进制字符串传给下一次调用。消息 ID 可为负数，大小与时间先后无关。

成功时，`MessageHistory.AlonaBotMessageRefs`（`alonabot_message_refs`）按行序列出完整句柄。通过每行的 `MessageRef`（`message_ref`）关联消息，缺少 ID 的行没有句柄。适配器将十进制字符串消息 ID 转为精确整数，保留其他扩展字段。若实现端返回其他群或私聊的消息，整页查询失败。仅在调用成功时使用句柄，失败时 `CallRaw` 可保留实现端返回的错误对象。

下一页可能包含起点消息。按消息 ID 去重，遇到没有新消息的页面就停止。需要实现端额外字段时，使用 `GetGroupMessageHistoryDef.CallRaw` 读取原始结果。


### 查询出站格式

适配器提供按目标查询的格式、来源和组合声明。标准字段 Schema 由 SDK `sdkmessage.StandardFormats` 提供；Adapter 补充平台条件，每个已有扩展都提供用途、同一 Schema 下的载荷例子和原有版本 1。

在 Handler 中调用 `c.MessageFormats(c.Session())` 查询格式、平台扩展和组合规则；在后台用 `send.MessageFormats(ctx, sid)`。原先调用 `CheckMessage` 的代码可直接发送并处理回执和错误，Core 会在投递前预检。

`Send` 和 `SendTo` 默认直接发送。需要当前会话的回复配置时，用 `c.Reply(content)`，或用 `c.Send(content, send.Options{ReplyConfig: true})` 同时取得回执。

- `text` 仅支持普通文字，带 `entities` 时由 `onebot11.plain_text` 拒绝；标准 `markdown`、`buttons` 由 `onebot11.unsupported_formats` 拒绝。
- 图片、视频、语音的 caption 转成跟随的文本段；文件 caption 和图片 alt 由 `onebot11.media` 拒绝。来源声明为 `https_url`、`media_ref`、`incoming`、`inline_base64`；Core 负责媒体授权与发送时的来源准备，并保留 `platform_file` 供内部交付给 Adapter。
- `onebot11.reply_first` 要求至多一个同目标、同实例的引用，并且首操作为普通消息（包括视频、语音）；文件或转发作为首操作时拒绝，节点内引用同样拒绝。
- `onebot11.forward_nodes` 支持机器人自编节点与同目标、同实例已有消息句柄混排。Agent 自编节点使用机器人账号和昵称；SDK 显式提供的来源与时间仍按既有契约保留。节点允许递归转发和文件，混合正文/子节点时沿用子资源先上传的顺序。

预检复用发送计划，只读检查格式与组合；媒体取件、平台请求、租约和按钮签发均留在各自既有操作。`message.ForwardRef` 的内容依赖平台查询，结构通过后返回 `unknown`，发送阶段查询并重建；同链其他已知违规仍返回具体错误。最终发送继续执行完整校验并返回平台实际结果。

`onebot11.segment` 的 `RawPayload.Data` 接收完整 `{type,data}` 对象，其中 `type` 非空、`data` 为对象；Adapter 按原段类型发送，保留扩展字段和整数精度，平台支持情况由响应确定。例如：

```go
raw := message.Raw("poke", `{"type":"1","id":"1"}`)
```

`event` 包提供可直接传给 `p.On` 的类型化事件：`Poke`、`LuckyKing`、`Honor`、`GroupAdmin`、`GroupBan`、`GroupUpload`、`FriendAdd`、`FriendRequest`、`GroupRequest`、`InputStatus`、`Notice`、`Request`，及其类型化载荷。事件名为 `onebot11.<snake_case>`，版本均为 1；`Notice` 和 `Request` 的 `Raw` 字段保留可定位会话的未知通知或请求。没有群号或用户号时改投递 `AccountNotice` 和 `AccountRequest`，仍保留账号身份和 JSON 原文，使用 `p.OnAccount` 订阅。群文件通知按声明提取文件字段，实现端附加字段仍保留在 `PlatformPayload`。标准消息、撤回和成员进退群使用 SDK 标准事件。

插件只需导入 `github.com/AlonaBot/alonabot-adapter-onebot11/action`。带类型动作默认使用当前可信会话：

```go
group, err := action.GetGroupInfo(c, action.GetGroupInfoParams{NoCache: true})
if err != nil {
    return err
}
slog.Info("group queried", "name", group.GroupName)
```

另选已获准的会话时，用 `action.OneBot11.Client(c).To(sid)` 代替 `c`。要拿到原始响应，用 `action.GetGroupInfoDef.CallRaw(c, params)`，同时检查 `Value`、`Raw` 和返回错误。Core 仍按当前父调用、动作版本、实例、会话和权限核验。异步动作可返回对象、数组或 `null`；异步发送单独标记消息 ID 不可用。

### 给消息贴表情

传入当前会话的 SDK Context 和平台消息 ID。每次添加一个 QQ 表情；同一消息需要多个表情时，按不同编号逐次调用：

```go
for _, id := range []string{"76", "128077"} {
    if _, err := action.AddReaction(c, action.AddReactionParams{MessageID: messageID, EmojiID: id}); err != nil {
        return err
    }
}
```

这使用 [`set_msg_emoji_like` 扩展](https://napneko.pages.dev/develop/api/doc#set-msg-emoji-like-设置表情回复)，并非 OneBot 11 标准动作。NapCat 成功回执包含 `result: true`；SnowLuma 仅支持群消息，成功时返回 `data: null`，适配器在同一连接上核对 `get_version_info` 后才接受该回执。SnowLuma 兼容性已用模拟端验证，未连接真实 QQ 账号；其他实现、账号与表情编号的支持情况可能不同。适配器在添加前核对消息是否属于绑定会话。各次调用独立，后续失败不会回滚已添加的表情，也不会自动重试。

`action.RemoveReaction(c, action.RemoveReactionParams{MessageID: messageID, EmojiID: "76"})` 只撤销自己的回应，使用相同的归属校验、确认和不重试规则。群内调用 `action.GetReactionUsers(c, action.GetReactionUsersParams{MessageID: messageID, EmojiID: "76"})` 经 `get_emoji_likes` 读取 `Users`。先检查错误，不能把失败当作无人回应。NapCat 可能限制条数，SnowLuma 可能返回缓存；列表不能证明独占或回应顺序。

沿用 `event.Notice` 订阅，对 `event.GenericPayload` 调用 `ReactionChanged()`。非表情通知返回 `nil, nil`，群号缺失、无效或方向不明确时返回错误。成功时 `Added` 统一 NapCat 的 `is_add` 和 SnowLuma 的 `sub_type`；遍历 `Likes` 读取表情编号，操作者从 SDK 事件读取，可能缺失。

### 查询私聊历史

在私聊中调用 `action.GetFriendMessageHistory(c, action.GetFriendMessageHistoryParams{Count: 20})`，只读取当前对端。首屏省略 `MessageID`。续页选择本页时间最早且能通过 `get_msg` 核验归属的消息，传入非零平台 ID（可为负）。适配器同时发送 NapCat 的 `message_seq`（字符串）和 SnowLuma 的 `message_id`（整数），沿用各端默认方向。起点可能重复，按 ID 去重；没有新消息或没有可核验的起点时停止。

NapCat v4.18.42 的 `get_friend_msg_history` 和 `get_msg` 不提供自发消息的 `target_id`。**续页请选对方发来的消息**，不能用这类自发消息作起点。读取历史页时，适配器已用当前会话的 `user_id` 限定对端；只有在原连接上通过 `get_version_info` 确认是 `NapCat.Onebot`，且自发消息的 `sender.user_id`、`user_id`、`self_id` 都是登录账号，才允许缺少 `target_id`。此例外不适用于 `get_msg`。

私聊消息的 `group_id: null` 等同于未提供。群临时会话（`sub_type: "group"`、`temp_source: 0`）可以带来源群号，仍按私聊双方核验。整页核验通过才返回消息和 `MessageRef`；身份冲突或无法核实时整页报错，不返回私聊原文。仅用模拟端验证，未连接真实 QQ。

### 设置或清除成员专属头衔

在群消息 Handler 中，使用当前会话的 SDK Context 设置成员头衔：

```go
_, err = action.SetGroupSpecialTitle(c, action.SetGroupSpecialTitleParams{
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
_, err = action.SetGroupSpecialTitle(c, action.SetGroupSpecialTitleParams{
    UserID:       "123456789",
    SpecialTitle: "热心群友",
    Duration:     &duration,
})
if err != nil {
    return err
}
```

显式有效期（包括 `0` 和 `-1`）均原样转发，实际生效情况取决于 OneBot 实现端。动作声明为 `onebot11.set_group_special_title`，版本为 1。后端权限不足、动作不受支持等失败会将响应数据和错误详情返回插件。

### Agent 使用平台动作

以下限制只约束 Agent，插件直接调用动作不受影响。

- 查询动作默认允许 Agent 使用，其余动作默认禁用，由管理员在 WebUI 的「配置文件 → 工具」中启用。
- 禁言、踢人、改名片、改群名和设置头衔，要求发起用户是当前群的管理员或 Core 管理员。
- 设置群管理员、退群、处理好友和加群申请，以及查询好友列表和群列表，只限 Core 管理员。

### 查询提及昵称与引用内容

会话标题取私聊发送者昵称，群名在进程内首次遇到时查询一次，失败记诊断并缓存空结果。入站提及会优先使用事件发送者与已验证的账号昵称，其余通过群成员或陌生人查询补充 `MentionSegment.Display`；同一事件中的重复提及共用查询结果。查询失败记录 `onebot mention display lookup failed`，原消息和提及仍交付。插件也可调用 `GetGroupMemberInfo` 或 `GetStrangerInfo` 按需取得最新资料。每条入站事件的群名、提及昵称和引用发送者查询共用 1 秒预算。保留已取得的结果；未取到的群名和提及显示名留空，未确认发送者的引用不作为 `ToMe` 的依据。事件仍按序交付。

在支持 `GetSegments` 的消息或命令回调中，用 `GetSegments` 读取直接引用的正文和媒体。部分内容读取失败时，`Snapshot` 仍保留已读内容。先处理可用内容，再用错误中的片段下标定位失败项。

```go
quotes, err := c.GetSegments[sdkmessage.ReferenceSegment]()
for _, quote := range quotes {
    if quote.Snapshot != nil {
        slog.Info("quoted message queried", "segment_count", len(quote.Snapshot.Chain))
    }
}
if err != nil {
    return err
}
```

这里 `sdkmessage` 指 `github.com/AlonaBot/AlonaBot/sdk/message`，`c` 为当前 SDK Context。`GetForwardMessage` 的标准响应通过 `.Message` 取得 `ForwardNode` 序列：`node.Data.UserID` 使用 `json.Number` 保留十进制字符串或整数 ID 的精度，`Nickname` 保存昵称，`Content` 保留消息段数组或 CQ 码字符串的原始 JSON。SnowLuma 的 `messages` 响应继续通过 `.Messages` 取得类型化消息；两种响应的完整原文和扩展字段均保留在 `Raw`。

### 节点、Markdown 与显式文本转换

```go
forwards, err := c.GetSegments[sdkmessage.ForwardSegment]()
```

查询同时支持标准 `message: []ForwardNode` 和 SnowLuma `messages: []Message`；节点中的 CQ 字符串仅在查询入口解析。查询中的旧式 XML 转发卡片按资源 ID 展开；卡片缺少资源 ID 时保留原段并返回带路径的错误。资源 ID 与消息 ID 分开使用；展开成功的节点使用 Chain，原消息引用 ID 由原始查询保留。发送者、时间和整数精度保持原值。子资源与消息引用递归展开，循环错误包含具体节点路径，合法的重复兄弟节点保留。Adapter 在节点失败后继续读取后续节点，`GetSegments` 在 `Items` 中保留已读节点，同时返回具体错误。SDK 返回的媒体由 Core 按当前调用授权。通过 `GetMessageDef.CallRaw` 或 `GetForwardMessageDef.CallRaw` 同时获取类型化结果和原始 JSON。

Adapter 按消息 ID 读取原消息时，在展开正文和媒体前核对 `get_msg` 返回的 `message_id`、`message_type` 与当前会话。群聊还要求 `group_id` 匹配；私聊按实际 `sender.user_id` 核对对端，机器人发出的私聊消息需要实现端提供 `target_id`。缺少归属字段或目标不符会返回具体错误。

```go
groupFile, err := action.GetGroupFileURL(c, action.GetGroupFileURLParams{FileID: fileID})
privateFile, err := action.GetPrivateFileURL(c, action.GetPrivateFileURLParams{FileID: fileID, FileHash: fileHash})
```

文件查询的目标来自当前可信会话。群文件可通过 `BusID: &busID` 传入业务编号；需要完整响应及错误时使用相应的 `Def.CallRaw`。

入站 markdown 的 `data.markdown` 或 `data.content` 文本映射为通用 `sdkmessage.MarkdownSegment`，模板字段继续保存在 `onebot11.markdown` 扩展和事件 `PlatformPayload`。显式调用 `md.PlainText()` 可得到可发送的普通文本。旧代码中的 Markdown 格式字段改用 `sdkmessage.Markdown(text)`；普通文本使用 `sdkmessage.Text(text)`。

```go
md := sdkmessage.Markdown("**标题**\n正文")
plain := md.PlainText()
buttonText := action.ButtonsText(buttons)
sentences := action.SplitSentences(text)
```

`ButtonsText` 保留标签和 URL，并给回调按钮添加「无法交互」提示。`SplitSentences` 一次性按句末标点或换行切分，连接全部结果可还原原文；发送仍使用既有 `Send` / `Stream`。

## 当前群成员与荣誉

`action.GetGroupShutList(c, action.GetGroupShutListParams{})` 返回成员编号、昵称和禁言到期时间（Unix 秒）。Agent 调用需群管理员或 Core 管理员权限。`action.GetGroupHonorInfo(c, action.GetGroupHonorInfoParams{Type: "all"})` 查询群荣誉，未设置当前龙王时 `CurrentTalkative` 为 `nil`。NapCat 可能在上游读取失败时返回空列表，不能据此认定群内无人被禁言或获得荣誉。

在现有 `event.Notice` 回调中调用 `payload.GroupCard()` 读取 `group_card`。其他通知返回 `(nil, nil)`；名片可清空，`CardNew` 为空字符串与字段缺失不同。不额外分发第二条事件。

## 当前群文件

`c` 提供可信群会话。先核实 `folderID`、`fileID` 和上传人，同名文件按目录与 ID 区分。`useLink` 代表调用方处理临时链接的函数。链接过期后重新取址。

| OneBot 11 | Effect | Params |
| --- | --- | --- |
| `get_group_file_system_info` | ReadOnly | `{}` |
| `get_group_root_files` | ReadOnly | `{"file_count":100}` |
| `get_group_files_by_folder` | ReadOnly | `{"folder_id":"d"}` |
| `create_group_file_folder` | Write | `{"name":"test"}` |
| `delete_group_folder` | Destructive | `{"folder_id":"d"}` |
| `delete_group_file` | Destructive | `{"file_id":"f","busid":102}` |
| `move_group_file` | Write | `{"file_id":"f","current_parent_directory":"/","target_parent_directory":"d"}` |
| `rename_group_file` | Write | `{"file_id":"f","current_parent_directory":"d","new_name":"notes.txt"}` |

`action.MoveGroupFile` 和 `action.RenameGroupFile` 仅使用当前群和当前协议端的标识，根目录填 `/`。Agent 调用需群管理员或 Core 管理员权限。移动前在同一连接核对实现端，未知实现不试写。SnowLuma 移动成功可返回 `null`，NapCat 移动和两端重命名均要求 `ok: true`。未确认时先查目录，不自动重发。

```go
quota, err := action.GetGroupFileSystemInfo(c, action.GetGroupFileSystemInfoParams{})
if err != nil { return err }
root, err := action.GetGroupRootFiles(c, action.GetGroupRootFilesParams{FileCount: 100})
if err != nil { return err }
slog.Info("group files", "total", *quota.FileCount, "folders", len(root.Folders))
listing, err := action.GetGroupFilesByFolder(c, action.GetGroupFilesByFolderParams{FolderID: folderID})
if err != nil { return err }
for _, file := range listing.Files {
    if file.FileID == fileID {
        link, err := action.GetGroupFileURL(c, action.GetGroupFileURLParams{FileID: file.FileID, BusID: file.BusID})
        if err != nil { return err }
        return useLink(link.URL)
    }
}
return fmt.Errorf("file %q missing from returned entries", fileID)
```

以下写操作需分别授权。示例清理刚创建的测试目录，再删除已核实的测试文件 `file`。非空目录可能连同内容被删除。普通文件发送 `c.Send(sdkmessage.File(src, name))` 沿用 `upload_group_file`，上传后重查根目录核实 ID。

```go
created, err := action.CreateGroupFileFolder(c, action.CreateGroupFileFolderParams{Name: "test"})
if err != nil { return err }
if created == nil || created.GroupItem.FolderInfo.FolderID == "" {
    return fmt.Errorf("missing created folder ID")
}
_, err = action.DeleteGroupFolder(c, action.DeleteGroupFolderParams{FolderID: created.GroupItem.FolderInfo.FolderID})
if err != nil { return err }
_, err = action.DeleteGroupFile(c, action.DeleteGroupFileParams{FileID: file.FileID, BusID: file.BusID})
return err
```

[NapCat v4.18.42](https://github.com/XingYunStar/NapCatQQ/tree/v4.18.42/packages/napcat-onebot/action/go-cqhttp) · [SnowLuma v2.4.2](https://github.com/XingYunStar/snowluma/blob/v2.4.2/packages/core/src/bridge/apis/group-file.ts#L683-L765)

两端均未返回结束标记。NapCat 从头请求，默认 50 项，可增加 `file_count` 后按 ID 去重。SnowLuma 内部分页，每页 20 项，最多 200 页。请对照已知清单，无法确认时说明列表可能不完整。缺少数组会报错，`Def.CallRaw` 保留部分数据和错误。SnowLuma 删除成功可返回 `null`。若返回 `successFileIdList` 数组，其中须包含请求的 `file_id`，否则结果未知。异步回执需查证结果再决定后续操作。

## 平台能力

| 能力 | 支持情况 |
| --- | --- |
| 会话类型 | 私聊、群聊；频道和话题暂不支持 |
| [群聊历史](#查询群聊历史) | `GetGroupMessageHistory` 仅支持群聊，需实现端提供 `get_group_msg_history` |
| 收发消息 | 普通文本、图片、视频、语音、文件、提及、OneBot 表情、全体提及 |
| 媒体 | HTTPS URL、Core 媒体引用、入站媒体复用、内联 Base64；上传媒体支持临时 URL 或共享目录交付 |
| 引用回复 | 支持同会话、同实例的一条引用，附在首条普通消息上（含视频、语音）；首个操作为文件或转发、以及转发节点内引用暂不支持 |
| 合并转发 | 支持自编节点与同会话、同实例的已有消息混排、递归节点、节点内文件及原消息查询 |
| 撤回与编辑 | 支持撤回及撤回事件；消息编辑暂不支持 |
| Markdown 与富文本 | 通用出站 Markdown 和富文本暂不支持；入站 Markdown 可解析，`onebot11.markdown` 扩展发送取决于实现端 |
| 按钮与交互回调 | 暂不支持 |
| 平台命令菜单 | 暂不支持 |
| 事件与动作 | 成员进退群、通知和请求；群管理、好友与加群审批、消息和文件地址查询等平台动作 |

## 已知平台问题

见[SnowLuma 已知问题记录](deployment.md#已知平台问题)。

协议字段依据 [OneBot 11 消息段](https://github.com/botuniverse/onebot-11/blob/master/message/segment.md)和[公开 API](https://github.com/botuniverse/onebot-11/blob/master/api/public.md)，上传文件、poke 和 markdown 的具体支持取决于实现端响应。

## 群精华和公告

以下 `action` 动作只操作当前群。写操作声明 `ChatAdmin` 或 `Admin` 权限，机器人账号还需有对应的 QQ 权限。

- `GetEssenceMessageList` 查询精华列表。`SetEssenceMessage` 和 `DeleteEssenceMessage` 使用 `EssenceMessageParams{MessageID: "-42"}` 设置或取消精华，不撤回消息。适配器在同一连接上先用 `get_msg` 核对消息 ID 和群号；无法核验的临时精华 ID 不能用于写操作。
- 订阅 `event.Notice`，调用 `payload.Essence()` 读取 `add` 或 `delete`、原发送者和操作者。其他通知返回 `nil, nil`，畸形精华通知返回错误。只解码实际收到的变更，不推断未上报的取消事件。
- `GetGroupNotice` 查询公告。`SendGroupNotice` 仅接受非空文本，不引导修改名片、不弹窗、不要求确认。`DeleteGroupNotice` 使用列表返回的 `notice_id`，不是消息 ID。

查询要求返回数组。只有上述四个写操作在同步 `status: "ok"`、`retcode: 0` 时允许省略 `data` 或返回 `null`。对象回执接受布尔 `result` 或整型 `result` / `errCode`，`false` 或任一非零码表示失败。未确认时请先查询列表，不要直接重发。

先检查动作错误，再读取 `*GroupContentReceipt`。省略的成功 `data` 统一返回 JSON `null`，失败时可用对应的 `Def.CallRaw` 查看原始回执对象。以上扩展对照 NapCat v4.18.42 和 SnowLuma v2.4.2 源码，仅在模拟端验证；精华动作的原生整型回执未经真实 QQ 验证。
