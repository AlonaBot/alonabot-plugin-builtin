# Builtin 参考

字段见[配置 Schema](../../../plugin_config_schema.json)。

| 字段 | 默认值 | 用途 |
| --- | --- | --- |
| `dark` | `false` | 使用深色帮助菜单。 |
| `store_source` | `AlonaBot/plugin-store` | GitHub `owner/repo`；`store.json` 位于 `index` 分支。 |

商店查找采用首个成功解码的镜像并取消另一请求。可按角色筛选，也可对字段和标签做忽略大小写的子串匹配。角色包括 plugin、adapter、agent、webui。

工具前缀为 `alonabot-plugin-builtin-official/`，JSON RPC 路径为 `/<名称>`，`packages_update` 只提供工具。Core 根据原操作者执行权限检查。

| 名称 | 输入 | 返回 | 需要 Core 管理员 |
| --- | --- | --- | --- |
| `store_search` | 可选 `q`、`role` | 匹配索引的 `items` | 否 |
| `packages_list` | `{}` | 已安装组件 `items` | 是 |
| `packages_install` | `{"source":"owner/repo"}` | `package` 和 `affected`，部分结果可与错误同时返回 | 是 |
| `packages_update` | `{"id":"组件 ID"}` | `package` 和 `affected`；版本不变表示已是最新 | 是 |
| `commands_list` | `{}` | 原会话和操作者可用的 `commands` | 否 |

安装要求来源可信，替换组件须为同类。安装后可能还需要在 WebUI 启用。更新会重启组件；正在处理当前调用的组件（例如 Agent 调用工具时的 Agent 和 Builtin）须在 WebUI 更新。SDK 具名载荷及入口名称见[实现](../../../internal/tool/)。
