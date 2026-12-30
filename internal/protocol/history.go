package protocol

import (
	"strings"

	obaction "github.com/AlonaBot/alonabot-adapter-onebot11/action"
)

const (
	// SetMessageReactionAction 在实现端添加或撤销当前账号的表情回应。
	SetMessageReactionAction = "set_msg_emoji_like"
	// GetReactionUsersAction 查询指定表情的参与者。
	GetReactionUsersAction = "get_emoji_likes"

	// actionNotFound 标识实现端未提供请求中的动作。
	actionNotFound = 1404
)

// IsGroupFileAction 标识需要同步确认的群文件目录和配额动作。
func IsGroupFileAction(action string) bool {
	switch action {
	case obaction.GetGroupFileSystemInfoDef.LocalName(), obaction.GetGroupRootFilesDef.LocalName(), obaction.GetGroupFilesByFolderDef.LocalName(),
		obaction.MoveGroupFileDef.LocalName(), obaction.RenameGroupFileDef.LocalName(),
		obaction.CreateGroupFileFolderDef.LocalName(), obaction.DeleteGroupFolderDef.LocalName(), obaction.DeleteGroupFileDef.LocalName():
		return true
	}
	return false
}

// IsActionUnsupported 按失败回执的动作、错误码和实现端文案判断消息和群文件动作是否不可用。
func IsActionUnsupported(action string, retcode int, message, wording string) bool {
	switch action {
	case GetReactionUsersAction, SetMessageReactionAction, obaction.GetFriendMessageHistoryDef.LocalName():
		return unsupportedReceipt(retcode, message, wording)
	}
	if action != obaction.GetGroupMessageHistoryDef.LocalName() && !IsGroupFileAction(action) && action != obaction.GetGroupFileURLDef.LocalName() {
		switch action {
		case obaction.GetGroupShutListDef.LocalName(), obaction.GetGroupHonorInfoDef.LocalName(),
			obaction.GetEssenceMessageListDef.LocalName(), GetGroupNotice:
		default:
			if !IsGroupContentWrite(action) {
				return false
			}
		}
	}
	return unsupportedReceipt(retcode, message, wording)
}

// unsupportedReceipt 仅对已登记的扩展动作识别实现端的缺失回执。
func unsupportedReceipt(retcode int, message, wording string) bool {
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
