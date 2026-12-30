# Using OneBot 11

[Simplified Chinese](../zh-CN/usage.md) · [Documentation index](../../README.md)

Start with the [first-message check](quickstart.md) if the account is not connected. Use this guide for supported operations and how to call them from a plugin.

## Configure an instance

See [forward and reverse setup](configuration.md) for the instance examples.

## Sessions and message handles

Start a SID with the instance name from Core configuration. For instance `qq1`, group 9 is `qq1:group:9` and private chat 7 is `qq1:private:7`. Replace `sdkmessage.SID("onebot11", "group:9", "")` with `sdkmessage.SID("qq1", sdkmessage.ChatGroup, "9", "")`. Build a message handle with `sdkmessage.Ref(sid, messageID)`, such as `qq1:group:9/42`.

Core migrates session records in its state database on upgrade. If a plugin or script stores old SIDs or message handles with an `@instance` suffix, identify the original instance from the record before rewriting it in the new format. An old string like `onebot11:group:9` now addresses an instance named `onebot11`.

## Deploy media access

See [media deployment](deployment.md#deploy-media-access) for temporary URLs, shared directories, and inbound reads.

## Messages, events, and actions

Supported content includes text, images, videos, voice, files, mentions, references, faces, at-all, and merged forwards. Sending preflights the entire chain before executing in order: adjacent ordinary segments combine; videos, voice, files, and forwards form separate operations. A reference precedes the first ordinary message. Referencing a first operation that is a file or forward is rejected before any request. Generic Markdown, rich text, buttons, file captions, and other content without a direct mapping return `UNSUPPORTED`.

Merged forwards support files and recursive nodes; depth constraints follow the implementation's errors. Pure node arrays are submitted directly. Mixed body text and child forwards upload child resources with `upload_forward_msg` before sending the parent. Node files use native `file` segments to avoid separate file-upload actions creating extra chats.

`SendResult.PartResults` includes child-resource uploads and parent sends. Each physical operation retains segment indices, platform message ID, explicit rejection, unknown outcome, and unattempted state. Midway failures preserve successful receipts and return overall `PARTIAL`. File uploads and asynchronous responses can succeed without a message ID. Deletion calls `delete_msg` in input order. Only synchronous success confirms deletion. An asynchronous receipt leaves that item unknown and later items unattempted.

### Query group history

In a group chat, plugins can call `action.GetGroupMessageHistory` to read one page of messages. Core supplies the group through the current session. The backend must support `get_group_msg_history` and the account must have permission to read the group's messages. Private chats and missing actions return `errcode.Unsupported`.

Leave `GetGroupMessageHistoryParams.MessageID` empty to get the latest messages. A `Count` of zero uses the backend's default page size. To read older messages, find the earliest message by `Time` in `MessageHistory.Messages` and pass its `MessageID` as a decimal string on the next call. IDs can be negative and their numeric order is unrelated to time.

On success, `MessageHistory.AlonaBotMessageRefs` (`alonabot_message_refs`) lists full references in row order. Use each row’s `MessageRef` (`message_ref`) to identify the corresponding message. Rows without an ID have no reference. The adapter converts decimal string message IDs to exact integers and preserves other extension fields. A private message or a message from another group fails the whole page. Use references only on success. On failure, `CallRaw` can retain the backend’s error object.

The next page may include the starting message. Deduplicate by message ID and stop when a page adds no new messages. Use `GetGroupMessageHistoryDef.CallRaw` to read extra fields from the raw response.


### Segments

Import `github.com/AlonaBot/alonabot-adapter-onebot11/message` as `message` and the SDK message package as `sdkmessage`. Call `Face`, `AtAll`, `JSON`, `XML`, `Music`, `CustomMusic`, `Share`, `Location`, `Contact`, `RPS`, `Dice`, `Shake`, `ForwardRef`, `Raw` directly. `Music` takes a platform and track ID. `CustomMusic` takes a URL, audio URL, title, description and cover URL. The last two accept empty strings.

`onebot11.face` and `onebot11.at_all` support inbound and outbound messages. json, xml, music, share, location, rps, dice, shake, contact, and markdown preserve full `data` in their declared extensions and can also be sent to the implementation. Unknown segments retain their complete envelope in the sendable `onebot11.segment` extension. Inbound forwards retain the platform resource ID and expand through `c.GetSegments[sdkmessage.ForwardSegment]()`; sends use SDK `ForwardItem`. `message.ForwardRef(id)` is a OneBot resource reference that the adapter queries and rebuilds for the target before sending.

### Query outbound formats

The adapter declares target-specific formats, sources, and composition rules. SDK `sdkmessage.StandardFormats` owns standard field schemas; the adapter adds platform conditions. Every existing extension provides a purpose and a payload example validated against its schema, preserving version 1.

In a handler, use `c.MessageFormats(c.Session())` to query formats, platform extensions, and composition rules. From a background task, use `send.MessageFormats(ctx, sid)`. Replace calls to `CheckMessage` with a send and handle its receipt and error. Core preflights the chain before delivery.

`Send` and `SendTo` send directly by default. Use `c.Reply(content)` to apply the current session's reply configuration, or `c.Send(content, send.Options{ReplyConfig: true})` to also receive a receipt.

- `text` accepts plain text. Entities fail `onebot11.plain_text`; standard `markdown` and `buttons` fail `onebot11.unsupported_formats`.
- Image/video/voice captions become following text. File captions and image alt fail `onebot11.media`. Declared sources are `https_url`, `media_ref`, `incoming`, and `inline_base64`; Core authorizes media and prepares sources at send time. Core reserves `platform_file` for internal delivery to the Adapter.
- `onebot11.reply_first` allows one quote from this target and instance when the first operation is an ordinary message, including video or voice. A file or forward as first operation, and quotes inside nodes, are rejected.
- `onebot11.forward_nodes` allows bot-authored nodes mixed with confirmed message handles from this target and instance. Agent-authored nodes use the bot account and nickname; explicit SDK source/time metadata keeps its existing meaning. Nodes may contain nested forwards and files; mixed body/child nodes upload child resources before sending the parent.

Preflight reuses the sending plan and checks formats and composition without media retrieval, platform requests, leases or button issuance. `message.ForwardRef` requires a platform query to inspect its contents, so structurally valid resources return `unknown` and are queried/rebuilt during send. Other known violations in the same chain still return specific errors. Final sending retains full validation and actual platform results.

For `onebot11.segment`, `RawPayload.Data` contains one complete `{type,data}` envelope with a nonempty type and object data. The adapter sends that segment type, preserving extra fields and integer precision. Backend support is determined by its response:

```go
raw := message.Raw("poke", `{"type":"1","id":"1"}`)
```

### Events

The `event` package provides typed events you can pass directly to `p.On`, with typed payloads for `Poke`, `LuckyKing`, `Honor`, `GroupAdmin`, `GroupBan`, `GroupUpload`, `FriendAdd`, `FriendRequest`, `GroupRequest`, `InputStatus`, `Notice`, and `Request`. Names use `onebot11.<snake_case>` and version 1. `Notice` and `Request` retain unknown notifications and requests for a known chat. Use `p.OnAccount` for `AccountNotice` and `AccountRequest`, which retain the original JSON when no chat can be identified.

Unknown reports without group or user IDs retain account identity with an empty `Session`. Group-file notices extract declared file fields, while implementation-specific fields remain in `PlatformPayload`. Standard messages, recalls, and member joins/leaves use standard SDK events.

### Typed client

Plugins import `github.com/AlonaBot/alonabot-adapter-onebot11/action`. Typed actions use the current trusted chat by default:

```go
group, err := action.GetGroupInfo(c, action.GetGroupInfoParams{NoCache: true})
if err != nil {
    return err
}
slog.Info("group queried", "name", group.GroupName)
```

To select another authorized conversation, pass `action.OneBot11.Client(c).To(sid)` instead of `c`. For the original response, call `action.GetGroupInfoDef.CallRaw(c, params)` and check `Value`, `Raw`, and the returned error. Core still verifies the parent call, version, instance, conversation, and permissions. Asynchronous actions can preserve objects, arrays, or `null`; asynchronous sends separately mark that no message ID is available.

### Add emoji reactions

Pass the current conversation context and the target platform message ID. Each call adds one QQ emoji. To add more than one to the same message, call the action per emoji ID:

```go
for _, id := range []string{"76", "128077"} {
    if _, err := action.AddReaction(c, action.AddReactionParams{MessageID: messageID, EmojiID: id}); err != nil {
        return err
    }
}
```

This uses the [`set_msg_emoji_like` extension](https://napneko.pages.dev/develop/api/doc#set-msg-emoji-like-设置表情回复), not a standard OneBot 11 action. NapCat confirms success with `result: true`. SnowLuma supports group messages only and returns `data: null` on success; the adapter checks `get_version_info` on the same connection before accepting that response. SnowLuma compatibility was tested against a simulator, not a live QQ account. Availability and supported IDs may vary by implementation and account. The adapter checks that the message belongs to the bound session before adding the reaction. Successful calls are independent; a later failure neither rolls back an earlier emoji nor triggers a retry.

`action.RemoveReaction(c, action.RemoveReactionParams{MessageID: messageID, EmojiID: "76"})` removes only your own reaction, with the same target checks, acknowledgment rules and no retries. In groups, `action.GetReactionUsers(c, action.GetReactionUsersParams{MessageID: messageID, EmojiID: "76"})` uses `get_emoji_likes` to populate `Users`. Check errors before interpreting an empty list. NapCat may limit the results and SnowLuma may serve cached users. The list guarantees neither exclusivity nor reaction order.

Keep subscribing to `event.Notice` and call `ReactionChanged()` on `event.GenericPayload`. Other notices return `nil, nil`; missing or invalid group IDs and ambiguous directions return an error. `Added` normalizes NapCat’s `is_add` and SnowLuma’s `sub_type`. Read emoji IDs from `Likes` and the actor, when available, from the SDK event.

### Query private chat history

In a private chat, `action.GetFriendMessageHistory(c, action.GetFriendMessageHistoryParams{Count: 20})` reads only the current peer’s conversation. Omit `MessageID` for the latest page. For older messages, choose the earliest message by time on this page whose conversation `get_msg` can verify. Pass its nonzero platform ID (possibly negative). The adapter sends both NapCat’s `message_seq` (string) and SnowLuma’s `message_id` (integer), leaving direction at each implementation’s default. Deduplicate repeated anchors by ID and stop if there are no new messages or no verifiable anchor.

NapCat v4.18.42 omits `target_id` on bot-sent messages in both `get_friend_msg_history` and `get_msg`. **Use a message from the peer as the anchor**, not one of these outgoing messages. For history pages only, the adapter scopes the request to the current peer’s `user_id`. It accepts a missing `target_id` on an outgoing message only if `get_version_info` on the same connection identifies `NapCat.Onebot` and `sender.user_id`, `user_id` and `self_id` all match the logged-in account. This exception never applies to `get_msg`.

A private message with `group_id: null` is treated as having no group ID. Temporary private chats (`sub_type: "group"`, `temp_source: 0`) can include the originating group ID. The adapter still verifies both private chat participants. The adapter returns messages and `MessageRef` values only after verifying the entire page. Conflicting or unverifiable identities cause the whole page to fail without exposing the raw conversation. Tested with a simulator only, not a live QQ account.

### Set or clear a member's special title

Pass the current SDK context in a group handler:

```go
_, err = action.SetGroupSpecialTitle(c, action.SetGroupSpecialTitleParams{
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
_, err = action.SetGroupSpecialTitle(c, action.SetGroupSpecialTitleParams{
    UserID:       "123456789",
    SpecialTitle: "Helper",
    Duration:     &duration,
})
if err != nil {
    return err
}
```

Explicit duration values, including `0` and `-1`, are forwarded unchanged; lifetime support depends on the OneBot implementation. The action is declared as `onebot11.set_group_special_title` version 1. Backend failures, including insufficient permissions and unsupported operations, retain the response data and error details for the plugin.

### Platform actions used by Agent

These limits apply only to Agent. Direct calls from plugins are unaffected.

- Agent can use query actions by default. All other actions stay disabled until an administrator enables them under **Profiles → Tools** in WebUI.
- Muting and removing members, and changing group cards, group names, or special titles, require the requesting user to be an admin of the current group or a Core administrator.
- Setting group admins, leaving groups, handling friend and group requests, and listing friends or groups are limited to Core administrators.

## Mention names and quoted contents

Private titles use the sender nickname. Group names are queried once per process on first encounter; failures produce diagnostics and cache an empty result. Inbound mentions prefer the event sender and verified account nickname; other names are queried from group members or strangers to populate `MentionSegment.Display`. Repeated mentions in one event share a query. Failures log `onebot mention display lookup failed` and still deliver the original message and mention. Plugins can call `GetGroupMemberInfo` or `GetStrangerInfo` for fresh details. Group name, mention display name, and quoted sender lookups share a one-second budget per inbound event. Results already obtained are kept. Missing group and mention display names stay empty, and a quote whose sender could not be confirmed does not count toward `ToMe`. Events are still delivered in order.

In a message or command handler that provides `GetSegments`, use `GetSegments` to read the content and media of the directly quoted message. If part of the message fails to load, `Snapshot` retains the content that was read. Process the content first, then use the segment index in the error to locate the failure.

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

Here `sdkmessage` is `github.com/AlonaBot/AlonaBot/sdk/message`, and `c` is the current SDK context. Standard `GetForwardMessage` responses expose `ForwardNode` values through `.Message`. `node.Data.UserID` uses `json.Number` to preserve decimal-string or integer ID precision; `Nickname` retains the nickname, and `Content` retains raw JSON for a segment array or CQ-code string. SnowLuma `messages` responses expose typed messages through `.Messages`. Both retain full raw responses and extensions in `Raw`.

## Nodes, Markdown, and explicit text conversion

```go
forwards, err := c.GetSegments[sdkmessage.ForwardSegment]()
```

Queries accept standard `message: []ForwardNode` and SnowLuma `messages: []Message`. CQ strings inside nodes are parsed only at the query boundary. Legacy XML forward cards expand by resource ID; a missing ID preserves the original segment and returns an error with its path. Resource IDs and message IDs remain distinct. Expanded nodes use Chain, while raw queries retain original message-reference IDs. Sender, time, and integer precision stay intact.

Child resources and message references expand recursively. Cycle errors contain the node path, and valid repeated sibling nodes remain. The adapter continues after a failed node, and `GetSegments` returns the nodes it read in `Items` alongside the specific error. Core authorizes media returned by the SDK for the current call. Use `GetMessageDef.CallRaw` or `GetForwardMessageDef.CallRaw` to retain both typed results and raw JSON.

When the adapter reads an original message by ID, it verifies the `get_msg` response's `message_id`, `message_type`, and conversation before expanding text or media. Groups also require a matching `group_id`. Private conversations verify the peer through the actual `sender.user_id`; messages sent by the bot require the implementation to supply `target_id`. Missing ownership fields or a different target return a specific error.

```go
groupFile, err := action.GetGroupFileURL(c, action.GetGroupFileURLParams{FileID: fileID})
privateFile, err := action.GetPrivateFileURL(c, action.GetPrivateFileURLParams{FileID: fileID, FileHash: fileHash})
```

File queries use the current trusted conversation. Group files accept `BusID: &busID`. Use the corresponding `Def.CallRaw` to preserve the complete response and error.

Inbound markdown text in `data.markdown` or `data.content` becomes a generic `sdkmessage.MarkdownSegment`. Template fields remain in `onebot11.markdown` and event `PlatformPayload`. Explicit `md.PlainText()` produces sendable plain text. Replace the old Markdown format field with `sdkmessage.Markdown(text)`. Use `sdkmessage.Text(text)` for plain text.

```go
md := sdkmessage.Markdown("**标题**\n正文")
plain := md.PlainText()
buttonText := action.ButtonsText(buttons)
sentences := action.SplitSentences(text)
```

`ButtonsText` retains labels and URLs, and marks callback buttons as unavailable for interaction. `SplitSentences` splits once at sentence-ending punctuation or newlines; concatenating all results reproduces the original text. Sending still uses `Send` / `Stream`.

## Group members and honors

`action.GetGroupShutList(c, action.GetGroupShutListParams{})` returns user IDs, nicknames and mute expiration times in Unix seconds. Agent calls require a group or Core administrator. Use `action.GetGroupHonorInfo(c, action.GetGroupHonorInfoParams{Type: "all"})` for honors. `CurrentTalkative` is `nil` when absent. NapCat may return empty lists on upstream errors; this does not prove that no member is muted or recognized.

Call `payload.GroupCard()` in the existing `event.Notice` handler for `group_card`. Other notices return `(nil, nil)`. An empty `CardNew` means the card was cleared, unlike a missing field. No second event is emitted.

## Current group files

`c` supplies the trusted group. Verify `folderID`, `fileID` and uploader before choosing among duplicate names. `useLink` consumes the temporary URL. Request a fresh link after expiry.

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

Use IDs from the current group and implementation with `action.MoveGroupFile` and `action.RenameGroupFile`. Use `/` for the root. Agent calls require a group or Core administrator. Moves check the implementation on the same connection before writing; unknown implementations are rejected. SnowLuma moves may return `null` on success. NapCat moves and both rename actions require `ok: true`. Check the listing after uncertain results; writes are not retried.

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

Authorize each write separately. This example removes the newly created test folder and a verified test file `file`. Removing a nonempty folder may delete its contents. Sending `c.Send(sdkmessage.File(src, name))` uses `upload_group_file`. Check the root listing for the uploaded ID.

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

Neither server reports the end of the listing. NapCat requests 50 entries by default from the start. Increase `file_count` and deduplicate by ID. SnowLuma internally reads up to 200 pages of 20 entries. Compare with a known inventory and flag unverified listings as potentially incomplete. Missing arrays produce an error. `Def.CallRaw` preserves partial results alongside errors. SnowLuma can return `null` on successful deletion. An explicit `successFileIdList` array must contain the requested `file_id` or the outcome is unknown. Verify state after an asynchronous response before taking further action.

## Platform capabilities

| Capability | Support |
| --- | --- |
| Conversation types | Private and group chats; channels and threads are not yet supported |
| [Group history](#query-group-history) | `GetGroupMessageHistory` requires a group chat and backend support for `get_group_msg_history` |
| Incoming and outgoing messages | Plain text, images, videos, voice recordings, files, mentions, OneBot faces, and group-wide mentions |
| Media | HTTPS URLs, Core media references, incoming media reuse, and inline Base64; uploaded media uses temporary URLs or a shared directory |
| Quoted replies | One reference from the same conversation and instance, attached to the first ordinary message (including video or voice); replies on an initial file or forward operation, and replies inside forward nodes, are not yet supported |
| Forwarded messages | Mix authored nodes with existing messages from the same conversation and instance; supports recursive nodes, files within nodes, and original-message queries |
| Recall and editing | Message recall and recall events supported; editing is not yet supported |
| Markdown and rich text | Generic outgoing Markdown and rich text are not yet supported; incoming Markdown is parsed, and sending the `onebot11.markdown` extension depends on the implementation |
| Buttons and interaction callbacks | Not yet supported |
| Platform command menus | Not yet supported |
| Events and actions | Member joins and departures, notices, and requests; platform actions for group management, friend and group approvals, message queries, and file URL queries |

## Known platform issue

See [the recorded SnowLuma issue](deployment.md#known-platform-issue).

Protocol fields follow [OneBot 11 segments](https://github.com/botuniverse/onebot-11/blob/master/message/segment.md) and [public APIs](https://github.com/botuniverse/onebot-11/blob/master/api/public.md). File uploads, poke, and markdown support depend on the implementation's response.

## Group highlights and announcements

These `action` operations target the current group only. Writes declare `ChatAdmin` or `Admin` permission and require the bot account to have the corresponding QQ privileges.

- `GetEssenceMessageList` lists highlights. `SetEssenceMessage` and `DeleteEssenceMessage` take `EssenceMessageParams{MessageID: "-42"}` to add or remove a highlight without recalling the message. The adapter verifies the message ID and group with `get_msg` on the same connection before writing. Temporary highlight IDs that cannot be verified are not writable.
- Subscribe to `event.Notice` and call `payload.Essence()` to read `add` or `delete`, the original sender and the operator. Other notices return `nil, nil`. Malformed highlight notices return an error. The decoder does not infer removals that were not reported.
- `GetGroupNotice` lists announcements. `SendGroupNotice` accepts nonblank plain text only, with no group card prompt, pop-up or confirmation request. `DeleteGroupNotice` takes the `notice_id` from the listing, not a message ID.

Queries require an array. Only these four writes accept omitted `data` or explicit `null` with synchronous `status: "ok"` and `retcode: 0`. An object may contain a boolean `result` or integer `result` / `errCode`. A `false` result or any nonzero code indicates failure. Check the listing before retrying an unconfirmed write.

Check the action error before reading `*GroupContentReceipt`. Omitted `data` on success is normalized to JSON `null`. The corresponding `Def.CallRaw` preserves receipt objects on failure. These extensions were checked against NapCat v4.18.42 and SnowLuma v2.4.2 source and tested only with a simulator. Native integer receipts for highlights have not been verified on a live QQ account.
