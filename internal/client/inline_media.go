package client

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// inlineFile 匹配媒体片段中以 base64:// 携带内容的 file 字段，兼容转义斜杠。
var inlineFile = regexp.MustCompile(`("file"\s*:\s*")base64:(?:\\?/){2}([^"]*)"`)

// InlineMedia 将上报中的 Base64 媒体存入实例的临时目录，避免事件超过 Core 的单帧上限。
// shortcut: 文件保留到实例停止，实现端长期以 Base64 上报大量媒体时再按时间清理。
type InlineMedia struct {
	mu      sync.Mutex
	dir     string
	records sync.Map // 语音描述符到读取来源的映射，随临时文件一起清理。
}

// Extract 将 Base64 内容换成短标识；内容无效或写入失败时仍替换，并返回错误，读取该媒体时会失败。
func (m *InlineMedia) Extract(raw []byte) ([]byte, error) {
	if !bytes.Contains(raw, []byte(`"base64:`)) {
		return raw, nil
	}
	var failures []error
	replaced := inlineFile.ReplaceAllFunc(raw, func(match []byte) []byte {
		groups := inlineFile.FindSubmatch(match)
		encoded := strings.TrimRight(strings.ReplaceAll(string(groups[2]), `\`, ""), "=")
		digest := sha256.Sum256([]byte(encoded))
		name := hex.EncodeToString(digest[:])
		content, err := base64.RawStdEncoding.DecodeString(encoded)
		if err == nil {
			err = m.write(name, content)
		}
		if err != nil {
			failures = append(failures, err)
		}
		return []byte(string(groups[1]) + protocol.InlineTokenPrefix + name + `"`)
	})
	return replaced, errors.Join(failures...)
}

func (m *InlineMedia) write(name string, content []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.dir == "" {
		dir, err := os.MkdirTemp("", "onebot-media-*")
		if err != nil {
			return err
		}
		m.dir = dir
	}
	return os.WriteFile(filepath.Join(m.dir, name), content, 0o600)
}

// open 打开标识对应的文件；其他来源的标识不会离开临时目录。
func (m *InlineMedia) open(token string) (*os.File, error) {
	m.mu.Lock()
	dir := m.dir
	m.mu.Unlock()
	name := strings.TrimPrefix(token, protocol.InlineTokenPrefix)
	if dir == "" || !filepath.IsLocal(name) {
		return nil, os.ErrNotExist
	}
	return os.Open(filepath.Join(dir, name))
}

// Read 从 offset 起读取至多 length 字节，返回下一偏移和是否读完。
func (m *InlineMedia) Read(token string, offset uint64, length uint32) (content []byte, next uint64, eof bool, err error) {
	file, err := m.open(token)
	if err != nil {
		return nil, offset, false, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	info, err := file.Stat()
	if err != nil {
		return nil, offset, false, err
	}
	content, err = io.ReadAll(io.NewSectionReader(file, int64(offset), int64(length)))
	next = offset + uint64(len(content))
	return content, next, next >= uint64(info.Size()), err
}

// Base64File 返回可直接发送的 base64:// 内容。
func (m *InlineMedia) Base64File(token string) (_ string, err error) {
	file, err := m.open(token)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	content, err := io.ReadAll(file)
	return "base64://" + base64.StdEncoding.EncodeToString(content), err
}

// Close 删除全部已存媒体。
func (m *InlineMedia) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	dir := m.dir
	m.dir = ""
	m.records.Clear()
	if dir == "" {
		return nil
	}
	return os.RemoveAll(dir)
}
