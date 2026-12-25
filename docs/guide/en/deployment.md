# Deploy and troubleshoot OneBot 11

[Simplified Chinese](../zh-CN/deployment.md) · [Documentation index](../../README.md)

## Deploy media access

HTTPS URLs pass directly to the implementation. Inbound media from the same instance reuses platform file identifiers; inline sources retain `base64://`. Uploaded `media_ref` supports two deployment paths:

- **Shared directory**: configure `"media_dir":{"local":"/adapter-visible/path","remote":"/implementation-visible/path"}`. Empty or omitted `remote` uses `local`. Both paths map to the same directory. The adapter writes random files, and the implementation reads them through `file://`. Files are removed when their last parent operation ends, including failure, cancellation, and unknown outcomes. Create the directory first. The adapter process must be able to create and delete its temporary files; the OneBot implementation only needs to read them.
- **Separate volumes or remote implementation**: omit `media_dir` and use Core temporary media URLs. Set `media_url_base` to a Core address reachable by the implementation, or leave it empty to use Core settings. Retrieval failures preserve the platform error.

Inbound image, video, record, and file become SDK media segments. HTTP/HTTPS `url` values and `base64://` content in `file` support on-demand reads, and cancellation stops slow retrievals. Files with only `file_id` retain their segment, name, size, busid, and file_hash; reads query the URL in the originating group/private chat. `base64://` content is stored in the instance’s temporary directory until the instance stops, and the matching `file` in `PlatformPayload` becomes a short identifier. Other media without a readable source is marked `Unreadable`. `PlatformPayload` otherwise retains the complete original payload.

On the first read of a QQ voice message, the adapter requests MP3 via `get_record` and reuses the same source for subsequent chunks. The OneBot implementation needs FFmpeg. If conversion fails, the adapter uses the original source.

## Troubleshoot connection and delivery

Filter Core/component logs by `adapter_instance_id`. Do not paste credentials or full token-bearing URLs into bug reports.

| Symptom | Check and recover | Confirm recovery |
| --- | --- | --- |
| Forward instance fails to start | Check the endpoint from the adapter host, the token and the implementation's Universal WebSocket setting. First dial/login failure returns immediately; correct the configuration and start the instance again. | A new inbound test message reaches Core. |
| Reverse returns 404, 401, 403 or 409 | 404: check the instance ID and that the instance is running. 401: check the token. 403: check `X-Self-ID` and `X-Client-Role`. 409: stop the duplicate connection and keep a single client. An upgraded WebSocket still must pass `get_login_info`. | The single verified connection delivers a new message. |
| Commands or sends are `UNAVAILABLE` | Check that the current socket passed account verification, especially after reconnecting. A previously written request can have an unknown outcome; check the chat before retrying. | A newly issued operation reaches the correct account. |
| Socket is up but events are missing | Verify array-form reporting. When a slow consumer fills the queue, look for `dropped` in logs; `dropped` reports are not replayed. | A fresh array-form message is accepted and delivered. |
| Text works but images/files fail | From the implementation's host, check access to the temporary Core URL or the mounted directory described above. | A new uploaded test image arrives and is readable. |

## Upgrade or restore

Install the adapter on the Core host, then configure accounts as in the [quickstart](quickstart.md). For an upgrade, check the adapter and Core release notes and save current configuration/state before changing versions. After upgrading, verify a fresh receive, a reply or send, and an uploaded image. If you need to go back, restore the matching component/Core versions and pre-upgrade configuration/state when a migration is involved; do not assume older code can read newer state. Check any plugin-owned [session strings and message handles](usage.md#sessions-and-message-handles) separately.

## Known platform issue

In recorded SnowLuma v2.4.2 tests, some nested resources arrived as XML with `m_resid=""`, losing their body text and child nodes. In this case, `GetSegments[message.ForwardSegment]()` returns the nodes that remain readable alongside the read error. The implementation issue affects complete reads for some reverse group sends and mixed body/child-forward messages.
