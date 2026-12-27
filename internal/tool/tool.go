// Package tool 登记 Agent 可发现的 Builtin 工具，并提供 RPC 共用的调用载荷。
package tool

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	permissionapi "github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/AlonaBot/sdk/permission/caller"
	sdktool "github.com/AlonaBot/AlonaBot/sdk/tool"
)

// RPC 路径与 Agent 工具共用以下名称；变更会影响外部调用方及已有权限策略。
const (
	// StoreSearchName 查找商店组件。
	StoreSearchName = "store_search"
	// PackagesListName 列出已安装的组件。
	PackagesListName = "packages_list"
	// PackagesInstallName 从可信来源安装组件。
	PackagesInstallName = "packages_install"
	// PackagesUpdateName 将已安装的组件更新到最新发布。
	PackagesUpdateName = "packages_update"
	// CommandsListName 查询当前会话可用命令。
	CommandsListName = "commands_list"
)

// Register 登记 Agent 可发现的五个工具；列出、安装与更新组件要求管理员身份。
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
		Permission(caller.Any).
		DefaultPolicy(sdktool.DefaultAllow).
		Effect(sdktool.ReadOnly).
		Handle(func(c *sdk.ToolContext, request SearchRequest) (SearchResponse, error) {
			return Search(c, c.Config().String(StoreSourceKey), request)
		})

	// 2. 登记仅限 Core 管理员的已安装组件查询入口。
	p.Tool(PackagesListName).
		Description(`List all installed AlonaBot components with their IDs, names, versions, roles, sources and enabled status.
Use when the user asks which plugins or other components are installed, or wants to check component versions or whether a component is enabled.
Takes no parameters. Only Core administrators can use this tool.`).
		Permission(caller.Any.And(permissionapi.Admin)).
		DefaultPolicy(sdktool.DefaultAllow).
		Effect(sdktool.ReadOnly).
		Handle(func(c *sdk.ToolContext, _ ListRequest) (PackagesResponse, error) {
			return ListPackages(c)
		})

	// 3. 登记仅限 Core 管理员的安装入口，声明写入副作用。
	p.Tool(PackagesInstallName).
		Description(`Install an AlonaBot component from a trusted GitHub owner/repo source.
Use when the user asks to install a new plugin, adapter or other component. To update an installed component, use packages_update instead. First use store_search to find the repository, then pass its owner/repo as source.
Only Core administrators can use this tool. Core checks source trust and requires replacements to have the same component role.
Returns the installation result and affected component IDs. An administrator may need to enable the component in WebUI after installation.`).
		Permission(caller.Any.And(permissionapi.Admin)).
		DefaultPolicy(sdktool.DefaultAllow).
		Effect(sdktool.Write).
		Handle(func(c *sdk.ToolContext, request InstallRequest) (InstallResponse, error) {
			return InstallPackage(c, request)
		})

	// 4. 登记仅限 Core 管理员的更新入口，声明写入副作用。
	p.Tool(PackagesUpdateName).
		Description(`Update an installed AlonaBot component to its latest GitHub release.
Use when the user asks to update a plugin, adapter or other component. First use packages_list to find the component, then pass its id.
Only Core administrators can use this tool. Core restarts the component after the update. A component that is taking part in this conversation, such as the Agent or Builtin, cannot be updated here; ask the user to update it in WebUI.
Returns the installed component record and affected component IDs. An unchanged version means the component was already up to date.`).
		Permission(caller.Any.And(permissionapi.Admin)).
		DefaultPolicy(sdktool.DefaultAllow).
		Effect(sdktool.Write).
		Handle(func(c *sdk.ToolContext, request UpdateRequest) (UpdateResponse, error) {
			return UpdatePackage(c, request)
		})

	// 5. 登记按当前会话和用户权限筛选的命令查询入口。
	p.Tool(CommandsListName).
		Description(`List bot commands available to the current user in this conversation, including aliases, argument usage and localized descriptions.
Use when the user asks what commands or features the bot offers, or how to use a command.
Takes no parameters. Returns plugin IDs and display names, command paths, aliases, required/optional/raw-tail parameters and localized descriptions, filtered by Core for the current conversation and user permissions.`).
		Permission(caller.Any).
		DefaultPolicy(sdktool.DefaultAllow).
		Effect(sdktool.ReadOnly).
		Handle(func(c *sdk.ToolContext, _ ListRequest) (CommandsResponse, error) {
			return ListCommands(c)
		})
}
