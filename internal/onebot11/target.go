package onebot11

import (
	"encoding/json"
	"strconv"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
)

func (i *instance) targetParams(to string) (map[string]any, error) {
	instanceID, chatType, id, thread, err := msg.ParseSID(to)
	if err != nil {
		return nil, err
	}
	if instanceID != i.id || thread != "" {
		return nil, errcode.Unsupported.New("unsupported onebot target")
	}
	if number, err := strconv.ParseInt(id, 10, 64); err != nil || number <= 0 {
		return nil, errcode.InvalidArgument.New("invalid target ID")
	}

	switch chatType {
	case msg.ChatGroup:
		return map[string]any{"message_type": "group", "group_id": json.Number(id)}, nil
	case msg.ChatPrivate:
		return map[string]any{"message_type": "private", "user_id": json.Number(id)}, nil
	default:
		return nil, errcode.InvalidArgument.New("invalid onebot chat")
	}
}
