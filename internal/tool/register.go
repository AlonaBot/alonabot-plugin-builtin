// Package tool 登记 Agent 可发现的 Builtin 工具。
package tool

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	permissionapi "github.com/AlonaBot/AlonaBot/sdk/permission"
	sdktool "github.com/AlonaBot/AlonaBot/sdk/tool"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/tools"
)

// RPC 路径与 Agent 工具共用以下名称；变更会影响外部调用方及已有权限策略。
const (
	// StoreSearchName 查找商店组件。
	StoreSearchName = "store_search"
	// PackagesListName 列出已安装的组件。
	PackagesListName = "packages_list"
	// PackagesInstallName 从可信来源安装组件。
	PackagesInstallName = "packages_install"
	// CommandsListName 查询当前会话可用命令。
	CommandsListName = "commands_list"
)

// Register 登记 Agent 可发现的四个工具；列出与安装组件要求管理员身份。
//
// 参数：
//   - p：接收工具注册的插件实例。
func Register(p *sdk.Plugin) {
	p.Tool(StoreSearchName).
		Description("Search the component store by an optional case-insensitive keyword q and role (plugin, adapter, agent or webui). Matches repository, ID, name, description and tags. Returns repository and component metadata for installation.").
		Access(sdktool.AccessPublic).
		DefaultPolicy(sdktool.DefaultAllow).
		Effect(sdktool.ReadOnly).
		Handle(func(c *sdk.ToolContext, request tools.SearchRequest) (tools.SearchResponse, error) {
			return tools.Search(c, c.Config().String("store_source"), request)
		})

	p.Tool(PackagesListName).
		Description("List installed components with their IDs, names, versions, roles, sources and enabled status. Requires the current user to be a Core administrator.").
		Access(sdktool.AccessPublic).
		DefaultPolicy(sdktool.DefaultAllow).
		Effect(sdktool.ReadOnly).
		Permission(permissionapi.Admin).
		Handle(func(c *sdk.ToolContext, request tools.ListRequest) (tools.PackagesResponse, error) {
			return tools.PackagesList(c, request)
		})

	p.Tool(PackagesInstallName).
		Description("Install a component from a GitHub owner/repo source. Requires the current user to be a Core administrator and authorizes source trust and same-role replacement. Returns the installation result and affected components. An administrator may need to enable the component in WebUI after installation.").
		Access(sdktool.AccessPublic).
		DefaultPolicy(sdktool.DefaultAllow).
		Effect(sdktool.Write).
		Permission(permissionapi.Admin).
		Handle(func(c *sdk.ToolContext, request tools.InstallRequest) (tools.InstallResponse, error) {
			return tools.PackagesInstall(c, request)
		})

	p.Tool(CommandsListName).
		Description("List commands available to the current user in this conversation, including plugin identity and display name, command paths, required/optional/raw-tail parameters, aliases and localized descriptions.").
		Access(sdktool.AccessPublic).
		DefaultPolicy(sdktool.DefaultAllow).
		Effect(sdktool.ReadOnly).
		Handle(func(c *sdk.ToolContext, request tools.ListRequest) (tools.CommandsResponse, error) {
			return tools.CommandsList(c, request)
		})
}
