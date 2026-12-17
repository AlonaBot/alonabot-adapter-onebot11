package inbound

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	eventapi "github.com/AlonaBot/AlonaBot/sdk/event"
	"github.com/AlonaBot/alonabot-adapter-onebot11/event"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// extensionDefinitions 同时为注册和载荷投影提供公开事件定义。
var extensionDefinitions = [...]interface {
	adapter.EventDefinition
	eventapi.Type
}{
	event.Poke,
	event.LuckyKing,
	event.Honor,
	event.GroupAdmin,
	event.GroupBan,
	event.GroupUpload,
	event.FriendAdd,
	event.FriendRequest,
	event.GroupRequest,
	event.InputStatus,
	event.Notice,
	event.Request,
	event.AccountNotice,
	event.AccountRequest,
}

// EventDefinitions 按登记顺序返回扩展事件定义；修改返回的切片不影响投影规则。
func EventDefinitions() []adapter.EventDefinition {
	definitions := make([]adapter.EventDefinition, len(extensionDefinitions))
	for i, definition := range extensionDefinitions {
		definitions[i] = definition
	}
	return definitions
}

// extensionField 保存公开字段名和可选转换；没有转换时保留字段原文。
type extensionField struct {
	name    string
	convert func(json.RawMessage) (any, error)
}

// extensionProjection 保留事件定义的名称和版本，以及平台载荷字段的投影规则。
type extensionProjection struct {
	definition eventapi.Type
	fields     []extensionField
}

// extensionFields 启动时按公开载荷的声明顺序缓存投影规则，之后只读。
var extensionFields = compileExtensionFields()

// compileExtensionFields 按平台类别缓存具体事件的字段规则；通用事件直接交付原文。
func compileExtensionFields() map[string]extensionProjection {
	rules := make(map[string]extensionProjection)
	for _, definition := range extensionDefinitions {
		payload := definition.PayloadType().Elem()
		if payload == reflect.TypeFor[event.GenericPayload]() {
			continue
		}

		category := strings.TrimPrefix(definition.Name(), protocol.AdapterID+".")
		rules[category] = extensionProjection{definition: definition, fields: compilePayloadFields(payload)}
	}
	return rules
}

// compilePayloadFields 按公开载荷的结构体字段顺序编译投影规则，以保留错误顺序。
func compilePayloadFields(payload reflect.Type) []extensionField {
	fields := make([]extensionField, 0, payload.NumField())
	for field := range payload.Fields() {
		if name := jsonFieldName(field); name != "" {
			fields = append(fields, extensionField{name: name, convert: fieldConversion(field)})
		}
	}
	return fields
}

// fieldConversion 仅为账号与群文件选择转换；其余字段按原文投影。
func fieldConversion(field reflect.StructField) func(json.RawMessage) (any, error) {
	switch {
	case field.Tag.Get("onebot") == "account":
		return extensionAccount
	case field.Type == reflect.TypeFor[event.UploadedFile]():
		names := uploadFileNames(field.Type)
		return func(value json.RawMessage) (any, error) {
			return projectUploadFile(value, names)
		}
	default:
		return nil
	}
}

// jsonFieldName 读取已导出字段的显式 JSON 名称，跳过忽略标记。
func jsonFieldName(field reflect.StructField) string {
	name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
	if !field.IsExported() || name == "-" {
		return ""
	}
	return name
}

// uploadFileNames 按声明顺序读取群文件公开字段名，以保留字段错误顺序。
func uploadFileNames(payload reflect.Type) []string {
	names := make([]string, 0, payload.NumField())
	for field := range payload.Fields() {
		if name := jsonFieldName(field); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// extensionPayload 按声明顺序投影公开字段，返回第一个缺失或转换错误。
func extensionPayload(category string, rules []extensionField, fields map[string]json.RawMessage) (map[string]any, error) {
	payload := make(map[string]any, len(rules))
	for _, rule := range rules {
		value, ok := fields[rule.name]
		if !ok {
			return nil, fmt.Errorf("missing onebot %s %s", category, rule.name)
		}
		if rule.convert == nil {
			payload[rule.name] = value
			continue
		}

		projected, err := rule.convert(value)
		if err != nil {
			return nil, err
		}
		payload[rule.name] = projected
	}
	return payload, nil
}

// extensionAccount 将账号字段转换为公开载荷要求的字符串，不经浮点数以保留原始精度。
func extensionAccount(value json.RawMessage) (any, error) {
	var number json.Number
	if err := json.Unmarshal(value, &number); err != nil {
		return nil, err
	}
	return number.String(), nil
}

// projectUploadFile 只保留群文件公开字段，按声明顺序报告首个缺失字段，并保留解码错误链。
func projectUploadFile(value json.RawMessage, names []string) (map[string]json.RawMessage, error) {
	var file map[string]json.RawMessage
	if err := json.Unmarshal(value, &file); err != nil {
		return nil, fmt.Errorf("decode group upload file: %w", err)
	}

	declared := make(map[string]json.RawMessage, len(names))
	for _, name := range names {
		part, ok := file[name]
		if !ok {
			return nil, fmt.Errorf("missing group upload file %s", name)
		}
		declared[name] = part
	}
	return declared, nil
}
