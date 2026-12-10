package tools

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
