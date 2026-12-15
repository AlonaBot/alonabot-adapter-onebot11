package memberinfo

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/dispatch"
)

// Handle 查询当前群内成员的资料，保留平台回执及错误。
func Handle(ctx context.Context, instanceID, to string, params client.GetGroupMemberInfoParams, call dispatch.Call) (json.RawMessage, *errcode.Error) {
	return dispatch.Execute(ctx, instanceID, to, "get_group_member_info", params, call, dispatch.Group)
}
