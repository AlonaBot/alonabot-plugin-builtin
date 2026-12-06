// Package builtin 集中登记官方内置命令、服务与 Agent 工具。
//
// Register 连接 SDK 路由与 handler 包中的命令处理函数。
package builtin

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	permissionapi "github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/AlonaBot/sdk/rpc"
	"github.com/AlonaBot/AlonaBot/sdk/tool"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/builtin/handler"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/menu"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/tools"
)

const (
	storeSearchName     = "store_search"
	packagesListName    = "packages_list"
	packagesInstallName = "packages_install"
	commandsListName    = "commands_list"
)

// Register 在根插件登记帮助与身份命令、四项 JSON RPC 及对应的 Agent 工具。
func Register(p *sdk.Plugin) {
	// 1. 登记图片帮助与身份命令，帮助命令按插件实例共享字体缓存。
	fonts := &menu.FontCache{}
	p.Command("help").Alias("菜单").Menu().Description("Show the image help menu").Handle(func(c *sdk.CommandContext, arguments handler.HelpArguments) error {
		return handler.Help(c, arguments, fonts, c.Config().Bool("dark"))
	})
	p.Command("whoami").Menu().Description("Show your user ID and permissions").Handle(handler.Whoami)
	p.Command("sid").Menu().Description("Show session ID and chat details").Handle(handler.SID)

	// 2. 保留原有 RPC 目标与访问规则。
	rpc.Register(p, rpc.JSON[tools.SearchRequest, tools.SearchResponse]("/"+storeSearchName)).Access(rpc.AccessPublic).
		Handle(func(c *sdk.RPCContext, request tools.SearchRequest) (tools.SearchResponse, error) {
			return tools.Search(c, c.Config().String("store_source"), request)
		})

	rpc.Register(p, rpc.JSON[tools.ListRequest, tools.PackagesResponse]("/"+packagesListName)).Access(rpc.AccessPublic).Permission(permissionapi.Admin).
		Handle(func(c *sdk.RPCContext, request tools.ListRequest) (tools.PackagesResponse, error) {
			return tools.PackagesList(c, request)
		})

	rpc.Register(p, rpc.JSON[tools.InstallRequest, tools.InstallResponse]("/"+packagesInstallName)).Access(rpc.AccessPublic).Permission(permissionapi.Admin).
		Handle(func(c *sdk.RPCContext, request tools.InstallRequest) (tools.InstallResponse, error) {
			return tools.PackagesInstall(c, request)
		})

	rpc.Register(p, rpc.JSON[tools.ListRequest, tools.CommandsResponse]("/"+commandsListName)).Access(rpc.AccessPublic).
		Handle(func(c *sdk.RPCContext, request tools.ListRequest) (tools.CommandsResponse, error) {
			return tools.CommandsList(c, request)
		})

	// 3. 独立登记 Agent 工具，维持原有策略身份、权限与副作用。
	tool.Register(p, tool.Tool[tools.SearchRequest, tools.SearchResponse]{
		Descriptor: tool.Descriptor{
			Name:          storeSearchName,
			Description:   "Search the component store by an optional case-insensitive keyword q and role (plugin, adapter, agent or webui). Matches repository, ID, name, description and tags. Returns repository and component metadata for installation.",
			Access:        tool.AccessPublic,
			DefaultPolicy: tool.DefaultAllow,
			Effect:        tool.ReadOnly,
		},
		Handler: func(c *sdk.ToolContext, request tools.SearchRequest) (tools.SearchResponse, error) {
			return tools.Search(c, c.Config().String("store_source"), request)
		},
	})

	tool.Register(p, tool.Tool[tools.ListRequest, tools.PackagesResponse]{
		Descriptor: tool.Descriptor{
			Name:          packagesListName,
			Description:   "List installed components with their IDs, names, versions, roles, sources and enabled status. Requires the current user to be a Core administrator.",
			Access:        tool.AccessPublic,
			DefaultPolicy: tool.DefaultAllow,
			Effect:        tool.ReadOnly,
			Permission:    permissionapi.Admin,
		},
		Handler: func(c *sdk.ToolContext, request tools.ListRequest) (tools.PackagesResponse, error) {
			return tools.PackagesList(c, request)
		},
	})

	tool.Register(p, tool.Tool[tools.InstallRequest, tools.InstallResponse]{
		Descriptor: tool.Descriptor{
			Name:          packagesInstallName,
			Description:   "Install a component from a GitHub owner/repo source. Requires the current user to be a Core administrator and authorizes source trust and same-role replacement. Returns the installation result and affected components. An administrator may need to enable the component in WebUI after installation.",
			Access:        tool.AccessPublic,
			DefaultPolicy: tool.DefaultAllow,
			Effect:        tool.Write,
			Permission:    permissionapi.Admin,
		},
		Handler: func(c *sdk.ToolContext, request tools.InstallRequest) (tools.InstallResponse, error) {
			return tools.PackagesInstall(c, request)
		},
	})

	tool.Register(p, tool.Tool[tools.ListRequest, tools.CommandsResponse]{
		Descriptor: tool.Descriptor{
			Name:          commandsListName,
			Description:   "List commands available to the current user in this conversation, including plugin identity and display name, command paths, required/optional/variadic parameters, aliases and localized descriptions.",
			Access:        tool.AccessPublic,
			DefaultPolicy: tool.DefaultAllow,
			Effect:        tool.ReadOnly,
		},
		Handler: func(c *sdk.ToolContext, request tools.ListRequest) (tools.CommandsResponse, error) {
			return tools.CommandsList(c, request)
		},
	})
}
