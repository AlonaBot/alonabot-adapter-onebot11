---
name: alonabot-platform-api
description: 修改 OneBot 11 正反向 WebSocket、鉴权、echo 回执、消息段、事件、合并转发、群历史、戳一戳、表情回应或文件接口时使用。
---

# 修改 OneBot 11 平台接口

标准动作、事件和消息段以 [OneBot 11 规范](https://github.com/botuniverse/onebot-11/blob/master/README.md#内容目录)为准，扩展动作和实际返回先查目标实现端对应版本的文档。遇到差异，保留标准路径，按该版本的回执和[实测记录](../../../docs/guide/zh-CN/deployment.md#已知平台问题)限定兼容范围，保留可读结果和错误。

## 按任务查官方文档

| 要改什么 | 官方文档 | 本仓代码 |
| --- | --- | --- |
| 正向拨号、反向接入与鉴权 | [正向 WS](https://github.com/botuniverse/onebot-11/blob/master/communication/ws.md) · [反向握手](https://github.com/botuniverse/onebot-11/blob/master/communication/ws-reverse.md#连接请求) · [鉴权](https://github.com/botuniverse/onebot-11/blob/master/communication/authorization.md) · [LLOneBot 后续项目 Lucky Lillia 的 OneBot 11 配置](https://luckylillia.com/guide/config#onebot-11luckylillia-devplugin-onebot11) | [拨号与鉴权](../../../internal/client/endpoint.go) · [反向接入](../../../internal/instance/reverse.go) · [重连](../../../internal/instance/lifecycle.go) |
| 账号与目标 ID | [get_login_info](https://github.com/botuniverse/onebot-11/blob/master/api/public.md#get_login_info-获取登录号信息) · [群消息字段](https://github.com/botuniverse/onebot-11/blob/master/event/message.md#群消息) | [登录](../../../internal/instance/onebot11.go) · [账号过滤](../../../internal/instance/inbound.go) · [目标](../../../internal/protocol/target.go) |
| 动作、echo 与回执 | [WS 调用](https://github.com/botuniverse/onebot-11/blob/master/communication/ws.md#api-接口) · [响应](https://github.com/botuniverse/onebot-11/blob/master/communication/http.md#响应) | [公开动作](../../../action/action.go) · [注册](../../../internal/outbound/action/register.go) · [分流](../../../internal/instance/connection.go) · [配对与解码](../../../internal/client/session.go) |
| 消息段收发 | [数组格式](https://github.com/botuniverse/onebot-11/blob/master/message/array.md#消息段数组) · [消息段类型](https://github.com/botuniverse/onebot-11/blob/master/message/segment.md) | [入站](../../../internal/protocol/message.go) · [公开声明](../../../message/definition.go) · [出站](../../../internal/outbound/extension_segment.go) |
| 消息、通知与请求 | [消息](https://github.com/botuniverse/onebot-11/blob/master/event/message.md) · [群内戳一戳](https://github.com/botuniverse/onebot-11/blob/master/event/notice.md#群内戳一戳) · [请求](https://github.com/botuniverse/onebot-11/blob/master/event/request.md) | [标准事件](../../../internal/inbound/normalize.go) · [扩展分类](../../../internal/inbound/extension_event.go) · [字段投影](../../../internal/inbound/extension_fields.go) · [公开载荷](../../../event/event.go) |
| 合并转发查询与发送 | [get_forward_msg](https://github.com/botuniverse/onebot-11/blob/master/api/public.md#get_forward_msg-获取合并转发消息) · [自定义节点](https://github.com/botuniverse/onebot-11/blob/master/message/segment.md#合并转发自定义节点) · [SnowLuma 2.4.2 SDK 的「合并转发中的自定义引用」](https://unpkg.com/@snowluma/sdk@2.4.2/README.md) · [Lagrange.OneBot 构造转发](https://lagrange-onebot.apifox.cn/236981861e0) | [递归读取](../../../internal/inbound/forward/reader.go) · [CQ 与 XML](../../../internal/inbound/forward/content.go) · [节点上传](../../../internal/outbound/forward_send.go) · [父消息](../../../internal/outbound/send.go) |
| 群历史与文件扩展 | [NapCat 兼容表](https://napcat.napneko.icu/develop/#go-cqhttp-api) · [Lagrange.OneBot 群历史](https://lagrange-onebot.apifox.cn/236981748e0) | [动作定义](../../../action/action.go) · [起点参数](../../../internal/outbound/action/dispatch.go) · [不支持判定](../../../internal/protocol/history.go) · [文件取址](../../../internal/client/media.go) |
| 戳一戳与表情回应 | NapCat [群戳](https://napneko.pages.dev/develop/api/doc#group-poke-群聊戳一戳) · [私戳](https://napneko.pages.dev/develop/api/doc#friend-poke-私聊戳一戳) · [表情回复](https://napneko.pages.dev/develop/api/doc#set-msg-emoji-like-设置表情回复) · [Lagrange.OneBot 群回应](https://lagrange-onebot.apifox.cn/236981369e0) | [参数](../../../action/params.go) · [戳一戳路由](../../../internal/outbound/action/poke.go) · [回应确认](../../../internal/outbound/action/reaction.go) |
| 媒体来源与群文件通知 | [图片来源](https://github.com/botuniverse/onebot-11/blob/master/message/segment.md#图片) · [群文件上传](https://github.com/botuniverse/onebot-11/blob/master/event/notice.md#群文件上传) | [入站来源](../../../internal/protocol/message.go) · [读取](../../../internal/instance/media.go) · [发送取件](../../../internal/outbound/prepare.go) |

## 容易出错的地方

1. **连接与身份**。正向配置令牌后发 `Authorization: Bearer …`，连接兼有动作和事件的 `/`，单连 `/api` 会漏上报，单连 `/event` 无法复核登录。反向[先校验 Bearer 凭证](../../../internal/client/endpoint.go)，仅在 `Authorization` 为空时读 `access_token`。`X-Client-Role` 须为 `Universal`，`X-Self-ID` 须匹配配置，否则返回 403。[握手后](../../../internal/instance/reverse.go)还要用 `get_login_info` 复核，账号不符会断开。
2. **请求配对**。[本仓发十进制字符串 echo](../../../internal/client/session.go)，实现端须在原连接原样回送。转成数字会解析失败，跨连接回送找不到在途请求。[读循环](../../../internal/instance/connection.go)先分流带 `echo` 的帧，事件误带该字段也会被当作回执。
3. **动作结果**。规范以 `ok` 配 `0` 表示成功，`async` 配 `1` 只表示已提交，`failed` 时仍可能有 `data`。[普通调用](../../../internal/client/session.go)要求 `retcode` 存在，但对 `async` 放行其他码。需要最终确认的动作走 `SynchronousData`，否则会把受理当成完成。
4. **ID 精度**。[会话目标](../../../internal/protocol/target.go)是正整数，消息 ID 可以为负。[动作参数](../../../internal/outbound/action/dispatch.go)用 `UseNumber`，[原始节点](../../../internal/outbound/forward_send.go)用 `json.RawMessage` 保留数字，经过 `float64` 可能改写大 ID，导致消息归属核验失败。
5. **实时消息与查询**。[实时上报](../../../internal/instance/inbound.go)要求 `self_id` 匹配且 `message` 为数组，账号不符会跳过，CQ 字符串会报错。[转发节点查询](../../../internal/inbound/forward/content.go)另行解析 CQ 字符串。未知段通过 [RawPayload](../../../message/message.go) 保留，转成纯文本会丢扩展字段。
6. **事件分类**。[扩展分类](../../../internal/inbound/extension_event.go)对 `notice_type=notify` 读 `sub_type`，对请求读 `request_type` 并加 `_request`。只登记 `notify` 会漏掉 `poke`。未知类别或缺少会话时走通用载荷，保留上报原文。
7. **转发读取**。[读取器](../../../internal/inbound/forward/reader.go)优先用标准 `message`，仅在 `message` 缺失或为 `null` 时读 SnowLuma `messages`。按当前递归路径分别检查资源 ID 和消息 ID，全局去重会误删兄弟节点。[SnowLuma v2.4.2 实测](../../../docs/guide/zh-CN/deployment.md#已知平台问题)中部分 XML 的 `m_resid` 为空，展开时须同时返回可读节点和路径错误。
8. **转发发送**。[群发与私发](../../../internal/outbound/send.go)分别调用 `send_group_forward_msg`、`send_private_forward_msg`。正文混有子节点时还依赖 [upload_forward_msg](../../../internal/outbound/forward_send.go) 返回 `res_id` 或 `forward_id`，缺失时无法构建父消息。Lagrange.OneBot 文档列出的构造动作叫 `send_forward_msg`，须单独核对上传能力。
9. **群历史**。`GetGroupMessageHistoryDef` 仅允许当前群。NapCat 从 `message_seq` 读取起点并按消息 ID 查找，返回的 `message_seq` 等于 `message_id`，实际序号在 `real_seq`。Lagrange.OneBot 和 SnowLuma 读取 `message_id`，响应中没有可供续页的 `message_seq`。首页省略两个字段，续页同时发送同一个有符号消息 ID。三者均未返回 `has_more` 或 `is_end`。消息 ID 可为负数，大小与时间无关。插件取本页时间最早的消息 ID 续页，起点消息可能重复，按 ID 去重，无新消息时停止。动作缺失由 [IsHistoryUnsupported](../../../internal/protocol/history.go) 识别。
10. **戳一戳**。区分标准 `poke` 消息段、`notify/poke` 通知和 NapCat 扩展动作。[routePoke](../../../internal/outbound/action/poke.go) 在群里调用 `group_poke`，补 `group_id` 并保留指定成员。私聊调用 `friend_poke`，用会话对方覆盖 `user_id`。直接把公开动作名 `poke` 发给实现端会绕过这两条路由。
11. **表情回应**。[同一连接](../../../internal/outbound/action/reaction.go)先用 `get_msg` 核对归属，再发 `set_msg_emoji_like`。NapCat V4 页将响应数据标为“无”，本仓要求 `result=true`。`data:null` 只在 `get_version_info` 确认 SnowLuma 且为群聊时接受，其他端缺确认会报错，不要据此重发。Lagrange.OneBot 文档列的是 `set_group_reaction`。SnowLuma 这条分支的依据见[模拟测试](../../../integration/reaction_test.go)。
12. **消息归属**。[标准 get_msg](https://github.com/botuniverse/onebot-11/blob/master/api/public.md#get_msg-获取消息) 的响应表未列 `group_id` 和 `target_id`。[本仓](../../../internal/protocol/message_target.go)核对群消息要用前者，核对机器人自己发出的私聊要用后者。缺少对应字段时，表情回应会在写入前失败，仅含消息 ID 的转发节点也无法展开。
13. **文件与媒体来源**。[入站](../../../internal/protocol/message.go)可直接读 HTTP(S) URL。`file` 段缺 URL 时按来源会话调用 [get_group_file_url 或 get_private_file_url](../../../internal/client/media.go)，保留 `busid`、`file_hash`。NapCat 兼容表列出群文件取址，私聊取址须另查目标版本。[出站](../../../internal/outbound/prepare.go)保留 HTTPS、`base64://` 和平台来源。上传件由实现端访问 Core 临时 URL 或共享卷的 `file://` 路径，映射错误会导致文字成功而媒体失败，见[媒体部署](../../../docs/guide/zh-CN/deployment.md#媒体部署)。

## 修改接口的步骤

1. 用 `get_version_info` 的 `app_name`、`app_version` 对照目标实现端的变更日志，查清动作名、群聊或私聊范围、ID 类型和回执。
2. 按[平台声明](../../../docs/agent/zh-CN/development.md#维护平台声明)同步公开定义与收发映射。用[模拟端](../../../onebottest/server.go)的 `SetLogin`、`Push`、`Respond` 还原账号、事件和回执，用 `Calls` 核对实际动作与参数。反向握手用携带账号和角色头的 WebSocket 客户端连接实例。
3. 用目标版本和真实账号核实群权限、戳一戳与表情是否送达、历史能否续页、接收方能否展开嵌套转发及读取媒体。检查选择见[测试技能](../alonabot-test/SKILL.md)，命令见[开发指南](../../../docs/agent/zh-CN/development.md#验证改动)。
