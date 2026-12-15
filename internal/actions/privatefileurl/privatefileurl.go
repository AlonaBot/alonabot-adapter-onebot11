package privatefileurl

import (
	"context"
	"encoding/json"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/dispatch"
)

// Handle 查询当前私聊文件的下载地址，保留平台回执及错误。
func Handle(ctx context.Context, instanceID, to string, params client.GetPrivateFileURLParams, call dispatch.Call) (json.RawMessage, *errcode.Error) {
	return dispatch.Execute(ctx, instanceID, to, "get_private_file_url", params, call, dispatch.PrivateFile)
}
