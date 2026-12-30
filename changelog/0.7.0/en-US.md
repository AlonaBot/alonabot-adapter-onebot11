# 0.7.0 - 2026-12-29

## Added

- You can inspect storage use, browse folders, create or remove folders and delete files in the current group. Group history now includes message references for later actions. ([#66](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/66))

## Changed

- Platform actions declare their required permissions and supported chat types. Group management actions are available only in the relevant group. ([#62](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/62), [#63](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/63))

## Fixed

- Message recalls require a synchronous acknowledgement. When deleting a group file, the adapter checks for reported failures and verifies the file ID if the platform returns a list of deleted files. ([#66](https://github.com/AlonaBot/alonabot-adapter-onebot11/pull/66))
