# Packaging and releases

[简体中文](../zh-CN/releasing.md)

Prepare the locked SDK CLI following [development](README.md). The five supported targets are linux/amd64, linux/arm64, windows/amd64, darwin/amd64, and darwin/arm64.

Run these commands at the repository root to write the `linux/amd64` archive to `dist/`. Change `--target` to package another platform.

```fish
env GOWORK=off alonabot check .
env GOWORK=off alonabot pack . --target linux/amd64 --out dist
```

Maintainers prepare `plugin.yaml` and `changelog/<version>/en-US.md` plus `zh-CN.md`. Follow the [AlonaBot changelog guide](https://github.com/AlonaBot/AlonaBot/blob/main/changelog/README.md): describe outcomes, put linked PR numbers in parentheses, and mention only actions readers need to take. After review, publish the matching `v<version>` tag. The release workflow runs the full component checks with race detection alongside packaging. It checks the version, builds five archives, verifies their executables, and publishes notes under `## English` and `## 简体中文`. It removes the first version heading and uses `###` for category headings while retaining body text and fenced code.

Changelogs describe user-visible features and fixes. Include upgrade notes only when that release requires manual migration or has an important consideration for users. Keep SDK commit references, build details and general replacement steps in the development or release guide.

Release assets contain platform `.tar.gz` archives; GitHub provides source downloads. Core reads component identity and version from the packaged `plugin.yaml` and binds the repository source. Upgrade Core to a build with component protocol 3.0 before installing or updating this adapter; stop the component and back up its data before replacement, retaining its ID, source, and data directory.

[Core release maintenance](https://github.com/AlonaBot/AlonaBot/blob/main/docs/development/releasing.md)

The workflow verifies all five targets and installs and activates the Linux amd64 archive in a temporary Core. Once checks pass and the draft is ready, `FlanChanXwO` approves publication in `release-approval`.
