package message

import (
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/adapter/format"
)

// OneBot11 提供 OneBot 11 扩展片段的命名空间。
const OneBot11 = adapter.Namespace("onebot11")

var (
	// FaceDef 声明可收发的原生表情。
	FaceDef = format.Define[FacePayload](OneBot11).Name("face").
		Description("Send a OneBot platform face by its ID.").Example(FacePayload{ID: "14"})
	// AtAllDef 声明可收发的全体提及。
	AtAllDef = format.Define[Empty](OneBot11).Name("at_all").
			Description("Mention all members of a group; platform permissions apply.").Example(Empty{})
	// ForwardRefDef 声明出站时才解析的转发资源引用。
	ForwardRefDef = format.Define[ForwardRefPayload](OneBot11).Name("forward_ref").
			Description("Query and rebuild a OneBot forward resource for this target; readonly preflight cannot inspect its contents.").Example(ForwardRefPayload{ID: "resource-id"})
)

// rawDefinitions 按登记顺序保存原生扩展名及其示例。通用 segment 明确允许原样收发。
var rawDefinitions = []format.Definition[RawPayload]{
	rawDefinition("json", "Send a JSON card with full implementation fields.", `{"data":"{\"app\":\"example\"}"}`),
	rawDefinition("xml", "Send an XML card with full implementation fields.", `{"data":"<msg/>"}`),
	rawDefinition("music", "Share a music track or custom music card.", `{"type":"qq","id":"123"}`),
	rawDefinition("share", "Share a URL card with title and optional description/image.", `{"url":"https://example.com","title":"Example"}`),
	rawDefinition("location", "Share a geographic location.", `{"lat":1.3,"lon":103.8,"title":"Singapore"}`),
	rawDefinition("rps", "Send a rock-paper-scissors segment.", `{}`),
	rawDefinition("dice", "Send a dice segment.", `{}`),
	rawDefinition("shake", "Send a window shake.", `{}`),
	rawDefinition("contact", "Share a user or group contact card.", `{"type":"qq","id":"7"}`),
	rawDefinition("markdown", "Send implementation-specific Markdown data; availability depends on the OneBot backend.", `{"content":"**Details**"}`),
	rawDefinition("segment", "Send a complete raw OneBot {type,data} segment envelope; availability depends on the OneBot backend.", `{"type":"poke","data":{"type":"1","id":"1"}}`),
}

// rawDefinition 从同一个声明生成原生片段的 schema 和原始载荷示例。
func rawDefinition(name, description, example string) format.Definition[RawPayload] {
	return format.Define[RawPayload](OneBot11).Name(name).Description(description).Example(RawPayload{Data: example})
}

// RawDefinition 按原生类型查找有专门声明的原始数据格式。
func RawDefinition(native string) (format.Definition[RawPayload], bool) {
	name := OneBot11.AdapterID() + "." + native
	for _, definition := range rawDefinitions {
		if definition.Key().Name == name {
			return definition, true
		}
	}
	return format.Definition[RawPayload]{}, false
}

// RawRegistrations 返回平台明确允许收发的原始片段格式。
func RawRegistrations() []format.Registration {
	result := make([]format.Registration, len(rawDefinitions))
	for i, definition := range rawDefinitions {
		result[i] = definition.Directions(true, true)
	}
	return result
}

// RawNativeType 判断片段类型可否使用同名原生扩展，无须外层信封。
func RawNativeType(native string) bool {
	_, known := RawDefinition(native)
	return known && native != "segment"
}
