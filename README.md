<p align="center">
  <strong>English</strong> · <a href="README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <img src="assets/icons/builtin.svg" alt="AlonaBot Builtin plugin icon" width="96">
</p>

<h1 align="center">AlonaBot Official Builtin Plugin</h1>

<p align="center">Browse image help menus, check identities, and let AI Agents find and manage components from chat.</p>

<p align="center">
  <a href="https://github.com/AlonaBot/alonabot-plugin-builtin/actions/workflows/ci.yml"><img src="https://github.com/AlonaBot/alonabot-plugin-builtin/actions/workflows/ci.yml/badge.svg?branch=main" alt="Quality gate"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27.3-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.27.3"></a>
  <a href="#install"><img src="https://img.shields.io/badge/AlonaBot%20Protocol-3.0-22B8CF?style=flat-square" alt="AlonaBot component protocol 3.0"></a>
  <a href="https://hits.sh/github.com/AlonaBot/alonabot-plugin-builtin/"><img src="https://hits.sh/github.com/AlonaBot/alonabot-plugin-builtin.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>
</p>

## Install

Source builds require **component protocol 3.0**. Build the CLI from the SDK pinned in `go.mod`. Upgrade Core and all components together; protocol 2 packages cannot run on this Core.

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
| `/clear` | Core admins only. Immediately deletes this session's archived messages without confirmation. |

The Agent can search the component store and list available commands. Listing installed components or installing one requires a Core administrator.

[Usage and configuration (Chinese)](docs/agent/usage.md) · [Development (Chinese)](docs/agent/development.md) · [Releases (Chinese)](docs/agent/releasing.md) · [MIT](LICENSE)
