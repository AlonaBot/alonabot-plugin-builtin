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
</p>

## Features

- **Three-level image help**: send `/help` to browse plugins, their commands, and full usage. Select by number, name, alias, or partial match.
- **Light and dark themes**: images are drawn in pure Go. The overview shows three plugin cards per row; command details include parameters, aliases, and descriptions.
- **Commands for the current conversation**: use the command list Core has filtered by conversation admission, user permissions, and language.
- **Text when images fail**: font loading, rendering, upload, or delivery failures produce a text menu for the selected level.
- **User and session identities**: use `/whoami` and `/sid` to get IDs, the instance, and chat type for access-list configuration.
- **Agent tools**: search the component store and list available commands. Core administrators can also list installed components and install components.

### Chat commands

| Command | Alias | Purpose |
| --- | --- | --- |
| `/help [plugin] [command]` | `/菜单` | Overview → plugin details → command details |
| `/whoami` | — | Show copyable user UID, usage hint, and permission details |
| `/sid` | — | Show copyable session SID, usage hint, and chat details |

For example, send `/help Builtin` to list this plugin's commands, then `/help Builtin whoami` to see usage. The official Agent provides `/new` to start a new conversation. See the [usage guide](docs/usage.md) for more ways to select commands.

### Agent tools

Full tool names are `alonabot-plugin-builtin-official/<name>`. The default invocation policy is allow; administrators can adjust tool policies.

| Name | Input | Purpose and permissions |
| --- | --- | --- |
| `store_search` | Optional `q`, `role` | Read-only store search; role can be `plugin`, `adapter`, `agent`, or `webui` |
| `packages_list` | `{}` | Read-only query of installed component identities and enabled status; requires a Core administrator |
| `packages_install` | `source: "owner/repo"` | Install a component and return the result and affected components; requires a Core administrator |
| `commands_list` | `{}` | Read-only query of available commands, including plugin, path, parameters, aliases, and descriptions |

An installation call authorizes source trust and same-role replacement. An administrator may need to enable the component in WebUI afterward. See the [usage guide](docs/usage.md#use-the-agent-tools) for input and output details.

## Installation

**Preinstalled and enabled in the integrated distribution.** Start AlonaBot and send `/help` in a connected chat to open the menu.

To install separately, find **Builtin** under **Plugins → Store** in WebUI and install it with one click, or run:

```fish
alonabot install alonabot-plugin-builtin-official
```

Installing by ID reads the matching platform package from `packages/` beside the AlonaBot executable. To install directly from GitHub Releases, use `alonabot install --source AlonaBot/alonabot-plugin-builtin --yes`.

The component ID is declared in [plugin.yaml](plugin.yaml). After installation, confirm that the plugin is enabled in WebUI. When migrating from the old help plugin, disable it to avoid duplicate commands. See [go.mod](go.mod) for the SDK version used by the current source.

## Configuration

Edit these options in the plugin's WebUI settings:

| Field | Description | Default |
| --- | --- | --- |
| `dark` | Boolean; set to `true` for dark help menus | `false` |
| `store_source` | GitHub repository containing the store index, in `owner/repo` format | `AlonaBot/plugin-store` |

The configuration is defined in [plugin_config_schema.json](plugin_config_schema.json). For example, use dark menus with the default store:

```json
{
  "dark": true,
  "store_source": "AlonaBot/plugin-store"
}
```

## Development

The Go module is `github.com/AlonaBot/alonabot-plugin-builtin`; [go.mod](go.mod) specifies the toolchain version. Fonts ship in `assets/fonts/`, are read from the package directory at runtime, and use the [SIL Open Font License](assets/fonts/OFL.txt).

Run `go run ./cmd/alonabot-plugin-builtin` from the repository root, enter `/whoami` or `/help`, and press Ctrl-C to stop. Plain Go builds and embedded hosts use text help menus; CLI development runs and installed packages retain fonts and image help.

- [Development guide](docs/development.md): source layout, local runs, and validation.
- [Contributing](CONTRIBUTING.md) and [coding standards](docs/coding-standards.md): contribution workflow and conventions.
- [Release guide](docs/releasing.md): packaging and releases.
- [AlonaBot documentation](https://alonabot.github.io/): installation and general usage.
- [AlonaBot Core repository](https://github.com/AlonaBot/AlonaBot): Core, SDK, and protocol.

License: [MIT](LICENSE).
