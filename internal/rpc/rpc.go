// Package rpc 登记其他组件调用 Builtin 的 JSON RPC。
package rpc

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	permissionapi "github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/AlonaBot/sdk/permission/caller"
	sdkrpc "github.com/AlonaBot/AlonaBot/sdk/rpc"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/tool"
)

// Register 为已有组件调用者登记四个 JSON RPC，保留原路径、具名载荷和管理员权限。
//
// 参数：
//   - p：接收 RPC 注册的插件实例。
func Register(p *sdk.Plugin) {
	p.RPC(sdkrpc.JSON[tool.SearchRequest, tool.SearchResponse]("/" + tool.StoreSearchName)).Permission(caller.Any).
		Handle(func(c *sdk.RPCContext, request tool.SearchRequest) (tool.SearchResponse, error) {
			return tool.Search(c, c.Config().String(tool.StoreSourceKey), request)
		})

	p.RPC(sdkrpc.JSON[tool.ListRequest, tool.PackagesResponse]("/" + tool.PackagesListName)).Permission(caller.Any.And(permissionapi.Admin)).
		Handle(func(c *sdk.RPCContext, _ tool.ListRequest) (tool.PackagesResponse, error) {
			return tool.ListPackages(c)
		})

	p.RPC(sdkrpc.JSON[tool.InstallRequest, tool.InstallResponse]("/" + tool.PackagesInstallName)).Permission(caller.Any.And(permissionapi.Admin)).
		Handle(func(c *sdk.RPCContext, request tool.InstallRequest) (tool.InstallResponse, error) {
			return tool.InstallPackage(c, request)
		})

	p.RPC(sdkrpc.JSON[tool.ListRequest, tool.CommandsResponse]("/" + tool.CommandsListName)).Permission(caller.Any).
		Handle(func(c *sdk.RPCContext, _ tool.ListRequest) (tool.CommandsResponse, error) {
			return tool.ListCommands(c)
		})
}
