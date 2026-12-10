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
</p>

## 安装

**整合发行已预装并启用。** 启动 AlonaBot 后，在已接入的聊天中发送 `/help` 即可查看菜单。

单独安装时，在 WebUI「插件 → 商店」中找到 **Builtin** 并一键安装，或执行：

```fish
alonabot install alonabot-plugin-builtin-official
```

按 ID 安装会读取 AlonaBot 可执行文件旁 `packages/` 中的对应平台包。直接从 GitHub Release 安装可使用 `alonabot install --source AlonaBot/alonabot-plugin-builtin --yes`。

组件 ID 见 [plugin.yaml](plugin.yaml)。安装后在 WebUI 确认插件已启用；从旧 help 插件迁移时，停用旧插件以避免重复命令。当前源码使用 [AlonaBot SDK v0.6.0](go.mod)。

## 聊天命令

菜单只显示当前用户在当前会话中可用的命令。帮助图由 Go 绘制；字体加载、绘图、上传或发图失败时，改发同一级菜单的文本。

| 命令 | 别名 | 用途 |
| --- | --- | --- |
| `/help [plugin] [command]` | `/菜单` | 总览 → 插件详情 → 命令详情 |
| `/whoami` | — | 显示可直接复制的用户 UID、用途说明与权限详情 |
| `/sid` | — | 显示可直接复制的会话 SID、用途说明与会话详情 |

例如，发送 `/help Builtin` 查看本插件命令，再发送 `/help Builtin whoami` 查看用法。开始新对话的 `/new` 由官方 Agent 提供。更多选择方式见[使用指南](docs/usage.zh-CN.md)。

## Agent 工具

完整工具名称为 `alonabot-plugin-builtin-official/<名称>`，默认调用策略为允许，管理员可调整工具策略。

| 名称 | 输入 | 用途与权限 |
| --- | --- | --- |
| `store_search` | 可选 `q`、`role` | 只读搜索商店；角色可选 `plugin`、`adapter`、`agent`、`webui` |
| `packages_list` | `{}` | 只读查询已装组件的身份与启用状态；要求 Core 管理员身份 |
| `packages_install` | `source: "owner/repo"` | 安装组件，返回安装结果与受影响组件；要求 Core 管理员身份 |
| `commands_list` | `{}` | 只读查询当前会话可用命令的插件、路径、参数、别名和说明 |

组件安装调用包含来源信任与同类替换授权；安装后可能需要管理员在 WebUI 启用。输入输出详情见[使用指南](docs/usage.zh-CN.md#让-agent-使用工具)。

## 配置

在 WebUI 的插件配置中编辑以下选项：

| 字段 | 说明 | 默认值 |
| --- | --- | --- |
| `dark` | 布尔值；设为 `true` 使用深色帮助菜单 | `false` |
| `store_source` | `store_search` 查询的 GitHub 商店索引仓库，格式为 `owner/repo` | `AlonaBot/plugin-store` |

配置定义见 [plugin_config_schema.json](plugin_config_schema.json)。例如，保留默认商店并切换为深色菜单：

```json
{
  "dark": true,
  "store_source": "AlonaBot/plugin-store"
}
```

## 开发

Go 模块为 `github.com/AlonaBot/alonabot-plugin-builtin`，工具链版本由 [go.mod](go.mod) 指定。字体随 `assets/fonts/` 分发，运行时从包目录读取，遵循 [SIL Open Font License](assets/fonts/OFL.txt)。

在仓库根目录执行 `go run ./cmd/alonabot-plugin-builtin`，输入 `/whoami` 或 `/help`，按 Ctrl-C 停止。普通 Go 构建与嵌入宿主使用文本帮助菜单，CLI 开发运行和安装包仍包含字体并支持图片帮助。

- [开发指南](docs/development.zh-CN.md)：源码结构、本地运行与验证。
- [贡献指南](CONTRIBUTING.zh-CN.md)与[编码规范](docs/coding-standards.zh-CN.md)：贡献流程和编码约定。
- [发布指南](docs/releasing.zh-CN.md)：打包与发布流程。
- [AlonaBot 文档站](https://alonabot.github.io/)：安装与通用使用。
- [AlonaBot Core 仓库](https://github.com/AlonaBot/AlonaBot)：Core、SDK 与协议。

License：[MIT](LICENSE)。
