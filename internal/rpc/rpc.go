// Package rpc 登记其他组件调用 Builtin 的 JSON RPC。
package rpc

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/command"
	"github.com/AlonaBot/AlonaBot/sdk/packages"
	permissionapi "github.com/AlonaBot/AlonaBot/sdk/permission"
	sdkrpc "github.com/AlonaBot/AlonaBot/sdk/rpc"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/store"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/tool"
)

// Register 为已有组件调用者登记四个 JSON RPC，保留原路径、具名载荷和管理员权限。
//
// 参数：
//   - p：接收 RPC 注册的插件实例。
func Register(p *sdk.Plugin) {
	p.RPC(sdkrpc.JSON[tool.SearchRequest, tool.SearchResponse]("/" + tool.StoreSearchName)).Access(sdkrpc.AccessPublic).
		Handle(func(c *sdk.RPCContext, request tool.SearchRequest) (tool.SearchResponse, error) {
			items, err := store.Search(c, c.Config().String("store_source"), request.Q, request.Role)
			return tool.SearchResponse{Items: items}, err
		})

	p.RPC(sdkrpc.JSON[tool.ListRequest, tool.PackagesResponse]("/" + tool.PackagesListName)).Access(sdkrpc.AccessPublic).Permission(permissionapi.Admin).
		Handle(func(c *sdk.RPCContext, _ tool.ListRequest) (tool.PackagesResponse, error) {
			items, err := packages.List(c)
			return tool.PackagesResponse{Items: items}, err
		})

	p.RPC(sdkrpc.JSON[tool.InstallRequest, tool.InstallResponse]("/" + tool.PackagesInstallName)).Access(sdkrpc.AccessPublic).Permission(permissionapi.Admin).
		Handle(func(c *sdk.RPCContext, request tool.InstallRequest) (tool.InstallResponse, error) {
			installed, affected, err := packages.Install(c, request.Source)
			return tool.InstallResponse{Package: installed, Affected: affected}, err
		})

	p.RPC(sdkrpc.JSON[tool.ListRequest, tool.CommandsResponse]("/" + tool.CommandsListName)).Access(sdkrpc.AccessPublic).
		Handle(func(c *sdk.RPCContext, _ tool.ListRequest) (tool.CommandsResponse, error) {
			commands, err := command.List(c)
			return tool.CommandsResponse{Commands: commands}, err
		})
}
