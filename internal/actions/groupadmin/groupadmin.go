package groupadmin

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/dispatch"
)

// Handle 设置当前群内成员的管理员状态，保留平台回执及错误。
func Handle(ctx context.Context, instanceID, to string, params client.SetGroupAdminParams, call dispatch.Call) (json.RawMessage, *errcode.Error) {
	return dispatch.Execute(ctx, instanceID, to, "set_group_admin", params, call, dispatch.Group)
}
