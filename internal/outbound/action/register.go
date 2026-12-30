// Package action 注册 OneBot 11 动作，核对可信目标并执行平台调用。
package action

import (
	"context"
	"encoding/json"

	sdkaction "github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	obaction "github.com/AlonaBot/alonabot-adapter-onebot11/action"
)

// Runtime 提供注册器从实例取得身份和平台调用能力的入口。
type Runtime[I adapter.Instance] struct {
	InstanceID func(I) string
	AccountID  func(I) string
	Call       func(I, context.Context, string, any, any) error // 普通动作接受异步回执。
	Sync       func(I) (SynchronousCall, *errcode.Error)        // 表情动作多次调用使用同一连接。
}

// Register 只绑定共享定义与平台目标策略，参数和返回类型均从定义推导。
func Register[I adapter.Instance](r *adapter.Registry[I], runtime Runtime[I]) {
	r.Actions(
		chat(runtime, Group, obaction.GetGroupFileSystemInfoDef),
		chat(runtime, Group, obaction.GetGroupRootFilesDef),
		chat(runtime, Group, obaction.GetGroupFilesByFolderDef),
		chat(runtime, Group, obaction.CreateGroupFileFolderDef),
		obaction.MoveGroupFileDef.HandleResult(runtime.moveGroupFile),
		chat(runtime, Group, obaction.RenameGroupFileDef),
		chat(runtime, Group, obaction.DeleteGroupFolderDef),
		chat(runtime, Group, obaction.DeleteGroupFileDef),
		chat(runtime, GroupFile, obaction.GetGroupFileURLDef),
		chat(runtime, PrivateFile, obaction.GetPrivateFileURLDef),
		chat(runtime, Group, obaction.SetGroupBanDef),
		chat(runtime, Group, obaction.SetGroupWholeBanDef),
		chat(runtime, Group, obaction.SetGroupKickDef),
		chat(runtime, Group, obaction.SetGroupCardDef),
		chat(runtime, Group, obaction.SetGroupSpecialTitleDef),
		chat(runtime, Group, obaction.SetGroupAdminDef),
		chat(runtime, Group, obaction.SetGroupNameDef),
		chat(runtime, Group, obaction.SetGroupLeaveDef),
		chat(runtime, Group, obaction.GetGroupInfoDef),
		chat(runtime, Group, obaction.GetGroupShutListDef),
		chat(runtime, Group, obaction.GetGroupHonorInfoDef),
		chat(runtime, Group, obaction.GetGroupMemberInfoDef),
		chat(runtime, Group, obaction.GetGroupMemberListDef),
		chat(runtime, Group, obaction.GetGroupMessageHistoryDef),
		obaction.GetMessageDef.HandleResult(runtime.getMessage),
		chat(runtime, Chat, obaction.GetForwardMessageDef),
		chat(runtime, routePoke, obaction.PokeDef),
		account(runtime, obaction.SetFriendAddRequestDef),
		account(runtime, obaction.SetGroupAddRequestDef),
		account(runtime, obaction.GetStrangerInfoDef),
		account(runtime, obaction.GetFriendListDef),
		account(runtime, obaction.GetGroupListDef),
		account(runtime, obaction.SendLikeDef),
		obaction.AddReactionDef.HandleResult(runtime.addReaction),
		content(runtime, obaction.SetEssenceMessageDef),
		content(runtime, obaction.DeleteEssenceMessageDef),
		content(runtime, obaction.GetEssenceMessageListDef),
		content(runtime, obaction.GetGroupNoticeDef),
		content(runtime, obaction.SendGroupNoticeDef),
		content(runtime, obaction.DeleteGroupNoticeDef),
	)
}

// chat 由会话动作的可信目标提供 SID，不从插件参数推断群号。
func chat[I adapter.Instance, P, R any](runtime Runtime[I], policy Policy, def sdkaction.ChatDefinition[P, R]) adapter.ActionBinding[I] {
	return def.HandleResult(func(i I, ctx context.Context, target adapter.ChatTarget, p P) (*sdkaction.Result[R], error) {
		return execute[R](runtime, i, ctx, target.SID, def.LocalName(), p, policy)
	})
}

// account 保留账号操作不依赖会话的签名。
func account[I adapter.Instance, P, R any](runtime Runtime[I], def sdkaction.AccountDefinition[P, R]) adapter.ActionBinding[I] {
	return def.HandleResult(func(i I, ctx context.Context, p P) (*sdkaction.Result[R], error) {
		return execute[R](runtime, i, ctx, "", def.LocalName(), p, Account)
	})
}

// execute 沿用目标策略和连接选择，保留调用出错时随附的结果。
func execute[R any, I adapter.Instance](runtime Runtime[I], i I, ctx context.Context, to, name string, params any, policy Policy) (*sdkaction.Result[R], error) {
	call := func(ctx context.Context, endpoint string, args, out any) error {
		return runtime.Call(i, ctx, endpoint, args, out)
	}
	raw, failure := dispatch(ctx, runtime.InstanceID(i), to, name, params, call, policy)
	return response[R](raw, failure)
}

// addReaction 在同一连接核验消息归属与执行表情操作。
func (r Runtime[I]) addReaction(i I, ctx context.Context, target adapter.ChatTarget, p obaction.AddReactionParams) (*sdkaction.Result[*obaction.Receipt], error) {
	raw, failure := handleReaction(ctx, r.InstanceID(i), r.AccountID(i), target.SID, p, func() (SynchronousCall, *errcode.Error) { return r.Sync(i) })
	return response[*obaction.Receipt](raw, failure)
}

// response 区分没有响应体、有效的 JSON null 和带原始数据的失败。
func response[R any](raw json.RawMessage, failure *errcode.Error) (*sdkaction.Result[R], error) {
	var result *sdkaction.Result[R]
	if len(raw) > 0 {
		result = &sdkaction.Result[R]{Raw: raw}
	}
	if failure != nil {
		return result, failure
	}
	return result, nil
}
