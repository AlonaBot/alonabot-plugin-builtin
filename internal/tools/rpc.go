package tools

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	permissionapi "github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/AlonaBot/sdk/rpc"
)

// RegisterRPC 为已有组件调用者登记四个 JSON RPC，保留原路径、具名载荷和管理员权限。
//
// 参数：
//   - p：接收 RPC 注册的插件实例。
func RegisterRPC(p *sdk.Plugin) {
	p.RPC(rpc.JSON[SearchRequest, SearchResponse]("/" + storeSearchName)).Access(rpc.AccessPublic).
		Handle(func(c *sdk.RPCContext, request SearchRequest) (SearchResponse, error) {
			return Search(c, c.Config().String("store_source"), request)
		})

	p.RPC(rpc.JSON[ListRequest, PackagesResponse]("/" + packagesListName)).Access(rpc.AccessPublic).Permission(permissionapi.Admin).
		Handle(func(c *sdk.RPCContext, request ListRequest) (PackagesResponse, error) {
			return PackagesList(c, request)
		})

	p.RPC(rpc.JSON[InstallRequest, InstallResponse]("/" + packagesInstallName)).Access(rpc.AccessPublic).Permission(permissionapi.Admin).
		Handle(func(c *sdk.RPCContext, request InstallRequest) (InstallResponse, error) {
			return PackagesInstall(c, request)
		})

	p.RPC(rpc.JSON[ListRequest, CommandsResponse]("/" + commandsListName)).Access(rpc.AccessPublic).
		Handle(func(c *sdk.RPCContext, request ListRequest) (CommandsResponse, error) {
			return CommandsList(c, request)
		})
}
