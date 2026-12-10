// Package rpc 登记其他组件调用 Builtin 的 JSON RPC。
package rpc

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	permissionapi "github.com/AlonaBot/AlonaBot/sdk/permission"
	sdkrpc "github.com/AlonaBot/AlonaBot/sdk/rpc"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/tool"
)

// Register 为已有组件调用者登记四个 JSON RPC，保留原路径、具名载荷和管理员权限。
//
// 参数：
//   - p：接收 RPC 注册的插件实例。
func Register(p *sdk.Plugin) {
	p.RPC(sdkrpc.JSON[tool.SearchRequest, tool.SearchResponse]("/" + tool.StoreSearchName)).Access(sdkrpc.AccessPublic).
		Handle(func(c *sdk.RPCContext, request tool.SearchRequest) (tool.SearchResponse, error) {
			return tool.Search(c, c.Config().String("store_source"), request)
		})

	p.RPC(sdkrpc.JSON[tool.ListRequest, tool.PackagesResponse]("/" + tool.PackagesListName)).Access(sdkrpc.AccessPublic).Permission(permissionapi.Admin).
		Handle(func(c *sdk.RPCContext, request tool.ListRequest) (tool.PackagesResponse, error) {
			return tool.PackagesList(c, request)
		})

	p.RPC(sdkrpc.JSON[tool.InstallRequest, tool.InstallResponse]("/" + tool.PackagesInstallName)).Access(sdkrpc.AccessPublic).Permission(permissionapi.Admin).
		Handle(func(c *sdk.RPCContext, request tool.InstallRequest) (tool.InstallResponse, error) {
			return tool.PackagesInstall(c, request)
		})

	p.RPC(sdkrpc.JSON[tool.ListRequest, tool.CommandsResponse]("/" + tool.CommandsListName)).Access(sdkrpc.AccessPublic).
		Handle(func(c *sdk.RPCContext, request tool.ListRequest) (tool.CommandsResponse, error) {
			return tool.CommandsList(c, request)
		})
}
