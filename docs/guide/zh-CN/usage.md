# 使用 Builtin

在已连接的聊天里发送 `/help`。整合版已预装并启用 Builtin；独立安装用组件商店或[安装命令](../../../README.zh-CN.md#安装)。

## 浏览命令

- 用 `/help` 或 `/菜单` 浏览插件；`/help 1` 打开第一个插件，`/help 1 1` 则打开它的第一条命令。
- `/help Builtin` 按显示名查找；`/help builtin whoami` 选命令。也支持插件 ID、完整命令路径和别名。匹配顺序是有效序号、忽略大小写的精确匹配、前缀、子串。
- 菜单只展示当前会话及操作者可用的命令，可见范围改变时编号可能变化。歧义会列出带编号的候选。字体、上传或图片发送不可用时，同层级用文字回复。

## 复制身份

`/sid` 返回会话，例如 `tg1:group:-100123#45`，以及去掉话题的 Chat SID。`/whoami` 返回 `平台:用户ID` 格式的 UID 和当前权限。不支持富文本时用纯文本回复。开始新对话使用官方 Agent 的 `/new`。

## 安装和更新组件

Core 管理员可以在聊天里管理组件：

- `/plugin install <owner/repo>` 从 GitHub Release 安装组件。新组件默认停用，需在 WebUI 启用。
- `/plugin update <名称或 ID>` 把已安装的组件更新到最新版本，已是最新时不重启。名称的匹配方式与 `/help` 相同，有多个匹配时会列出候选。

Builtin 执行这两条命令，因此要在 WebUI 更新 Builtin 自己。

## 配置或调用

[配置与工具参考](../../reference/zh-CN/builtin.md)列出主题、商店及调用契约。在 WebUI 设置配置；运行终端实例或验证图片菜单见[开发指南](../../development/zh-CN/README.md)。
