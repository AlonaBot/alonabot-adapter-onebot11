package action

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	sdkaction "github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	obaction "github.com/AlonaBot/alonabot-adapter-onebot11/action"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// moveGroupFile 在同一条已核验的连接上确定目录参数并执行一次移动，避免重连后方言变化。
func (r Runtime[I]) moveGroupFile(i I, ctx context.Context, target adapter.ChatTarget, p obaction.MoveGroupFileParams) (*sdkaction.Result[*obaction.GroupFileChange], error) {
	// 1. 文件标识只在当前实现端有效，群号来自可信会话。
	args := map[string]any{"file_id": p.FileID}
	endpoint, failure := Group(r.InstanceID(i), target.SID, obaction.MoveGroupFileDef.LocalName(), args)
	if failure != nil {
		return nil, failure
	}
	if strings.TrimSpace(p.FileID) == "" || strings.TrimSpace(p.CurrentParentDirectory) == "" || strings.TrimSpace(p.TargetParentDirectory) == "" || p.CurrentParentDirectory == p.TargetParentDirectory {
		return nil, errcode.InvalidArgument.New("expected a file ID and distinct source and target folders")
	}

	// 2. 两端目录字段不兼容，未知实现不试写。
	call, failure := r.Sync(i)
	if failure != nil {
		return nil, failure
	}
	version, err := call(ctx, versionInfoAction, nil)
	if err != nil {
		return nil, protocol.MapError(err)
	}
	var app struct {
		Name string `json:"app_name"`
	}
	if json.Unmarshal(version, &app) != nil || app.Name == "" {
		return nil, errcode.Unavailable.New("missing onebot implementation name")
	}
	switch app.Name {
	case "NapCat.Onebot", "NapCatQQ", "NapCat":
		args["current_parent_directory"], args["target_parent_directory"] = p.CurrentParentDirectory, p.TargetParentDirectory
	case snowLumaAppName:
		args["parent_directory"], args["target_directory"] = p.CurrentParentDirectory, p.TargetParentDirectory
	default:
		return nil, errcode.Unsupported.New("unknown onebot group file move parameters")
	}

	// 3. 只有 SnowLuma 的移动允许同步空回执；失败或未确认均不换参数重试。
	raw, err := call(ctx, endpoint, args)
	raw, failure = checkFileChange(raw, err, app.Name == snowLumaAppName)
	return response[*obaction.GroupFileChange](raw, failure)
}

// checkFileChange 只保留声明允许的确认对象或 null，平台错误优先于业务确认。
func checkFileChange(raw json.RawMessage, err error, allowNull bool) (json.RawMessage, *errcode.Error) {
	failure := protocol.MapError(err)
	if string(raw) == "null" && (failure != nil || allowNull) {
		return raw, failure
	}
	var ack map[string]json.RawMessage
	if json.Unmarshal(raw, &ack) == nil {
		switch string(ack["ok"]) {
		case "true":
			return raw, failure
		case "false":
			if failure == nil {
				failure = errcode.FailedPrecondition.New("onebot group file change rejected")
			}
			return raw, failure
		}
	}
	if failure == nil {
		failure = errcode.Unavailable.New("missing onebot group file confirmation")
	}
	return nil, failure
}

// groupFiles 校验目标标识并要求同步回执，保留失败或不完整的原始数据。
func groupFiles(ctx context.Context, endpoint string, args map[string]any, call Call) (json.RawMessage, *errcode.Error) {
	// 1. 空目录标识会让部分实现端回到根目录。
	for _, key := range []string{"name", "folder_id", "file_id", "current_parent_directory", "new_name"} {
		if value, ok := args[key].(string); ok && strings.TrimSpace(value) == "" {
			return nil, errcode.InvalidArgument.New("empty onebot " + key)
		}
	}
	if name, ok := args["new_name"].(string); ok {
		trimmed := strings.TrimSpace(name)
		if strings.ContainsAny(name, "/\\\x00") || trimmed == "." || trimmed == ".." {
			return nil, errcode.InvalidArgument.New("expected a file name, not a path")
		}
	}
	if endpoint == obaction.DeleteGroupFolderDef.LocalName() && args["folder_id"] == "/" {
		return nil, errcode.InvalidArgument.New("cannot delete the group root folder")
	}

	// 2. 平台错误优先，写操作未获确认时不重发。
	var result client.SynchronousData
	err := call(ctx, endpoint, args, &result)
	if endpoint == obaction.RenameGroupFileDef.LocalName() {
		return checkFileChange(result.Raw, err, false)
	}
	if err != nil {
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
