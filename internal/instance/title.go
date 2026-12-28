package instance

import (
	"context"
	"fmt"
	"log/slog"
)

type groupTitle struct {
	ready chan struct{} // 唯一查询者写入 name 后关闭，其他实例等待结果。
	name  string        // ready 关闭后只读；查询失败时保持空值。
}

// groupTitle 在当前 Adapter 内只查询每个群一次；失败结果也缓存，取消仍可结束等待。
func (i *instance) groupTitle(ctx context.Context, groupID int64) string {
	i.owner.mu.Lock()
	title, exists := i.owner.titles[groupID]
	if !exists {
		title = &groupTitle{ready: make(chan struct{})}
		i.owner.titles[groupID] = title
	}
	i.owner.mu.Unlock()
	if exists {
		select {
		case <-ctx.Done():
			return ""
		case <-title.ready:
			return title.name
		}
	}
	defer close(title.ready) // 发布查询结果后，其他实例才读取 name。
	var response struct {
		GroupName string `json:"group_name"`
	}
	if err := i.call(ctx, "get_group_info", map[string]any{"group_id": groupID, "no_cache": false}, &response); err != nil {
		slog.Warn(fmt.Sprintf("OneBot11 %s chat title lookup failed (group_id=%v): %v", i.id, groupID, i.config.SafeError(err)), "instance_id", i.id, "group_id", groupID, "error", i.config.SafeError(err))
		return ""
	}
	title.name = response.GroupName
	return title.name
}
