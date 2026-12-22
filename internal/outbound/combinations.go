package outbound

import (
	"encoding/json"

	msg "github.com/AlonaBot/AlonaBot/sdk/message"
)

// CombinationRules 返回供调用方查询的消息组合说明；实际约束由发送计划执行。
func CombinationRules() []msg.CombinationRule {
	return []msg.CombinationRule{
		{
			Name:        plainTextRule,
			Formats:     []string{"text"},
			Description: "Text segments must have no entities.",
			ExampleJSON: json.RawMessage(`{"parts":[
				{"type":"text","text":"Details"},
				{"type":"mention","user_id":"7"}
			]}`),
		},
		{
			Name:        mediaRule,
			Formats:     []string{"text", "image", "video", "voice", "file"},
			Description: "Adjacent ordinary segments combine. Video, voice, file and forward each start a separate operation. Image/video/voice captions become following text; file captions and image alt are unsupported.",
			ExampleJSON: json.RawMessage(`{"parts":[
				{"type":"image","source":{"https_url":"https://example.com/image.jpg"},"caption":"Image"},
				{"type":"file","source":{"media_ref":"<uploaded-media-ref>"},"filename":"report.pdf"}
			]}`),
		},
		{
			Name:        forwardRule,
			Formats:     []string{"forward", "text", "image", "video", "voice", "file", "mention", "quote", "onebot11.forward_ref"},
			Description: "Mix bot-authored nodes and confirmed messages from this target and instance. Nested forwards/files are supported; nested quotes are unsupported. Mixed body/child nodes upload child resources before the parent. A forward_ref resource needs platform expansion, so readonly preflight is unknown for its contents.",
			ExampleJSON: json.RawMessage(`{"parts":[
				{"type":"forward","nodes":[
					{"parts":[{"type":"text","text":"Summary"}]},
					{"message_ref":"<confirmed-message-ref>"}
				]}
			]}`),
		},
		{
			Name:        replyRule,
			Formats:     []string{"quote", "text", "image", "video", "voice", "file", "forward", "onebot11.forward_ref"},
			Description: "One quote from this target/instance attaches to the first ordinary send. File/forward as first operation and nested quotes are unsupported.",
			ExampleJSON: json.RawMessage(`{"parts":[
				{"type":"quote","message_ref":"<confirmed-message-ref>"},
				{"type":"text","text":"Reply"}
			]}`),
		},
		{
			Name:        extensionRule,
			Formats:     []string{"onebot11.segment"},
			Description: "Declared version-1 extensions preserve their complete data. onebot11.segment takes Raw.data containing one complete {type,data} envelope and sends that envelope unchanged; implementation support is determined by its response.",
			ExampleJSON: json.RawMessage(`{"parts":[
				{"type":"onebot11.segment","version":1,"payload":{"data":"{\"type\":\"poke\",\"data\":{\"type\":\"1\",\"id\":\"1\"}}"}}
			]}`),
		},
		{
			Name:        unsupportedRule,
			Formats:     []string{"markdown", "buttons"},
			Description: "Standard Markdown and buttons are unsupported, including inside forward nodes. The platform-specific onebot11.markdown extension remains available.",
		},
	}
}
