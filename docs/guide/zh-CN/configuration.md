# 配置 OneBot 11 账号

[English](../en/configuration.md) · [文档索引](../../README.md)

Adapter 能访问实现端时选**正向**，需要实现端主动连接 Core 时选**反向**。配置仅作用于当前账号实例，不影响其他 OneBot 账号。启动前填好配置；修改连接地址、凭证或账号身份后，重启该实例，并用一条新消息确认生效。

## 配置实例

字段、默认值与适用条件见[配置字段参考](../../reference/zh-CN/configuration.md)。

在 Core 的 `adapters.onebot11` 下指定 `package: "alonabot-adapter-onebot11"`，在 `instances` 中配置各实例。

### 正向 WebSocket

填写实现端的 Universal WebSocket 地址，不是 HTTP API 地址。正向凭证在 Adapter 侧可选；实现端要求鉴权时应与实现端一致。两种模式都需启用数组格式上报。

```json
{
  "mode": "forward",
  "ws_url": "ws://127.0.0.1:3001",
  "access_token": "平台端设置的凭证"
}
```

### 反向 WebSocket

反向实例启动后会等待实现端连入，启动成功不代表可以收发。

```json
{"mode":"reverse","self_id":"123456789","access_token":"平台凭证"}
```

实现端连接 `<Core base_url>/plugins/alonabot-adapter-onebot11/ws/<instance_id>`，使用实际实例 ID 和实现端可达的 WebSocket 地址。发送 `Authorization: Bearer <access_token>`、`X-Self-ID: <self_id>` 和 `X-Client-Role: Universal`。不发 `Authorization` 请求头时，可通过 `access_token` 查询参数传入凭证；反向凭证不能为空。

共享存储、容器隔离和远程媒体取件见[媒体部署](deployment.md#媒体部署)。鉴权或账号复核失败见[连接与交付排查](deployment.md#排查连接与交付)。
