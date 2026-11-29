package onebot11

import (
	"encoding/json"
	"strconv"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
)

func targetParams(to string) (map[string]any, error) {
	adapterID, chat, thread, err := msg.ParseSID(to)
	if err != nil {
		return nil, err
	}
	if adapterID != AdapterID || thread != "" {
		return nil, errcode.Unsupported.New("unsupported onebot target")
	}
	for _, kind := range []string{"group", "private"} {
		prefix := kind + ":"
		if len(chat) > len(prefix) && chat[:len(prefix)] == prefix {
			id := chat[len(prefix):]
			if number, err := strconv.ParseInt(id, 10, 64); err != nil || number <= 0 {
				return nil, errcode.InvalidArgument.New("invalid target ID")
			}
			key := "user_id"
			if kind == "group" {
				key = "group_id"
			}
			return map[string]any{"message_type": kind, key: json.Number(id)}, nil
		}
	}
	return nil, errcode.InvalidArgument.New("invalid onebot chat")
}
