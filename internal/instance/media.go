package instance

import (
	"context"

	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/client"
)

// ReadPlatformFile 按调用上下文读取平台 URL，支持取消与未实现 Range 的服务。
func (i *instance) ReadPlatformFile(ctx context.Context, fileID string, offset uint64, length uint32) ([]byte, uint64, bool, error) {
	fileID, err := client.PlatformFileURL(ctx, i.id, fileID, i.call)
	if err != nil {
		return nil, offset, false, err
	}
	return client.ReadPlatformFile(ctx, fileID, offset, length)
}
