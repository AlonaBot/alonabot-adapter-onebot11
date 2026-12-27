package action

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	obaction "github.com/AlonaBot/alonabot-adapter-onebot11/action"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// groupFiles 校验目标标识并要求同步回执，保留失败或不完整的原始数据。
func groupFiles(ctx context.Context, endpoint string, args map[string]any, call Call) (json.RawMessage, *errcode.Error) {
	// 1. 空目录标识会让部分实现端回到根目录。
	for _, key := range []string{"name", "folder_id", "file_id"} {
		if value, ok := args[key].(string); ok && strings.TrimSpace(value) == "" {
			return nil, errcode.InvalidArgument.New("empty onebot " + key)
		}
	}
	if endpoint == obaction.DeleteGroupFolderDef.LocalName() && args["folder_id"] == "/" {
		return nil, errcode.InvalidArgument.New("cannot delete the group root folder")
	}

	// 2. 平台错误优先，写操作未获确认时不重发。
	var result client.SynchronousData
	if err := call(ctx, endpoint, args, &result); err != nil {
		return result.Raw, protocol.MapError(err)
	}
	return result.Raw, checkGroupFiles(endpoint, args, result.Raw)
}

// checkGroupFiles 区分缺失字段与空目录，并识别外层成功回执中的业务失败。
func checkGroupFiles(endpoint string, args map[string]any, raw json.RawMessage) *errcode.Error {
	switch endpoint {
	case obaction.GetGroupFileSystemInfoDef.LocalName():
		var quota obaction.GroupFileSystem
		if err := json.Unmarshal(raw, &quota); err != nil {
			return protocol.MapError(err)
		}
		if quota.FileCount == nil || quota.LimitCount == nil || quota.UsedSpace == nil || quota.TotalSpace == nil {
			return errcode.Unavailable.New("incomplete onebot group file quota")
		}
	case obaction.GetGroupRootFilesDef.LocalName(), obaction.GetGroupFilesByFolderDef.LocalName():
		var listing obaction.GroupFiles
		if err := json.Unmarshal(raw, &listing); err != nil {
			return protocol.MapError(err)
		}
		if listing.Files == nil || listing.Folders == nil {
			return errcode.Unavailable.New("incomplete onebot group file listing")
		}
	case obaction.DeleteGroupFileDef.LocalName():
		var deletion obaction.DeletedGroupFile
		if err := json.Unmarshal(raw, &deletion); err != nil {
			return protocol.MapError(err)
		}
		if deletion.Result != 0 || deletion.Transfer.Result.RetCode != 0 || len(deletion.Transfer.FailedFileIDs) > 0 {
			return errcode.FailedPrecondition.New("onebot group file deletion failed")
		}
		if ids := deletion.Transfer.SuccessFileIDs; ids != nil && !slices.Contains(ids, args["file_id"].(string)) {
			return errcode.Unavailable.New("onebot deletion did not confirm the requested file ID")
		}
	default:
		var receipt struct {
			obaction.GroupFileReceipt
			Result obaction.GroupFileReceipt `json:"result"`
		}
		if err := json.Unmarshal(raw, &receipt); err != nil {
			return protocol.MapError(err)
		}
		if receipt.RetCode != 0 || receipt.Result.RetCode != 0 {
			return errcode.FailedPrecondition.New("onebot group file operation failed")
		}
	}
	return nil
}
