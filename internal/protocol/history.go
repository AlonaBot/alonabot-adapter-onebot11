package protocol

import (
	"strings"

	obaction "github.com/AlonaBot/alonabot-adapter-onebot11/action"
)

// actionNotFound 标识实现端未提供请求中的动作。
const actionNotFound = 1404

// IsHistoryUnsupported 按失败回执的动作、错误码和实现端文案判断群聊历史动作是否不可用。
func IsHistoryUnsupported(action string, retcode int, message, wording string) bool {
	if action != obaction.GetGroupMessageHistoryDef.LocalName() {
		return false
	}
	if retcode == actionNotFound {
		return true
	}

	text := strings.ToLower(message + " " + wording)
	for _, indicator := range [...]string{"unsupported", "not supported", "unknown action", "action not found", "not implemented", "不支持", "接口不存在"} {
		if strings.Contains(text, indicator) {
			return true
		}
	}
	return false
}
