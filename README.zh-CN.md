<p align="center">
  <a href="README.md">English</a> · <strong>简体中文</strong>
</p>

<p align="center">
  <img src="assets/icons/builtin.svg" alt="AlonaBot 内置插件图标" width="96">
</p>

<h1 align="center">AlonaBot 官方 Builtin 插件</h1>

<p align="center">在聊天中浏览图片帮助菜单、查询身份，并让 AI Agent 搜索与管理组件。</p>

<p align="center">
  <a href="https://github.com/AlonaBot/alonabot-plugin-builtin/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/AlonaBot/alonabot-plugin-builtin/ci.yml?branch=main&amp;label=CI" alt="CI 状态"></a>
  <a href="https://github.com/AlonaBot/alonabot-plugin-builtin/releases/latest"><img src="https://img.shields.io/github/v/release/AlonaBot/alonabot-plugin-builtin" alt="最新 Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/AlonaBot/alonabot-plugin-builtin" alt="MIT License"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/AlonaBot/alonabot-plugin-builtin" alt="go.mod 中的 Go 版本"></a>
  <a href="https://hits.sh/github.com/AlonaBot/alonabot-plugin-builtin/"><img src="https://hits.sh/github.com/AlonaBot/alonabot-plugin-builtin.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>
</p>

## 安装

**整合版已预装并启用。** 接入聊天后发送 `/help` 即可。单独安装时，在 WebUI「插件 → 商店」中安装 **Builtin**，或执行：

```fish
alonabot install --source AlonaBot/alonabot-plugin-builtin --yes
```

如果是替换旧 help 插件，先停用旧插件，避免命令重复。

## 命令

| 命令 | 用途 |
| --- | --- |
| `/help [plugin] [command]` 或 `/菜单` | 查看当前可用命令；图片发送失败时回退到文本。 |
| `/whoami` | 查看自己的 UID 和权限。 |
| `/sid` | 查看会话 SID 和聊天详情。 |

Agent 可以搜索组件商店、查询可用命令。查询已安装组件或安装新组件需要 Core 管理员权限。

[使用与配置](docs/usage.zh-CN.md) · [开发](docs/development.zh-CN.md) · [发布](docs/releasing.zh-CN.md) · [MIT](LICENSE)
