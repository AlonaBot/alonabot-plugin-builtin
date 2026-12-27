package tool

import (
	"context"

	"github.com/AlonaBot/AlonaBot/sdk/command"
	"github.com/AlonaBot/AlonaBot/sdk/packages"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/store"
)

// StoreSourceKey 标记 Tool 与 RPC 共用的组件商店配置字段。
const StoreSourceKey = "store_source"

// Search 按请求中的关键词和角色查询当前配置的商店，返回索引结果与读取错误。
func Search(ctx context.Context, source string, request SearchRequest) (SearchResponse, error) {
	items, err := store.Search(ctx, source, request.Q, request.Role)
	return SearchResponse{Items: items}, err
}

// ListPackages 返回 Core 提供的已安装组件清单。
func ListPackages(ctx context.Context) (PackagesResponse, error) {
	items, err := packages.List(ctx)
	return PackagesResponse{Items: items}, err
}

// InstallPackage 从请求中的来源安装组件，并保留 Core 的部分结果和错误。
func InstallPackage(ctx context.Context, request InstallRequest) (InstallResponse, error) {
	installed, affected, err := packages.Install(ctx, request.Source)
	return InstallResponse{Package: installed, Affected: affected}, err
}

// UpdatePackage 将请求指定的组件更新到最新发布，并保留 Core 的部分结果和错误。
func UpdatePackage(ctx context.Context, request UpdateRequest) (UpdateResponse, error) {
	updated, affected, err := packages.Update(ctx, request.ID)
	return UpdateResponse{Package: updated, Affected: affected}, err
}

// ListCommands 返回 Core 按当前会话和操作者权限筛选的命令。
func ListCommands(ctx context.Context) (CommandsResponse, error) {
	commands, err := command.List(ctx)
	return CommandsResponse{Commands: commands}, err
}
