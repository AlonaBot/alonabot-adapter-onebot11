# 0.7.0 - 2026-12-29

## 新增

- 可以查询当前群的文件容量、根目录和子目录，创建或删除文件夹，以及删除群文件。群历史中的消息引用可用于后续操作。 ([#66](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/66))

## 变更

- 平台动作声明了所需权限和适用的聊天类型。群管理动作只在对应的群内提供。 ([#62](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/62), [#63](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/63))

## 修复

- 撤回消息时会核对同步回执。删除群文件时会检查平台返回的失败信息，并在平台提供成功列表时核对目标文件 ID。 ([#66](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/66))
