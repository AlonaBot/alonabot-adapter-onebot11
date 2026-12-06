package onebot11

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/segment"
)

//go:embed declarations/capabilities.json
var capabilityDeclarationsJSON []byte

//go:embed declarations/extensions.json
var extensionDescriptionsJSON []byte

// platformCapabilities 每次解码固定资源，返回可独立修改的能力列表；资源损坏时保留路径和原始错误。
func platformCapabilities() []msg.Capability {
	var capabilities []msg.Capability
	if err := json.Unmarshal(capabilityDeclarationsJSON, &capabilities); err != nil {
		panic(fmt.Errorf("decode declarations/capabilities.json: %w", err))
	}
	return capabilities
}

// extensionBindings 保留扩展的类型绑定与注册顺序，说明和示例来自固定资源。
func extensionBindings() []adapter.MessageBinding[*instance] {
	// 1. 解析内置说明，损坏的资源在创建任何绑定前报告路径和原因。
	var descriptions map[string]extensionDescription
	if err := json.Unmarshal(extensionDescriptionsJSON, &descriptions); err != nil {
		panic(fmt.Errorf("decode declarations/extensions.json: %w", err))
	}

	// 2. 按公开扩展的既有顺序绑定载荷类型与发送方法。
	forward, atAll, face := descriptions["forward_ref"], descriptions["at_all"], descriptions["face"]
	out := []adapter.MessageBinding[*instance]{
		bindExtension[segment.ForwardReference]("onebot11.forward_ref", forward),
		bindExtension[segment.Empty]("onebot11.at_all", atAll),
		bindExtension[segment.Face]("onebot11.face", face),
	}
	for _, name := range []string{"json", "xml", "music", "share", "location", "rps", "dice", "shake", "contact", "markdown", "segment"} {
		description := descriptions[name]
		out = append(out, bindExtension[segment.Raw]("onebot11."+name, description))
	}
	return out
}

// extensionDescription 保存固定扩展说明和示例原文。
type extensionDescription struct {
	Description string          `json:"description"`
	ExampleJSON json.RawMessage `json:"example_json"`
}

// bindExtension 解码类型化示例并绑定单段发送；整链调用继续由 SendChain 统一编排。
func bindExtension[T any](name string, description extensionDescription) adapter.MessageBinding[*instance] {
	// 1. 将内置示例解码为声明的载荷类型，损坏时保留扩展名称和原因。
	var example T
	if err := json.Unmarshal(description.ExampleJSON, &example); err != nil {
		panic(fmt.Errorf("decode extension %s example: %w", name, err))
	}

	// 2. 同一类型化定义同时提供注册信息和实际发送片段。
	definition := msg.DefineExtension[T](name, 1).Describe(description.Description, example)
	return adapter.Handle(definition, func(i *instance, ctx context.Context, to string, payload T) (*msg.SendResult, *errcode.Error) {
		return i.SendChain(ctx, to, msg.Chain{definition.Segment(payload)})
	})
}
