package forwardmessage

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/dispatch"
)

// Handle 查询当前会话的合并转发内容，保留平台回执及错误。
func Handle(ctx context.Context, instanceID, to string, params client.GetForwardMessageParams, call dispatch.Call) (json.RawMessage, *errcode.Error) {
	return dispatch.Execute(ctx, instanceID, to, "get_forward_msg", params, call, dispatch.Chat)
}
