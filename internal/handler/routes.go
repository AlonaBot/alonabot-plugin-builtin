// Package handler 集中登记聊天命令；RPC 与 Agent 工具由 tools 包单独登记。
package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/handler/help"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/handler/identity"
)

// route 列出菜单命令的匹配值、展示信息与 SDK 处理函数。
type route struct {
	value       string
	aliases     []string // 每个元素单独登记，不作为多段路径。
	description string
	handle      any // SDK 接受包含类型化参数或只有命令上下文的函数。
}

// Register 按列表顺序在 p 上登记三个菜单命令。帮助菜单的字体缓存仅供该实例复用。
//
// 参数：
//   - p：接收命令注册的插件实例。
func Register(p *sdk.Plugin) {
	helpMenu := help.New()
	routes := []route{
		{
			value:       "help",
			aliases:     []string{"菜单"},
			description: "Show the image help menu",
			handle:      helpMenu.Show,
		},
		{
			value:       "whoami",
			description: "Show your user ID and permissions",
			handle:      identity.Whoami,
		},
		{
			value:       "sid",
			description: "Show session ID and chat details",
			handle:      identity.SID,
		},
	}

	for _, r := range routes {
		command := p.Command(r.value)
		for _, alias := range r.aliases {
			command.Alias(alias)
		}
		command.Menu().Description(r.description).Handle(r.handle)
	}
}
