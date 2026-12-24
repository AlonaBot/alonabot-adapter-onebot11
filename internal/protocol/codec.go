package protocol

import (
	"encoding/json"
	"errors"

	format "github.com/AlonaBot/AlonaBot/sdk/adapter/format"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/message"
)

// FaceCodecBinding 将平台表情的实际收发转换与 SDK 声明放在同一绑定。
var FaceCodecBinding = message.FaceDef.Encode(encodeFace).DecodeFrom("face", decodeFace)

var extensionCodec = newExtensionCodec()

// newExtensionCodec 复用面向 SDK 的绑定；主动识别平台 Markdown 和原始扩展。
func newExtensionCodec() *format.Codec[Segment] {
	codec := format.NewCodec(func(segment Segment) string { return segment.Type }).OnUnknown(func(native Segment) (msg.Chain, error) {
		data, ok := native.Data.(map[string]json.RawMessage)
		if !ok {
			return nil, errors.New("invalid onebot extension data")
		}
		decoded := decodedSegment{Type: native.Type, Data: data}
		if native.Type == "markdown" {
			return appendMarkdown(nil, decoded)
		}
		return appendExtension(nil, decoded)
	})
	if err := codec.Register(FaceCodecBinding); err != nil {
		panic(err)
	}
	return codec
}

// encodeFace 保留公开定义中的十进制表情编号。
func encodeFace(face message.FacePayload) ([]Segment, error) {
	return []Segment{{Type: "face", Data: face}}, nil
}

// decodeFace 接受平台的数字或字符串编号，保留原值精度。
func decodeFace(native Segment) ([]message.FacePayload, error) {
	fields, ok := native.Data.(map[string]json.RawMessage)
	if !ok {
		return nil, errors.New("invalid onebot face data")
	}
	var numeric json.Number
	if err := json.Unmarshal(fields["id"], &numeric); err == nil && numeric != "" {
		return []message.FacePayload{{ID: numeric.String()}}, nil
	}
	var text string
	if err := json.Unmarshal(fields["id"], &text); err != nil || text == "" {
		return nil, errors.New("invalid onebot face id")
	}
	return []message.FacePayload{{ID: text}}, nil
}

// decodeNativeExtension 将一个原生片段追加为零、一或多个 SDK 片段。
func decodeNativeExtension(chain msg.Chain, src decodedSegment) (msg.Chain, error) {
	decoded, err := extensionCodec.Decode([]Segment{{Type: src.Type, Data: src.Data}})
	if err != nil {
		return chain, err
	}
	for _, item := range decoded {
		chain = append(chain, item.Segment)
	}
	return chain, nil
}

// EncodeFaceSegment 使用同一份已登记的表情定义进行出站转换。
func EncodeFaceSegment(value msg.Segment) (Segment, error) {
	encoded, err := extensionCodec.Encode(msg.Chain{value})
	if err != nil {
		return Segment{}, err
	}
	return encoded[0].Segment, nil
}
