package tool

import (
	"github.com/AlonaBot/AlonaBot/sdk/command"
	"github.com/AlonaBot/AlonaBot/sdk/packages"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/store"
)

// SearchRequest 指定可选的大小写无关关键词与组件角色。
type SearchRequest struct {
	Q    string `json:"q,omitempty"`
	Role string `json:"role,omitempty"` // plugin、adapter、agent 或 webui；空串包含全部角色。
}

// SearchResponse 返回按原索引顺序筛选的组件。
type SearchResponse struct {
	Items []store.StoreEntry `json:"items"`
}

// CommandsResponse 返回 Core 按会话和权限过滤的命令、插件元数据及参数。
type CommandsResponse struct {
	Commands []command.Entry `json:"commands"`
}

// ListRequest 提供无参数查询 RPC 和工具的具名 JSON 输入。
type ListRequest struct{}

// PackagesResponse 返回 Core 报告的已装组件身份和启用状态。
type PackagesResponse struct {
	Items []packages.Info `json:"items"`
}

// InstallRequest 指定 GitHub owner/repo 安装来源。
type InstallRequest struct {
	Source string `json:"source"`
}

// InstallResponse 保留安装结果、受影响对象以及可能同时返回的业务错误。
type InstallResponse struct {
	Package  packages.Info `json:"package"`
	Affected []string      `json:"affected"`
}
