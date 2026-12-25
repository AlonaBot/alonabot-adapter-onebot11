package client

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/url"
	"strings"

	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// recordSource 在首次读取完成后固定来源，避免同一语音混用两种格式。
type recordSource struct {
	ready chan struct{}
	token string
}

// ReadRecord 首次读取时请求 MP3，并让并发读取者等到来源确定或上下文取消。
func (m *InlineMedia) ReadRecord(ctx context.Context, raw string, offset uint64, length uint32, call func(context.Context, string, any, any) error) ([]byte, uint64, bool, error) {
	// 1. 同一描述符只允许一个读取者发起转换。首个读取者取消时，其他读取者重新竞争。
	var record protocol.Record
	if err := json.Unmarshal([]byte(raw), &record); err != nil {
		return nil, offset, false, err
	}
	for {
		if err := ctx.Err(); err != nil {
			return nil, offset, false, err
		}
		value, loaded := m.records.LoadOrStore(raw, &recordSource{ready: make(chan struct{})})
		source := value.(*recordSource)
		if loaded {
			select {
			case <-ctx.Done():
				return nil, offset, false, ctx.Err()
			case <-source.ready:
				if source.token == "" {
					continue
				}
				return m.readRecordChunk(ctx, source.token, offset, length)
			}
		}

		// 2. 首块可读后再公布转换来源，避免后续分块在下载失败时切回原始音频。
		defer close(source.ready)
		token, err := m.convertRecord(ctx, record.File, call)
		if err == nil {
			data, next, eof, readErr := m.readRecordChunk(ctx, token, offset, length)
			if readErr == nil && (len(data) > 0 || offset > 0) {
				source.token = token
				return data, next, eof, nil
			}
			err = readErr
			if err == nil {
				err = errors.New("empty converted recording")
			}
		}
		if ctx.Err() != nil {
			m.records.Delete(raw)
			return nil, offset, false, ctx.Err()
		}
		source.token = record.Source
		var requestError *url.Error
		if errors.As(err, &requestError) {
			err = requestError.Err
		}
		slog.Warn("onebot get_record failed, using original recording", "error", err)
		return m.readRecordChunk(ctx, source.token, offset, length)
	}
}

// convertRecord 优先收存内联内容，协议端的本地路径不能在适配器上打开。
func (m *InlineMedia) convertRecord(ctx context.Context, file string, call func(context.Context, string, any, any) error) (string, error) {
	var result struct {
		Base64 string `json:"base64"`
		URL    string `json:"url"`
		File   string `json:"file"`
	}
	if err := call(ctx, "get_record", map[string]string{"file": file, "out_format": "mp3"}, &result); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	var failure error
	if result.Base64 != "" {
		encoded := strings.TrimPrefix(result.Base64, "base64://")
		content, err := base64.RawStdEncoding.DecodeString(strings.TrimRight(encoded, "="))
		if err == nil && len(content) > 0 {
			name := rand.Text()
			if err = m.write(name, content); err == nil {
				return protocol.InlineTokenPrefix + name, nil
			}
		}
		failure = err
	}
	for _, address := range []string{result.URL, result.File} {
		parsed, err := url.Parse(address)
		if err == nil && parsed.Host != "" && (parsed.Scheme == "https" || parsed.Scheme == "http") {
			return address, nil
		}
	}
	return "", errors.Join(errors.New("get_record returned no usable audio"), failure)
}

// readRecordChunk 从已选定的临时文件或 HTTP 地址读取一块语音。
func (m *InlineMedia) readRecordChunk(ctx context.Context, token string, offset uint64, length uint32) ([]byte, uint64, bool, error) {
	if strings.HasPrefix(token, protocol.InlineTokenPrefix) {
		return m.Read(token, offset, length)
	}
	return ReadPlatformFile(ctx, token, offset, length)
}
