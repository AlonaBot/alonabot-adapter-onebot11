# How a OneBot 11 message gets through

[Simplified Chinese](../zh-CN/workflow.md) · [Documentation index](../../README.md)

Follow a text sent to a test group, then reply from an existing SDK handler:

1. **Connect.** The adapter dials the implementation in forward mode, or the implementation dials Core in reverse mode. The current connection must pass `get_login_info` before business calls and events can run through it. Forward reconnect checks the same account; a changed account is reported as a fault. The verification call is the exception that can run before the connection is ready.
2. **Receive.** The implementation reports the group message as an array of segments. The adapter converts it to an SDK event and delivers it to Core for the verified account. The session includes the account instance: for `qq1` and group 9, it is `qq1:group:9`. Calls and event delivery share the socket, but reports queue separately from action replies so a slow handler does not block replies; overflow can drop reports, and the implementation does not replay them.
3. **Reply.** Call `c.Reply(...)` for the current session's reply settings, or `c.Send(...)` for direct sending. The adapter checks the whole chain before touching the platform, then sends the planned operations in order. Use [outbound format queries](usage.md#query-outbound-formats) when the response shape depends on the target.
4. **Verify or stop.** Check the chat and the send result. Explicit platform rejection differs from losing the response after writing the request; the latter is not proof nothing was sent. Do not automatically retry it. Stopping the account or Core ends its active connection. Temporary shared files are [cleaned up after their last parent operation](deployment.md#deploy-media-access).

## Why one send may have several receipts

A text chain or mixed-media chain is one SDK request, but the implementation may require separate actions. Preflight can prevent a known invalid chain from sending anything. It cannot turn those actions into one atomic platform operation; use the per-operation receipts when the first item succeeds but a later one fails.
