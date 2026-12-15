# Using OneBot 11

[简体中文](usage.zh-CN.md)

Use Core v0.6.0 or later with protocol major version 2. See [README](../../README.md) for installation. `go.mod` pins the SDK and packager.

## Configure an instance

See the [configuration reference](../reference/configuration.md) for fields, defaults, and when they apply.

Under Core's `adapters.onebot11`, set `package: "alonabot-adapter-onebot11"` and configure accounts in `instances`. Forward mode:

```json
{
  "mode": "forward",
  "ws_url": "ws://127.0.0.1:3001",
  "access_token": "the implementation's credential"
}
```

Forward startup calls `get_login_info`. Reconnection rechecks the account and reports a fault if it changed. Business requests already written to the connection return an unknown outcome. Configure the implementation to report array-form messages.

Reverse mode starts immediately and waits for a connection:

```json
{"mode":"reverse","self_id":"123456789","access_token":"platform credential"}
```

The implementation connects to `<Core base_url>/plugins/alonabot-adapter-onebot11/ws/<instance_id>`. Reverse `access_token` must be nonempty. Authenticate with `Authorization: Bearer <access_token>` or the `access_token` query parameter, and include `X-Self-ID: <self_id>` and `X-Client-Role: Universal`. Unknown instances return 404, bad credentials 401, wrong identity or role 403, and duplicate connections 409. Every connection is rechecked with `get_login_info`. Offline sends and actions return `UNAVAILABLE`. In both forward and reverse modes, business requests (including queries and sends) are allowed only after the current connection passes verification. The only exception is the verification call to `get_login_info`, which is sent only to the connection being checked.

## Sessions and message handles

Start a SID with the instance name from Core configuration. For instance `qq1`, group 9 is `qq1:group:9` and private chat 7 is `qq1:private:7`. Replace `message.SID("onebot11", "group:9", "")` with `message.SID("qq1", message.ChatGroup, "9", "")`. Build a message handle with `message.Ref(sid, messageID)`, such as `qq1:group:9/42`.

Core migrates session records in its state database on upgrade. If a plugin or script stores old SIDs or message handles with an `@instance` suffix, identify the original instance from the record before rewriting it in the new format. An old string like `onebot11:group:9` now addresses an instance named `onebot11`.

## Deploy media access

HTTPS URLs pass directly to the implementation. Inbound media from the same instance reuses platform file identifiers; inline sources retain `base64://`. Uploaded `media_ref` supports two deployment paths:

- **Shared directory**: configure `"media_dir":{"local":"/adapter-visible/path","remote":"/implementation-visible/path"}`. Empty or omitted `remote` uses `local`. Both paths map to the same directory. The adapter writes random files, and the implementation reads them through `file://`. Files are removed when their last parent operation ends, including failure, cancellation, and unknown outcomes. Create the directory first and grant both processes read/write access.
- **Separate volumes or remote implementation**: omit `media_dir` and use Core temporary media URLs. Set `media_url_base` to a Core address reachable by the implementation, or leave it empty to use Core settings. Retrieval failures preserve the platform error.

Inbound image, video, record, and file become SDK media segments. HTTP/HTTPS `url` values support on-demand reads, and cancellation stops slow retrievals. Files with only `file_id` retain their segment, name, size, busid, and file_hash; reads query the URL in the originating group/private chat. Other media without a readable source is marked `Unreadable`. `PlatformPayload` always retains the complete original payload.

## Messages, events, and actions

Supported content includes text, images, videos, voice, files, mentions, references, faces, at-all, and merged forwards. Sending preflights the entire chain before executing in order: adjacent ordinary segments combine; videos, voice, files, and forwards form separate operations. A reference precedes the first ordinary message. Referencing a first operation that is a file or forward is rejected before any request. Generic Markdown, rich text, buttons, file captions, and other content without a direct mapping return `UNSUPPORTED`.

Merged forwards support files and recursive nodes; depth constraints follow the implementation's errors. Pure node arrays are submitted directly. Mixed body text and child forwards upload child resources with `upload_forward_msg` before sending the parent. Node files use native `file` segments to avoid separate file-upload actions creating extra chats.

`SendResult.PartResults` includes child-resource uploads and parent sends. Each physical operation retains segment indices, platform message ID, explicit rejection, unknown outcome, and unattempted state. Midway failures preserve successful receipts and return overall `PARTIAL`. File uploads and asynchronous responses can succeed without a message ID. Deletion calls `delete_msg` in input order.

### Pull group history

Plugins can call `history.Pull` for group chats. NapCat and Lagrange.OneBot provide the `get_group_msg_history` extension, subject to version and account permissions. Private chats are unsupported. `history.SupportsPull` checks the instance's declared chat support. A missing action returns `errcode.Unsupported` on pull.

Pass `NextToken` unchanged as `Token` for the same session. Pagination requires `message_seq` on returned messages. Check `Coverage.Complete` even on short or empty pages or when no token is available. It requires an explicit end signal and successful conversion. Inspect the page for valid records even when the call returns an error.

### Segments

