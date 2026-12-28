package protocol

import (
	"strings"

	obaction "github.com/AlonaBot/alonabot-adapter-onebot11/action"
)

// actionNotFound 标识实现端未提供请求中的动作。
const actionNotFound = 1404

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

// isGroupExtension 按实际发给实现端的动作名识别群管理扩展。
func isGroupExtension(action string) bool {
	switch action {
	case obaction.GetGroupShutListDef.LocalName(), obaction.GetGroupHonorInfoDef.LocalName(),
		"set_essence_msg", "delete_essence_msg", "get_essence_msg_list", "_get_group_notice", "_send_group_notice", "_del_group_notice":
		return true
	}
	return false
}

// IsActionUnsupported 按失败回执的动作、错误码和实现端文案判断扩展动作是否不可用。
func IsActionUnsupported(action string, retcode int, message, wording string) bool {
	if action != obaction.GetGroupMessageHistoryDef.LocalName() && !IsGroupFileAction(action) && action != obaction.GetGroupFileURLDef.LocalName() && !isGroupExtension(action) {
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
