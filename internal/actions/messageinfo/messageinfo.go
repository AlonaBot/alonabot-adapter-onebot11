package messageinfo

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/dispatch"
)

// Handle 查询消息详情，保留平台回执及错误。
func Handle(ctx context.Context, instanceID, to string, params client.GetMessageParams, call dispatch.Call) (json.RawMessage, *errcode.Error) {
	return dispatch.Execute(ctx, instanceID, to, "get_msg", params, call, dispatch.Chat)
}
