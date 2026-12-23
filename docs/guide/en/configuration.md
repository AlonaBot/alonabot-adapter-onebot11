# Configure a OneBot 11 account

[Simplified Chinese](../zh-CN/configuration.md) · [Documentation index](../../README.md)

Use **forward** when the adapter can reach the OneBot implementation. Use **reverse** when the implementation should dial Core. The configuration applies to one account instance, not all OneBot accounts. Set values before starting it; if changing endpoints, tokens, or identity settings, restart that instance and verify receipt of a fresh message.

## Configure an instance

See the [configuration reference](../../reference/en/configuration.md) for fields, defaults, and when they apply.

Under Core's `adapters.onebot11`, set `package: "alonabot-adapter-onebot11"` and configure accounts in `instances`.

### Forward WebSocket

Use the implementation’s Universal WebSocket address, not its HTTP API address. The token is optional in the adapter, but must match the implementation when required there. Both modes need array-form message reports.

```json
{
  "mode": "forward",
  "ws_url": "ws://127.0.0.1:3001",
  "access_token": "the implementation's credential"
}
```

### Reverse WebSocket

A reverse instance starts and waits for the implementation to connect; starting alone does not confirm that messages can be sent.

```json
{"mode":"reverse","self_id":"123456789","access_token":"platform credential"}
```

The OneBot implementation dials `<Core base_url>/plugins/alonabot-adapter-onebot11/ws/<instance_id>`; use the actual instance ID and a WebSocket URL reachable from the implementation. Send `Authorization: Bearer <access_token>`, `X-Self-ID: <self_id>`, and `X-Client-Role: Universal`. With no `Authorization` header, the `access_token` query parameter is accepted instead. The reverse token must not be empty.

For shared storage, separate containers, or remote media, see [deployment](deployment.md#deploy-media-access). For credential and identity errors, see [connection and delivery troubleshooting](deployment.md#troubleshoot-connection-and-delivery).
