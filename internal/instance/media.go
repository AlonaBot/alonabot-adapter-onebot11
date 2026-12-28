package instance

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// ReadPlatformFile 读取已存的内联媒体或平台 URL；URL 支持取消与未实现 Range 的服务。
func (i *instance) ReadPlatformFile(ctx context.Context, fileID string, offset uint64, length uint32) (data []byte, next uint64, eof bool, err error) {
	if raw, ok := strings.CutPrefix(fileID, protocol.RecordTokenPrefix); ok {
		return i.media.ReadRecord(ctx, raw, offset, length, i.call)
	}
	if strings.HasPrefix(fileID, protocol.InlineTokenPrefix) {
		return i.media.Read(fileID, offset, length)
	}
	fileID, err = client.PlatformFileURL(ctx, i.id, fileID, i.call)
	if err != nil {
		return nil, offset, false, err
	}
	return client.ReadPlatformFile(ctx, fileID, offset, length)
}

// storeInlineMedia 将平台数据中的 Base64 媒体换成短标识，失败时保留消息其余内容。
func (i *instance) storeInlineMedia(raw []byte) []byte {
	raw, err := i.media.Extract(raw)
	if err != nil {
		slog.Warn(fmt.Sprintf("OneBot11 %s inline media is not readable: %v", i.id, err), "instance_id", i.id, "error", err)
	}
	return raw
}

// callForMessages 查询引用与转发内容，并收存其中的 Base64 媒体。
func (i *instance) callForMessages(ctx context.Context, action string, params, result any) error {
	err := i.call(ctx, action, params, result)
	if raw, ok := result.(*json.RawMessage); ok {
		*raw = i.storeInlineMedia(*raw)
	}
	return err
}
