# OneBot 11 instance configuration

[简体中文](../zh-CN/configuration.md) · [Documentation index](../../README.md)

These fields configure a single instance. The [configuration schema](../../../adapter_config_schema.json) declares field types, display conditions, and the default mode. [Startup validation](../../../internal/instance/config.go) enforces the mode-specific requirements. See the [instance configuration guide](../../guide/en/configuration.md) for setup examples.

| Field | JSON type | Mode / required | Default, empty values, and limits |
| --- | --- | --- | --- |
| `mode` | string | Both / optional | Omitted or empty means `forward`. Only `forward` and `reverse` are accepted. |
| `ws_url` | string | Forward / required | No default. Must be a `ws://` or `wss://` URL with a hostname and no nonempty fragment. Reverse mode does not use it to connect; if supplied, it must still parse as a URL. |
| `self_id` | string | Reverse / required | No default. Must parse as a positive base-10 signed 64-bit integer. The original string is compared exactly with both `X-Self-ID` and the account ID returned by `get_login_info`. Forward mode takes its account ID from `get_login_info`. |
| `access_token` | string (secret) | Forward / optional; reverse / required | No default. Empty in forward mode means no Bearer header from this field. Reverse mode requires a nonempty value and compares it exactly against the Bearer token or, if no authorization header is present, the `access_token` query parameter. |
| `media_url_base` | string | Both / optional | Omitted or empty lets Core choose the base URL. Used only for `media_ref` when shared-directory delivery is disabled. The adapter passes it to Core without validating the URL at startup. |
| `media_dir` | object | Both / optional | Omitted, `{}`, or both paths empty disables shared-directory delivery; `media_ref` then uses a temporary Core URL. |
| `media_dir.local` | string | Both / required when shared-directory delivery is enabled | No default. Must be nonempty if either path is set. The adapter creates temporary media files in this directory when sending. |
| `media_dir.remote` | string | Both / optional | Omitted or empty uses `local`. This is the same shared directory as seen by the OneBot implementation; the adapter uses this path in the generated `file://` URL. |

Use the JSON types shown above. At the adapter's startup parser, explicit JSON `null` is rejected for `ws_url` and `access_token`, even when the field is not required. For the other fields (including the two nested paths), the parser treats `null` like omission; a mode-specific requirement still applies.
