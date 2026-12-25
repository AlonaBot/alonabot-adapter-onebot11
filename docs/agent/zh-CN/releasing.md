# 打包与发布

[English](../en/releasing.md)

先按[开发指南](development.md)准备锁定 SDK 的 CLI。支持 linux/amd64、linux/arm64、windows/amd64、darwin/amd64、darwin/arm64 五目标。

在仓库根目录运行以下命令，将 `linux/amd64` 归档写入 `dist/`。打包其他平台时替换 `--target` 的值。

```fish
env GOWORK=off alonabot check .
env GOWORK=off alonabot pack . --target linux/amd64 --out dist
```

维护者准备 `plugin.yaml` 和 `changelog/<版本>/en-US.md`、`zh-CN.md`。按 [AlonaBot 更新日志约定](https://github.com/AlonaBot/AlonaBot/blob/main/changelog/README.zh-CN.md)写明实际变化；PR 链接放在条目末尾的括号内，有实际操作要求时才说明。 审查后发布匹配的 `v<版本>` tag。发布工作流先运行含 race 测试的完整组件检查，再核对版本、构建五平台归档、检查包内 LICENSE，并按 `## English`、`## 简体中文` 生成正文；跳过首个版本标题，分类统一为 `###`，保留正文和 fenced code。

Changelog 记录用户可见的功能和修复；仅在本版需要手动迁移或有必要注意事项时添加升级说明。SDK 提交号、构建过程和通用替换步骤保留在开发或发布指南中。

发行资产提供各平台 `.tar.gz` 归档，源码下载由 GitHub 提供。Core 从包内 `plugin.yaml` 读取组件身份与版本并绑定仓库来源。安装或更新本适配器前先将 Core 升级到支持组件协议 3.0 的版本；替换前停止组件并备份数据，保留组件 ID、来源和数据目录。

[Core 发行维护](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/releasing.md)
