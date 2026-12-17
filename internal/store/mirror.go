package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// firstIndex 返回首个完整索引，取消其余请求；全部失败时保留各镜像的错误。
func firstIndex(ctx context.Context, client *http.Client, urls []string) ([]StoreEntry, error) {
	// 1. 每个请求向缓冲 channel 交付一次结果，取消后交付也不会留下阻塞的 goroutine。
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type response struct {
		items []StoreEntry
		err   error
	}
	responses := make(chan response, len(urls))
	for _, address := range urls {
		go func() { items, err := fetchStore(ctx, client, address); responses <- response{items, err} }()
	}

	// 2. 只接受完整索引，失败时继续等待其他镜像。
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
			return result.items, nil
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
