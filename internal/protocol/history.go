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

// IsActionUnsupported 按失败回执的动作、错误码和实现端文案判断群历史和群文件动作是否不可用。
func IsActionUnsupported(action string, retcode int, message, wording string) bool {
	if action != obaction.GetGroupMessageHistoryDef.LocalName() && !IsGroupFileAction(action) && action != obaction.GetGroupFileURLDef.LocalName() {
		// 公告使用实现端的扩展名，不是对插件公开的动作名。
		switch action {
		case obaction.GetGroupShutListDef.LocalName(), obaction.GetGroupHonorInfoDef.LocalName(),
			obaction.SetEssenceMessageDef.LocalName(), obaction.DeleteEssenceMessageDef.LocalName(), obaction.GetEssenceMessageListDef.LocalName(),
			"_get_group_notice", "_send_group_notice", "_del_group_notice":
		default:
			return false
		}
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
