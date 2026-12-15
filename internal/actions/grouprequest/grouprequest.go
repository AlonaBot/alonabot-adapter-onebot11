package grouprequest

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/dispatch"
)

// Handle 处理当前账号收到的群申请，保留平台回执及错误。
func Handle(ctx context.Context, instanceID, to string, params client.SetGroupAddRequestParams, call dispatch.Call) (json.RawMessage, *errcode.Error) {
	return dispatch.Execute(ctx, instanceID, to, "set_group_add_request", params, call, dispatch.Account)
}
