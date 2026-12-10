// Package store 查询远程组件商店的索引，不持久化数据。
package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

	// 2. 每个请求向缓冲 channel 交付一次结果，取消后交付也不会留下阻塞的 goroutine。
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type response struct {
		items []StoreEntry
		err   error
	}
	urls := []string{"https://raw.githubusercontent.com/" + source + "/index/store.json", "https://cdn.jsdelivr.net/gh/" + source + "@index/store.json"}
	responses := make(chan response, len(urls))
	client := http.DefaultClient
	for _, address := range urls {
		go func() { items, err := fetchStore(ctx, client, address); responses <- response{items, err} }()
	}
	var failures []error
	for range urls {
		select { // 父调用取消时立即返回；只有成功解码的索引才赢得镜像竞速。
		case <-ctx.Done():
			return nil, errors.Join(append(failures, ctx.Err())...)
		case result := <-responses:
			if result.err != nil {
				failures = append(failures, result.err)
				continue
			}
			cancel()
			items := make([]StoreEntry, 0)
			needle := strings.ToLower(query)
			for _, item := range result.items {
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
			return items, nil
		}
	}
	return nil, errors.Join(failures...)
}

// fetchStore 读取一个镜像的完整索引，返回条目并保留请求、响应与解码错误。
func fetchStore(ctx context.Context, client *http.Client, address string) (items []StoreEntry, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("create store request %s: %w", address, err)
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("fetch store %s: %w", address, err)
	}
	defer func() {
		if closeErr := response.Body.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close store response %s: %w", address, closeErr))
		}
	}()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read store %s: %w", address, err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("fetch store %s: %s: %s", address, response.Status, string(body))
	}
	var index struct {
		Items *[]StoreEntry `json:"items"`
	}
	if err := json.Unmarshal(body, &index); err != nil {
		return nil, fmt.Errorf("decode store %s: %w", address, err)
	}
	if index.Items == nil {
		return nil, fmt.Errorf("decode store %s: missing items array", address)
	}
	return *index.Items, nil
}