The `segment` package provides `Face`, `JSON`, `XML`, `Music`, `Share`, `Location`, `Contact`, `Empty`, and `Raw` payloads, plus `NewFace`, `AtAll`, `NewJSON`, `NewXML`, `NewMusic`, `NewShare`, `NewLocation`, `RPS`, `Dice`, `Shake`, and `NewContact` constructors. `Raw.Data` holds the complete data JSON string; SDK declarations transmit it as a string to preserve all fields and numeric precision.

`onebot11.face` and `onebot11.at_all` support inbound and outbound messages. json, xml, music, share, location, rps, dice, shake, contact, and markdown preserve full `data` in their declared extensions and can also be sent to the implementation. Unknown segments retain their complete envelope in the sendable `onebot11.segment` extension. Inbound forwards retain the platform resource ID and expand through `c.GetSegments[message.ForwardSegment]()`; sends use SDK `ForwardItem`. `segment.ForwardRef(id)` is a OneBot resource reference that the adapter queries and rebuilds for the target before sending.

### Query outbound formats

The adapter declares target-specific formats, sources, and composition rules. SDK `message.StandardFormats` owns standard field schemas; the adapter adds platform conditions. Every existing extension provides a purpose and a payload example validated against its schema, preserving version 1.

In a handler, use `c.GetMessageFormats(c.Session())` to query formats, platform extensions, and composition rules. From a background task, use `send.GetMessageFormats(ctx, sid)`. Replace calls to `CheckMessage` with a send and handle its receipt and error. Core preflights the chain before delivery.

`Send` and `SendTo` send directly by default. Use `c.Reply(content)` to apply the current session's reply configuration, or `c.Send(content, send.Options{ReplyConfig: true})` to also receive a receipt.

- `text` accepts plain text. Entities fail `onebot11.plain_text`; standard `markdown` and `buttons` fail `onebot11.unsupported_formats`.
- Image/video/voice captions become following text. File captions and image alt fail `onebot11.media`. Declared sources are `https_url`, `media_ref`, `incoming`, and `inline_base64`; Core authorizes media and prepares sources at send time. Core reserves `platform_file` for internal delivery to the Adapter.
- `onebot11.reply_first` allows one quote from this target and instance when the first operation is an ordinary message, including video or voice. A file or forward as first operation, and quotes inside nodes, are rejected.
- `onebot11.forward_nodes` allows bot-authored nodes mixed with confirmed message handles from this target and instance. Agent-authored nodes use the bot account and nickname; explicit SDK source/time metadata keeps its existing meaning. Nodes may contain nested forwards and files; mixed body/child nodes upload child resources before sending the parent.

Preflight reuses the sending plan and checks formats and composition without media retrieval, platform requests, leases, button issuance, or history changes. `segment.ForwardRef` requires a platform query to inspect its contents, so structurally valid resources return `unknown` and are queried/rebuilt during send. Other known violations in the same chain still return specific errors. Final sending retains full validation and actual platform results.

For `onebot11.segment`, `Raw.Data` contains one complete `{type,data}` envelope with a nonempty type and object data. The adapter sends that segment type, preserving extra fields and integer precision. Backend support is determined by its response:

```go
raw := message.Extension("onebot11", "onebot11.segment", 1, segment.Raw{
    Data: `{"type":"poke","data":{"type":"1","id":"1"}}`,
})
```

### Events

The `event` package provides typed events you can pass directly to `p.On`, with typed payloads for `Poke`, `LuckyKing`, `Honor`, `GroupAdmin`, `GroupBan`, `GroupUpload`, `FriendAdd`, `FriendRequest`, `GroupRequest`, `InputStatus`, `Notice`, and `Request`. Names use `onebot11.<snake_case>` and version 1. The last two retain complete unknown notice/request JSON strings in `Raw`.

Unknown reports without group or user IDs retain account identity with an empty `Session`. Group-file notices extract declared file fields, while implementation-specific fields remain in `PlatformPayload`. Standard messages, recalls, and member joins/leaves use standard SDK events.

### Typed client

Plugins import `github.com/AlonaBot/alonabot-adapter-onebot11/client`. This independent client package depends only on the SDK:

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

Typed methods cover group management, friend/group approvals, group/member/friend/stranger queries, messages and forwards, group/private file URLs, pokes, and likes. Query `Result[T]` retains both `Value` and full JSON `Raw`. `Call("get_msg", params)` accepts only declared API names; Core applies declaration scope, instance, permission, and parent-call checks. Calls inherit handler cancellation and deadlines. Asynchronous actions retain response `data`, including objects, arrays, and `null`; asynchronous sends mark the message ID unavailable.

### Set or clear a member's special title

From a group handler, use the bound client to set a member's title:

```go
_, err = bound.SetGroupSpecialTitle(client.SetGroupSpecialTitleParams{
    UserID:       "123456789",
    SpecialTitle: "Helper",
})
if err != nil {
    return err
}
```

Set `SpecialTitle: ""` to clear the title. The group comes from the current trusted conversation. Omit `Duration` to use the OneBot 11 default of `-1` (permanent); for an explicit lifetime in seconds, pass a pointer:

