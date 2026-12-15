package strangerinfo

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/dispatch"
)

// Handle 查询指定用户的基本资料，保留平台回执及错误。
func Handle(ctx context.Context, instanceID, to string, params client.GetStrangerInfoParams, call dispatch.Call) (json.RawMessage, *errcode.Error) {
	return dispatch.Execute(ctx, instanceID, to, "get_stranger_info", params, call, dispatch.Account)
}
