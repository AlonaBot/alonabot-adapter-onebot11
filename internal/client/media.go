package client

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// MediaChunkBytes 遵循媒体读取协议的单块 1 MiB 上限。
const MediaChunkBytes = 1 << 20

// ReadPlatformFile 按调用上下文读取平台 URL，支持取消与未实现 Range 的服务。
func ReadPlatformFile(ctx context.Context, fileID string, offset uint64, length uint32) ([]byte, uint64, bool, error) {
	// 1. 解析平台文件来源并校验读取范围，单位为字节。
	endpoint, err := url.Parse(fileID)
	if err != nil || (endpoint.Scheme != "https" && endpoint.Scheme != "http") {
		return nil, offset, false, errcode.Unsupported.New("platform media has no HTTP URL")
	}
	if length == 0 || length > MediaChunkBytes {
		return nil, offset, false, errcode.InvalidArgument.New("invalid media read length")
	}

	// 2. 请求多一个字节以判断 EOF；未实现 Range 的服务需先跳过 offset。
	request, err := http.NewRequestWithContext(ctx, "GET", fileID, nil)
	if err != nil {
		return nil, offset, false, err
	}
	request.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", offset, offset+uint64(length)))
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, offset, false, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusRequestedRangeNotSatisfiable {
		return nil, offset, true, nil
	}
	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusPartialContent {
		return nil, offset, false, fmt.Errorf("platform media HTTP %d", response.StatusCode)
	}
	if response.StatusCode == http.StatusOK && offset > 0 {
		if _, err = io.CopyN(io.Discard, response.Body, int64(offset)); err != nil {
			if errors.Is(err, io.EOF) {
				return nil, offset, true, nil
			}
			return nil, offset, false, err
		}
	}

	// 3. 返回至多 length 字节，下一块从实际交付字节后的偏移开始。
	data, err := io.ReadAll(io.LimitReader(response.Body, int64(length)+1))
	if err != nil {
		return nil, offset, false, err
	}
	chunk := data[:min(len(data), int(length))]
	next := offset + uint64(len(chunk))
	if response.StatusCode == http.StatusOK {
		return chunk, next, len(data) <= int(length), nil
	}

	// 4. 206 只保证当前区间结束。总长未知时，调用方继续按 next 读取，直到收到 416。
	header := response.Header.Get("Content-Range")
	span, size, ok := strings.Cut(header, "/")
	if !ok || !strings.HasPrefix(span, fmt.Sprintf("bytes %d-", offset)) {
		return nil, offset, false, fmt.Errorf("invalid platform media content range: %q", header)
	}
	if size == "*" {
		return chunk, next, false, nil
	}
	total, err := strconv.ParseUint(size, 10, 64)
	if err != nil {
		return nil, offset, false, fmt.Errorf("invalid platform media content range %q: %w", header, err)
	}
	return chunk, next, next >= total, nil
}

// PlatformFileURL 将文件描述符解析为可下载地址；普通来源原样返回。
func PlatformFileURL(ctx context.Context, instanceID, token string, call func(context.Context, string, any, any) error) (string, error) {
	if raw, ok := strings.CutPrefix(token, protocol.RecordTokenPrefix); ok {
		var record protocol.Record
		if err := json.Unmarshal([]byte(raw), &record); err != nil {
			return "", err
		}
		return record.Source, nil
	}
	if !strings.HasPrefix(token, protocol.FileTokenPrefix) {
		return token, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(token, protocol.FileTokenPrefix))
	if err != nil {
		return "", err
	}
	var file protocol.PlatformFile
	if err = json.Unmarshal(raw, &file); err != nil {
		return "", err
	}
	params, err := protocol.TargetParams(instanceID, file.Session)
	if err != nil {
		return "", err
	}
	action := "get_private_file_url"
	if params["message_type"] == "group" {
		action = "get_group_file_url"
	}
	delete(params, "message_type")
	params["file_id"] = file.ID
	for _, key := range []string{"busid", "file_hash"} {
		if value, ok := file.Data[key]; ok {
			params[key] = value
		}
	}
	var result struct {
		URL string `json:"url"`
	}
	err = call(ctx, action, params, &result)
	if err != nil {
		return "", err
	}
	if result.URL == "" {
		return "", errors.New("file URL response has no URL")
	}
	return result.URL, nil
}
