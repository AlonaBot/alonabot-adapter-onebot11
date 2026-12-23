package outbound

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// MediaDirectory 映射 Adapter 与协议端可见的同一共享目录。
type MediaDirectory struct {
	Local  string `json:"local"`  // Adapter 写临时媒体的本地目录，由发送操作负责删除。
	Remote string `json:"remote"` // 空值沿用 Local。
}

// mediaFile 的调用者拥有返回的清理函数；取件失败时先回收已创建的共享文件。
func (sender Sender) mediaFile(ctx context.Context, source msg.MediaSource) (file string, cleanup func() error, err error) {
	cleanup = func() error { return nil }
	switch {
	case source.HTTPSURL != "":
		return source.HTTPSURL, cleanup, nil
	case source.InlineBase64 != "":
		return "base64://" + source.InlineBase64, cleanup, nil
	case strings.HasPrefix(source.PlatformFile, protocol.InlineTokenPrefix):
		file, err = sender.InlineMedia.Base64File(source.PlatformFile)
		return file, cleanup, err
	case source.PlatformFile != "":
		file, err = client.PlatformFileURL(ctx, sender.InstanceID, source.PlatformFile, sender.Call)
		return file, cleanup, err
	case source.MediaRef != "":
		if sender.MediaDir == nil {
			file, _, err = sender.Core.MediaURL(ctx, source.MediaRef, sender.MediaURLBase)
			return
		}
		spool, createErr := os.CreateTemp(sender.MediaDir.Local, "onebot-*")
		if createErr != nil {
			return "", cleanup, createErr
		}
		cleanup = func() error { return os.Remove(spool.Name()) }
		defer func() {
			err = errors.Join(err, spool.Close())
			if err != nil {
				err = errors.Join(err, cleanup())
				cleanup = func() error { return nil }
			}
		}()
		// 逐块写入共享目录，完整关闭后再交给平台，文件路径按远端目录映射。
		var offset uint64
		for {
			data, next, eof, readErr := sender.Core.ReadMedia(ctx, source.MediaRef, offset, client.MediaChunkBytes)
			if readErr != nil {
				return "", cleanup, readErr
			}
			if _, err = spool.Write(data); err != nil {
				return
			}
			offset = next
			if eof {
				break
			}
		}
		file = (&url.URL{Scheme: "file", Path: path.Join(sender.MediaDir.Remote, filepath.Base(spool.Name()))}).String()
		return
	default:
		return "", cleanup, errcode.InvalidArgument.New("unsupported media source")
	}
}
