// Package tool 登记 Agent 可发现的 Builtin 工具，并提供 RPC 共用的调用载荷。
package tool

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/command"
	"github.com/AlonaBot/AlonaBot/sdk/packages"
	permissionapi "github.com/AlonaBot/AlonaBot/sdk/permission"
	sdktool "github.com/AlonaBot/AlonaBot/sdk/tool"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/store"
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
	// 1. 登记公开的商店检索入口，提供安装所需的仓库来源。
	p.Tool(StoreSearchName).
		Description(`Search official and community AlonaBot component stores by optional keyword q and role (plugin, adapter, agent, webui).
Use when the user wants to find new plugins or adapters, browse available components, or obtain a GitHub owner/repo for installation.
q matches repository, ID, name, description and tags case-insensitively and accepts English or Chinese keywords. Omit q to browse; omit role to include all roles.
Returns matching repositories and component metadata, including IDs, names, versions, roles, descriptions and tags.`).
		Access(sdktool.AccessPublic).
		DefaultPolicy(sdktool.DefaultAllow).
		Effect(sdktool.ReadOnly).
		Handle(func(c *sdk.ToolContext, request SearchRequest) (SearchResponse, error) {
			items, err := store.Search(c, c.Config().String("store_source"), request.Q, request.Role)
			return SearchResponse{Items: items}, err
		})

	// 2. 登记仅限 Core 管理员的已安装组件查询入口。
	p.Tool(PackagesListName).
		Description(`List all installed AlonaBot components with their IDs, names, versions, roles, sources and enabled status.
Use when the user asks which plugins or other components are installed, or wants to check component versions or whether a component is enabled.
Takes no parameters. Only Core administrators can use this tool.`).
		Access(sdktool.AccessPublic).
		DefaultPolicy(sdktool.DefaultAllow).
		Effect(sdktool.ReadOnly).
		Permission(permissionapi.Admin).
		Handle(func(c *sdk.ToolContext, _ ListRequest) (PackagesResponse, error) {
			items, err := packages.List(c)
			return PackagesResponse{Items: items}, err
		})

	// 3. 登记仅限 Core 管理员的安装入口，声明写入副作用。
	p.Tool(PackagesInstallName).
		Description(`Install or update an AlonaBot component from a trusted GitHub owner/repo source.
Use when the user asks to install a new plugin, adapter or other component, or update an existing one. First use store_search to find the repository, then pass its owner/repo as source.
Only Core administrators can use this tool. Core checks source trust and requires replacements to have the same component role.
Returns the installation result and affected component IDs. An administrator may need to enable the component in WebUI after installation.`).
		Access(sdktool.AccessPublic).
		DefaultPolicy(sdktool.DefaultAllow).
		Effect(sdktool.Write).
		Permission(permissionapi.Admin).
		Handle(func(c *sdk.ToolContext, request InstallRequest) (InstallResponse, error) {
			installed, affected, err := packages.Install(c, request.Source)
			return InstallResponse{Package: installed, Affected: affected}, err
		})

	// 4. 登记按当前会话和用户权限筛选的命令查询入口。
	p.Tool(CommandsListName).
		Description(`List bot commands available to the current user in this conversation, including aliases, argument usage and localized descriptions.
Use when the user asks what commands or features the bot offers, or how to use a command.
Takes no parameters. Returns plugin IDs and display names, command paths, aliases, required/optional/raw-tail parameters and localized descriptions, filtered by Core for the current conversation and user permissions.`).
		Access(sdktool.AccessPublic).
		DefaultPolicy(sdktool.DefaultAllow).
		Effect(sdktool.ReadOnly).
		Handle(func(c *sdk.ToolContext, _ ListRequest) (CommandsResponse, error) {
			commands, err := command.List(c)
			return CommandsResponse{Commands: commands}, err
		})
}
