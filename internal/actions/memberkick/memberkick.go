package memberkick

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/dispatch"
)

// Handle 将成员移出当前群，保留平台回执及错误。
func Handle(ctx context.Context, instanceID, to string, params client.SetGroupKickParams, call dispatch.Call) (json.RawMessage, *errcode.Error) {
	return dispatch.Execute(ctx, instanceID, to, "set_group_kick", params, call, dispatch.Group)
}
