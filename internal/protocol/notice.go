package protocol

import obaction "github.com/AlonaBot/alonabot-adapter-onebot11/action"

const (
	// GetGroupNotice 查询群公告，使用实现端带下划线的扩展名。
	GetGroupNotice = "_get_group_notice"
	// SendGroupNotice 发布群公告。
	SendGroupNotice = "_send_group_notice"
	// DeleteGroupNotice 删除指定群公告。
	DeleteGroupNotice = "_del_group_notice"
)

// IsGroupContentWrite 仅匹配同步成功时允许省略 data 的群公告和精华写操作。
func IsGroupContentWrite(action string) bool {
	switch action {
	case SendGroupNotice, DeleteGroupNotice, obaction.SetEssenceMessageDef.LocalName(), obaction.DeleteEssenceMessageDef.LocalName():
		return true
	}
	return false
}
