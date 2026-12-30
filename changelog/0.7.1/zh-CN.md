# 0.7.1 - 2026-12-30

## 新增

- 可以读取最近的私聊消息，或从指定消息向前翻页。支持撤销自己的表情回应、查询群消息的表情回应者，以及解析回应变化通知。 ([#74](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/74))
- 可以移动和重命名群文件、查询群荣誉和禁言名单、管理群精华消息和公告，以及解析群名片和精华消息变化通知。 ([#75](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/75))

## 修复

- 查询单条消息时会核对消息 ID 和所属会话。群历史查询失败或归属校验未通过时，不再返回未核验的消息。 ([#78](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/78))

## 兼容性说明

- 在 NapCat 上，如果 `get_msg` 未返回机器人自发私聊消息的收件人，单条查询会失败。翻页时请选择对方发来的可核验消息作为起点；如果整页都是这类自发消息，就无法从该页继续向前翻阅。 ([#74](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/74), [#78](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/78))
