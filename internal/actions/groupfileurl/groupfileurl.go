package groupfileurl

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/dispatch"
)

// Handle 查询当前群文件的下载地址，保留平台回执及错误。
func Handle(ctx context.Context, instanceID, to string, params client.GetGroupFileURLParams, call dispatch.Call) (json.RawMessage, *errcode.Error) {
	return dispatch.Execute(ctx, instanceID, to, "get_group_file_url", params, call, dispatch.GroupFile)
}
