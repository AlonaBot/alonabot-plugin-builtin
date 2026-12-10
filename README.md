<p align="center">
  <strong>English</strong> · <a href="README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <img src="assets/icons/builtin.svg" alt="AlonaBot Builtin plugin icon" width="96">
</p>

<h1 align="center">AlonaBot Official Builtin Plugin</h1>

<p align="center">Browse image help menus, check identities, and let AI Agents find and manage components from chat.</p>

<p align="center">
  <a href="https://github.com/AlonaBot/alonabot-plugin-builtin/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/AlonaBot/alonabot-plugin-builtin/ci.yml?branch=main&amp;label=CI" alt="CI status"></a>
  <a href="https://github.com/AlonaBot/alonabot-plugin-builtin/releases/latest"><img src="https://img.shields.io/github/v/release/AlonaBot/alonabot-plugin-builtin" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/AlonaBot/alonabot-plugin-builtin" alt="MIT License"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/AlonaBot/alonabot-plugin-builtin" alt="Go version from go.mod"></a>
  <a href="https://hits.sh/github.com/AlonaBot/alonabot-plugin-builtin/"><img src="https://hits.sh/github.com/AlonaBot/alonabot-plugin-builtin.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>
</p>

## Install

**Preinstalled and enabled in the integrated distribution.** Send `/help` in a connected chat. For a standalone install, find **Builtin** in **Plugins → Store** in WebUI, or run:

```fish
alonabot install --source AlonaBot/alonabot-plugin-builtin --yes
```

Disable the old help plugin if you're replacing it to avoid duplicate commands.

## Commands

| Command | What it does |
| --- | --- |
| `/help [plugin] [command]` or `/菜单` | Show available commands as an image, with a text fallback. |
| `/whoami` | Show your user UID and permissions. |
| `/sid` | Show the session SID and chat details. |

The Agent can search the component store and list available commands. Listing installed components or installing one requires a Core administrator.

[Usage and configuration](docs/usage.md) · [Development](docs/development.md) · [Releases](docs/releasing.md) · [MIT](LICENSE)
