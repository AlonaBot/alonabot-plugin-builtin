// Package builtin 提供官方内置插件的公开构造入口。
package builtin

import (
	"embed"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/component"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/handler"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/rpc"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/tool"
)

//go:embed plugin.yaml plugin_config_schema.json i18n assets/icons
var projectFiles embed.FS

// New 创建 Builtin 实例，按顺序登记聊天命令、JSON RPC 和 Agent 工具。
//
// 返回值：已绑定工程资源和处理器的插件；每个实例独立维护帮助菜单字体缓存。
func New() *sdk.Plugin {
	p := sdk.NewPlugin(component.FromFS(projectFiles))
	handler.Register(p)
	rpc.Register(p)
	tool.Register(p)
	return p
}
