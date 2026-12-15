package outbound

import (
	"encoding/base64"
	"fmt"

	msg "github.com/AlonaBot/AlonaBot/sdk/message"
)

// validateInline 在写平台请求前报告损坏的内联来源。
func validateInline(source msg.MediaSource) error {
	if source.InlineBase64 != "" {
		if _, err := base64.StdEncoding.DecodeString(source.InlineBase64); err != nil {
			return fmt.Errorf("invalid inline media: %w", err)
		}
	}
	return nil
}