```go
duration := int64(3600)
_, err = bound.SetGroupSpecialTitle(client.SetGroupSpecialTitleParams{
    UserID:       "123456789",
    SpecialTitle: "Helper",
    Duration:     &duration,
})
if err != nil {
    return err
}
```

Explicit duration values, including `0` and `-1`, are forwarded unchanged; lifetime support depends on the OneBot implementation. The action is declared as `onebot11.set_group_special_title` version 1. Backend failures, including insufficient permissions and unsupported operations, retain the response data and error details for the plugin.

## Mention names and quoted contents

Private titles use the sender nickname. Group names are queried once per process on first encounter; failures produce diagnostics and cache an empty result. Inbound mentions prefer the event sender and verified account nickname; other names are queried from group members or strangers to populate `MentionSegment.Display`. Repeated mentions in one event share a query. Failures log `onebot mention display lookup failed` and still deliver the original message and mention. Plugins can call `GetGroupMemberInfo` or `GetStrangerInfo` for fresh details. Group name, mention display name, and quoted sender lookups share a one-second budget per inbound event. Results already obtained are kept. Missing group and mention display names stay empty, and a quote whose sender could not be confirmed does not count toward `ToMe`. Events are still delivered in order.

In a message or command handler that provides `GetSegments`, use it in place of `client.ReadReply` to read the content and media of the directly quoted message. If part of the message fails to load, `Snapshot` retains the content that was read. Process the content first, then use the segment index in the error to locate the failure.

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

`client.From` accepts SDK contexts implementing `client.Caller` and binds an action client to the trusted instance and session.

Here `message` is `github.com/AlonaBot/AlonaBot/sdk/message`, and `bound` is the result of `client.From(c)`. Standard `GetForwardMessage` responses expose `ForwardNode` values through `Value.Message`. `node.Data.UserID` uses `json.Number` to preserve decimal-string or integer ID precision; `Nickname` retains the nickname, and `Content` retains raw JSON for a segment array or CQ-code string. SnowLuma `messages` responses expose typed messages through `Value.Messages`. Both retain full raw responses and extensions in `Raw`.

## Nodes, Markdown, and explicit text conversion

```go
forwards, err := c.GetSegments[message.ForwardSegment]()
```

Queries accept standard `message: []ForwardNode` and SnowLuma `messages: []Message`. CQ strings inside nodes are parsed only at the query boundary. Legacy XML forward cards expand by resource ID; a missing ID preserves the original segment and returns an error with its path. Resource IDs and message IDs remain distinct. Expanded nodes use Chain, while raw queries retain original message-reference IDs. Sender, time, and integer precision stay intact.

Child resources and message references expand recursively. Cycle errors contain the node path, and valid repeated sibling nodes remain. The adapter continues after a failed node, and `GetSegments` returns the nodes it read in `Items` alongside the specific error. Core authorizes media returned by the SDK for the current call. `GetMessage` and `GetForwardMessage` still provide raw query access through `Result[T]{Value, Raw}`.

When the adapter reads an original message by ID, it verifies the `get_msg` response's `message_id`, `message_type`, and conversation before expanding text or media. Groups also require a matching `group_id`. Private conversations verify the peer through the actual `sender.user_id`; messages sent by the bot require the implementation to supply `target_id`. Missing ownership fields or a different target return a specific error.

```go
groupFile, err := bound.GetGroupFileURL(client.GetGroupFileURLParams{FileID: fileID})
privateFile, err := bound.GetPrivateFileURL(client.GetPrivateFileURLParams{FileID: fileID, FileHash: fileHash})
```

File queries use the current trusted conversation. Group files accept `BusID: &busID`. Both methods preserve the complete response and error.

Inbound markdown text in `data.markdown` or `data.content` becomes a generic `message.MarkdownSegment`. Template fields remain in `onebot11.markdown` and event `PlatformPayload`. Explicit `md.PlainText()` produces sendable plain text. Replace the old Markdown format field with `message.Markdown(text)`. Use `message.Text(text)` for plain text.

```go
md := message.Markdown("**标题**\n正文")
plain := md.PlainText()
buttonText := client.ButtonsText(buttons)
sentences := client.SplitSentences(text)
```

`ButtonsText` retains labels and URLs, and marks callback buttons as unavailable for interaction. `SplitSentences` splits once at sentence-ending punctuation or newlines; concatenating all results reproduces the original text. Sending still uses `Send` / `Stream`.

## Known platform issue

In recorded SnowLuma v2.4.2 tests, some nested resources arrived as XML with `m_resid=""`, losing their body text and child nodes. In this case, `GetSegments[message.ForwardSegment]()` returns the nodes that remain readable alongside the read error. The implementation issue affects complete reads for some reverse group sends and mixed body/child-forward messages.

Protocol fields follow [OneBot 11 segments](https://github.com/botuniverse/onebot-11/blob/master/message/segment.md) and [public APIs](https://github.com/botuniverse/onebot-11/blob/master/api/public.md). File uploads, poke, and markdown support depend on the implementation's response.

[Development and verification](../agent/development/README.md) · [Packaging and releases](../agent/releasing.md)
