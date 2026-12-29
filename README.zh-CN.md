<p align="center">
  <a href="README.md">English</a> · <strong>简体中文</strong>
</p>

<p align="center">
  <img src="assets/icons/builtin.svg" alt="AlonaBot 内置插件图标" width="96">
</p>

<h1 align="center">AlonaBot 官方 Builtin 插件</h1>

<p align="center">在聊天中浏览图片帮助菜单、查询身份，并让 AI Agent 搜索与管理组件。</p>

<p align="center">
  <a href="https://github.com/AlonaBot/alonabot-plugin-builtin/actions/workflows/ci.yml"><img src="https://github.com/AlonaBot/alonabot-plugin-builtin/actions/workflows/ci.yml/badge.svg?branch=main" alt="Quality gate"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27.5-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.27.5"></a>
  <a href="#安装"><img src="https://img.shields.io/badge/AlonaBot%20Protocol-3.0-22B8CF?style=flat-square" alt="AlonaBot component protocol 3.0"></a>
  <a href="https://hits.sh/github.com/AlonaBot/alonabot-plugin-builtin/"><img src="https://hits.sh/github.com/AlonaBot/alonabot-plugin-builtin.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>
</p>

## 安装

从源码构建的插件仅支持**组件协议 3.0**。请用 `go.mod` 锁定的 SDK 构建 CLI，并成套升级 Core 和全部组件，不能混用协议 2 的包。

**整合版已预装并启用。** 接入聊天后发送 `/help` 即可。单独安装时，在 WebUI「插件 → 商店」中安装 **Builtin**，或执行：

```fish
alonabot plugin install --source AlonaBot/alonabot-plugin-builtin --yes
```

如果是替换旧 help 插件，先停用旧插件，避免命令重复。

## 命令

| 命令 | 用途 |
| --- | --- |
| `/help [plugin] [command]` 或 `/菜单` | 查看当前可用命令；图片发送失败时回退到文本。 |
| `/whoami` | 查看自己的 UID 和权限。 |
| `/sid` | 查看会话 SID 和聊天详情。 |
| `/plugin install <owner/repo>` | 从 GitHub 安装组件，仅限 Core 管理员。 |
| `/plugin update <名称或 ID>` | 将组件更新到最新版本，仅限 Core 管理员。 |

Agent 可以搜索组件商店、查询可用命令。查询、安装和更新组件需要 Core 管理员权限。

[使用与配置](docs/guide/zh-CN/usage.md) · [开发](docs/development/zh-CN/README.md) · [发布](docs/development/zh-CN/releasing.md) · [MIT](LICENSE)
