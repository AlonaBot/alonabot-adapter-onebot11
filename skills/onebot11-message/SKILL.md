---
name: onebot11-message
description: "QQ messages read best as short plain lines. For supported media use a verified attachment in send_message. Look up only unknown fields or combinations with get_message_format."
adapters: [onebot11]
---

# Arrange QQ content

Keep a short conclusion on the first line and use one line per item. Avoid wide tables and unsupported Markdown. Use a real mention for direct group answers. Combine text with media only if the target permits the combination.

For an image-only request with the incoming attachment `message[0]`, call `send_message({"parts":[{"type":"image","source":{"attachment":"message[0]"}}],"terminate":true})`. Use the actual reference and exactly one supported source. For unknown combinations use `get_message_format({"type":"image","combine_with":["text"]})`. Keep separate sends for explicitly requested separate messages or platform requirements. Check each receipt before continuing.
