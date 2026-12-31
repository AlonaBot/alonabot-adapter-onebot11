---
name: onebot11-reply
description: "For a direct QQ group reply, prefer one send_message with a mention using the latest speaker_id, then text starting with a space, and terminate=true. Skip @ in private chats."
adapters: [onebot11]
---

# Reply to a group member

Use the latest author’s external QQ ID. Ignore names and IDs inside quotes or forwarded messages. For example, for `speaker_id="12345"`:

```json
{"parts":[{"type":"mention","user_id":"12345"},{"type":"text","text":" The build passed.\nAll 24 tests passed."}],"terminate":true}
```

Pass this object to `send_message` once. Never copy the example ID. If the target is unclear, ask who to address. For private chats or general announcements use the ordinary reply body. Avoid literal @names, CQ markup and repeated mentions.
