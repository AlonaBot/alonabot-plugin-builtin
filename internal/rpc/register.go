// Package rpc 登记其他组件调用 Builtin 的 JSON RPC。
package rpc

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	permissionapi "github.com/AlonaBot/AlonaBot/sdk/permission"
	sdkrpc "github.com/AlonaBot/AlonaBot/sdk/rpc"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/tool"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/tools"
)

// Register 为已有组件调用者登记四个 JSON RPC，保留原路径、具名载荷和管理员权限。
//
// 参数：
//   - p：接收 RPC 注册的插件实例。
func Register(p *sdk.Plugin) {
	p.RPC(sdkrpc.JSON[tools.SearchRequest, tools.SearchResponse]("/" + tool.StoreSearchName)).Access(sdkrpc.AccessPublic).
		Handle(func(c *sdk.RPCContext, request tools.SearchRequest) (tools.SearchResponse, error) {
			return tools.Search(c, c.Config().String("store_source"), request)
		})

	p.RPC(sdkrpc.JSON[tools.ListRequest, tools.PackagesResponse]("/" + tool.PackagesListName)).Access(sdkrpc.AccessPublic).Permission(permissionapi.Admin).
		Handle(func(c *sdk.RPCContext, request tools.ListRequest) (tools.PackagesResponse, error) {
			return tools.PackagesList(c, request)
		})

	p.RPC(sdkrpc.JSON[tools.InstallRequest, tools.InstallResponse]("/" + tool.PackagesInstallName)).Access(sdkrpc.AccessPublic).Permission(permissionapi.Admin).
		Handle(func(c *sdk.RPCContext, request tools.InstallRequest) (tools.InstallResponse, error) {
			return tools.PackagesInstall(c, request)
		})

	p.RPC(sdkrpc.JSON[tools.ListRequest, tools.CommandsResponse]("/" + tool.CommandsListName)).Access(sdkrpc.AccessPublic).
		Handle(func(c *sdk.RPCContext, request tools.ListRequest) (tools.CommandsResponse, error) {
			return tools.CommandsList(c, request)
		})
}
