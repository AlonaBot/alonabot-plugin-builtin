// Package handler 登记 Builtin 的聊天命令。
package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	permissionapi "github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/handler/help"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/handler/identity"
)

// Register 登记帮助、身份查询与归档清除命令。帮助菜单的字体缓存仅供该实例复用。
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

	p.Command("clear").
		Menu().
		Permission(permissionapi.Admin).
		Description("Immediately delete this session's archived messages (Core admins only)").
		Handle(clearHistory)
}
