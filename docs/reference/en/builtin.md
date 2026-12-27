# Builtin reference

Matches the [configuration schema](../../../plugin_config_schema.json).

| Field | Default | Purpose |
| --- | --- | --- |
| `dark` | `false` | Use the dark help-menu theme. |
| `store_source` | `AlonaBot/plugin-store` | GitHub `owner/repo` with `store.json` on its `index` branch. |

Store search uses the first successfully decoded mirror, cancels the other request, and filters by optional role and a case-insensitive substring in fields or tags. Roles are plugin, adapter, agent, and webui.

Tools use the `alonabot-plugin-builtin-official/` prefix. JSON RPC uses `/<name>`; `packages_update` is available only as a tool. Core enforces the original actor's permissions.

| Name | Input | Result | Core admin |
| --- | --- | --- | --- |
| `store_search` | Optional `q`, `role` | `items` of matching index entries | No |
| `packages_list` | `{}` | `items` of installed components | Yes |
| `packages_install` | `{"source":"owner/repo"}` | `package`, `affected`; partial results and errors can coexist | Yes |
| `packages_update` | `{"id":"component ID"}` | `package` and `affected`; an unchanged version means the component was already up to date | Yes |
| `commands_list` | `{}` | `commands` scoped to the original conversation and actor | No |

Installing requires a trusted source and the same role for replacements. New components may need to be enabled in WebUI. An update restarts the component. Update a component that is handling the current call, such as the Agent and Builtin when the Agent calls the tool, in the WebUI. SDK request/response types and registration names are listed in the [source](../../../internal/tool/).
