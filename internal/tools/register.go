package tools

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	permissionapi "github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/AlonaBot/sdk/tool"
)

// Register 登记 Agent 可发现的四个工具；列出与安装组件要求管理员身份。
//
// 参数：
//   - p：接收工具注册的插件实例。
func Register(p *sdk.Plugin) {
	p.Tool(storeSearchName).
		Description("Search the component store by an optional case-insensitive keyword q and role (plugin, adapter, agent or webui). Matches repository, ID, name, description and tags. Returns repository and component metadata for installation.").
		Access(tool.AccessPublic).
		DefaultPolicy(tool.DefaultAllow).
		Effect(tool.ReadOnly).
		Handle(func(c *sdk.ToolContext, request SearchRequest) (SearchResponse, error) {
			return Search(c, c.Config().String("store_source"), request)
		})

	p.Tool(packagesListName).
		Description("List installed components with their IDs, names, versions, roles, sources and enabled status. Requires the current user to be a Core administrator.").
		Access(tool.AccessPublic).
		DefaultPolicy(tool.DefaultAllow).
		Effect(tool.ReadOnly).
		Permission(permissionapi.Admin).
		Handle(func(c *sdk.ToolContext, request ListRequest) (PackagesResponse, error) {
			return PackagesList(c, request)
		})

	p.Tool(packagesInstallName).
		Description("Install a component from a GitHub owner/repo source. Requires the current user to be a Core administrator and authorizes source trust and same-role replacement. Returns the installation result and affected components. An administrator may need to enable the component in WebUI after installation.").
		Access(tool.AccessPublic).
		DefaultPolicy(tool.DefaultAllow).
		Effect(tool.Write).
		Permission(permissionapi.Admin).
		Handle(func(c *sdk.ToolContext, request InstallRequest) (InstallResponse, error) {
			return PackagesInstall(c, request)
		})

	p.Tool(commandsListName).
		Description("List commands available to the current user in this conversation, including plugin identity and display name, command paths, required/optional/raw-tail parameters, aliases and localized descriptions.").
		Access(tool.AccessPublic).
		DefaultPolicy(tool.DefaultAllow).
		Effect(tool.ReadOnly).
		Handle(func(c *sdk.ToolContext, request ListRequest) (CommandsResponse, error) {
			return CommandsList(c, request)
		})
}
