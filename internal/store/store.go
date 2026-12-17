// Package store 查询远程组件商店的索引，不持久化数据。
package store

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
)

// StoreEntry 组件商店索引中的一条组件记录。
type StoreEntry struct {
	Repo        string   `json:"repo"`
	Role        string   `json:"role"`
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Description string   `json:"description,omitempty"`
	Author      string   `json:"author,omitempty"`
	Stars       int      `json:"stars,omitempty"`
	Tags        []string `json:"tags"`
}

var repositoryPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9_.-]+$`)

// Search 并发读取两个组件商店镜像，首个成功响应取消另一请求，再筛选完整索引。
//
// 参数：
//   - ctx：控制镜像请求的生命周期。
//   - source：索引所在的 GitHub owner/repo。
//   - query：不区分大小写的关键词；空串匹配所有组件。
//   - role：按组件角色筛选；空串表示不限。
//
// 返回匹配的索引条目；失败时返回错误。
func Search(ctx context.Context, source string, query, role string) ([]StoreEntry, error) {
	// 1. 校验配置和模型输入，仓库字段只允许 GitHub owner/repo。
	_, repository, _ := strings.Cut(source, "/")
	if !repositoryPattern.MatchString(source) || repository == "." || repository == ".." {
		return nil, errcode.InvalidArgument.New("store_source must be a GitHub owner/repo")
	}
	switch role {
	case "", "plugin", "adapter", "agent", "webui":
	default:
		return nil, errcode.InvalidArgument.New("role must be plugin, adapter, agent or webui")
	}

	// 2. 只筛选一个完整索引，保留该镜像的索引顺序。
	entries, err := firstIndex(ctx, http.DefaultClient, []string{
		"https://raw.githubusercontent.com/" + source + "/index/store.json",
		"https://cdn.jsdelivr.net/gh/" + source + "@index/store.json",
	})
	if err != nil {
		return nil, err
	}
	return filterEntries(entries, query, role), nil
}

// filterEntries 按索引顺序筛选角色和关键词，未命中时返回空列表。
func filterEntries(entries []StoreEntry, query, role string) []StoreEntry {
	items := make([]StoreEntry, 0)
	needle := strings.ToLower(query)
	for _, item := range entries {
		if role != "" && item.Role != role {
			continue
		}
		fields := []string{item.Repo, item.ID, item.Name, item.Description}
		fields = append(fields, item.Tags...)
		for _, field := range fields {
			if strings.Contains(strings.ToLower(field), needle) {
				items = append(items, item)
				break
			}
		}
	}
	return items
}
