package grouplist

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/dispatch"
)

// Handle 查询当前账号加入的群聊，保留平台回执及错误。
func Handle(ctx context.Context, instanceID, to string, params client.GetGroupListParams, call dispatch.Call) (json.RawMessage, *errcode.Error) {
	return dispatch.Execute(ctx, instanceID, to, "get_group_list", params, call, dispatch.Account)
}
