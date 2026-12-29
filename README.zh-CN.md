<p align="center">
  <a href="README.md">English</a> · 简体中文
</p>

<p align="center">
  <img src="assets/onebot.png" alt="OneBot 标识" width="128">
</p>

<h1 align="center">AlonaBot OneBot 11 适配器</h1>

<p align="center">通过正向或反向 Universal WebSocket，将 OneBot 11 实现端接入 AlonaBot。</p>

<p align="center">
  <a href="https://github.com/AlonaBot/alonabot-adapter-onebot11/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/AlonaBot/alonabot-adapter-onebot11/ci.yml?branch=main&amp;label=CI" alt="CI 状态"></a>
  <a href="https://github.com/AlonaBot/alonabot-adapter-onebot11/releases/latest"><img src="https://img.shields.io/github/v/release/AlonaBot/alonabot-adapter-onebot11" alt="最新 Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/AlonaBot/alonabot-adapter-onebot11" alt="MIT License"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/AlonaBot/alonabot-adapter-onebot11?branch=main" alt="go.mod 中的 Go 版本"></a>
</p>

## 安装

需要 支持组件协议 3.0 的 AlonaBot Core，以及运行中的 OneBot 11 实现端。在 WebUI 的「插件 → 商店」中安装 **OneBot 11**，也可在运行 Core 的机器上执行：

```sh
alonabot plugin install alonabot-adapter-onebot11
```

按[快速开始](docs/guide/zh-CN/quickstart.md)启用 Universal WebSocket、添加账号并验证首次连接。组件 ID：`alonabot-adapter-onebot11`；平台标识：`onebot11`。

## 配置

正向与反向 WebSocket 的设置见[实例配置](docs/guide/zh-CN/configuration.md)，字段及默认值见[配置参考](docs/reference/zh-CN/configuration.md)。

## 平台能力

- 支持正向和反向 WebSocket，连接时复核账号，正向断开后自动重连。未连上实现端时，账号显示「重连中」和原因。
- 支持私聊与群聊的媒体、引用回复和嵌套转发。上传媒体可通过 Core 临时 URL 或共享目录交付。
- 支持发送前预检、部分成功回执，并向插件提供类型化的事件与动作 API。

依赖实现端的功能和暂不支持的操作见[平台能力](docs/guide/zh-CN/usage.md)。

## 文档

[消息片段构造函数](message/) · [使用指南](docs/guide/zh-CN/usage.md) · [源码开发](docs/development/zh-CN/README.md) · [全部文档](docs/README.md)

许可：[MIT](LICENSE)。[OneBot 标识](https://github.com/botuniverse/onebot/blob/d533f0fca3bd14781d4461776dba8d907d9de253/specs/assets/images/logo.png)由 OneBot Community 提供，以 MIT 许可原样使用；版权声明已保留在 [LICENSE](LICENSE) 中。
