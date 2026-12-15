package friendrequest

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/dispatch"
)

// Handle 处理当前账号的好友申请，保留平台回执及错误。
func Handle(ctx context.Context, instanceID, to string, params client.SetFriendAddRequestParams, call dispatch.Call) (json.RawMessage, *errcode.Error) {
	return dispatch.Execute(ctx, instanceID, to, "set_friend_add_request", params, call, dispatch.Account)
}
