package groupleave

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/dispatch"
)

// Handle 退出或解散当前群，保留平台回执及错误。
func Handle(ctx context.Context, instanceID, to string, params client.SetGroupLeaveParams, call dispatch.Call) (json.RawMessage, *errcode.Error) {
	return dispatch.Execute(ctx, instanceID, to, "set_group_leave", params, call, dispatch.Group)
}
