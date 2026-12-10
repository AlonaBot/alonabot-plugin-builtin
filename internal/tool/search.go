package tool

import (
	"context"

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

// Search 将 RPC 和 Agent 工具使用的载荷转换为组件商店查询。
//
// 参数：
//   - ctx：控制本次查询的生命周期。
//   - source：索引所在的 GitHub owner/repo。
//   - request：搜索关键词和角色筛选条件。
//
// 返回商店索引的匹配项或查询错误。
func Search(ctx context.Context, source string, request SearchRequest) (SearchResponse, error) {
	items, err := store.Search(ctx, source, request.Q, request.Role)
	return SearchResponse{Items: items}, err
}
