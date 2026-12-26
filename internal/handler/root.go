// Package handler 登记 Builtin 的聊天命令。
package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/handler/component"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/handler/help"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/handler/identity"
)

// Register 登记帮助、身份查询与组件管理命令。组件管理只对 Core 管理员开放。帮助菜单的字体缓存仅供该实例复用。
//
// 参数：
//   - p：接收命令注册的插件实例。
func Register(p *sdk.Plugin) {
	helpMenu := help.New()
	p.Command("help").
		Alias("菜单").
		Menu().
		Description("Show the image help menu").
		Handle(helpMenu.Show)

	p.Command("whoami").
		Menu().
		Description("Show your user ID and permissions").
		Handle(identity.Whoami)

	p.Command("sid").
		Menu().
		Description("Show session ID and chat details").
		Handle(identity.SID)

	plugins := p.Group("plugin").Permission(permission.Admin)
	plugins.Command("install").
		Description("Install a component from a GitHub repository").
		Continue().
		Handle(component.Install)

	plugins.Command("update").
		Description("Update an installed component to its latest release").
		Continue().
		Handle(component.Update)
}
