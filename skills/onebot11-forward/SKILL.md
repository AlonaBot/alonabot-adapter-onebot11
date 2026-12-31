---
name: onebot11-forward
description: "For a requested QQ merged forward, send a standalone forward part with nodes. Use parts for bot-authored content and verified same-chat message_ref values for originals."
adapters: [onebot11]
---

# Send a merged forward

Check that forward is supported. Preserve chronological order and keep each topic in its own node. With known fields, call `send_message` directly:

```json
{"parts":[{"type":"forward","nodes":[{"parts":[{"type":"text","text":"Decision: ship Friday."}]},{"parts":[{"type":"text","text":"Owner: Sam."}]}]}],"terminate":true}
```

For an existing message, replace the relevant node with `{"message_ref":"<verified same-chat reference>"}`. Use only confirmed references from this account and session. Never invent senders or references. If the target has additional constraints, use `get_message_format({"type":"forward"})` once. If unsupported, offer a plain summary. Stop on uncertain delivery.
