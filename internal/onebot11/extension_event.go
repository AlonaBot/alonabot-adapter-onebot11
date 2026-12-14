package onebot11

import (
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/alonabot-adapter-onebot11/event"
)

// eventDefinitions 返回与公开订阅共享身份和载荷的扩展事件定义。
func eventDefinitions() []adapter.EventDefinition {
	return []adapter.EventDefinition{
		event.Poke,
		event.LuckyKing,
		event.Honor,
		event.GroupAdmin,
		event.GroupBan,
		event.GroupUpload,
		event.FriendAdd,
		event.FriendRequest,
		event.GroupRequest,
		event.InputStatus,
		event.Notice,
		event.Request,
	}
}
