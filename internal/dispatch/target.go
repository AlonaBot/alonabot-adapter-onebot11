package dispatch

import (
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

// Account 仅接受无会话的账号级动作。
func Account(_, to, endpoint string, _ map[string]any) (string, *errcode.Error) {
	if to != "" {
		return "", errcode.InvalidArgument.New("account action requires empty target")
	}
	return endpoint, nil
}

// Chat 校验当前实例的会话，不增加额外的平台目标参数。
func Chat(instanceID, to, endpoint string, _ map[string]any) (string, *errcode.Error) {
	if _, err := protocol.TargetParams(instanceID, to); err != nil {
		return "", protocol.MapError(err)
	}
	return endpoint, nil
}

// Group 仅接受群聊，并以当前群号覆盖平台目标。
func Group(instanceID, to, endpoint string, params map[string]any) (string, *errcode.Error) {
	target, err := protocol.TargetParams(instanceID, to)
	if err != nil {
		return "", protocol.MapError(err)
	}
	if target["message_type"] != "group" {
		return "", errcode.Unsupported.New("action requires group target")
	}
	params["group_id"] = target["group_id"]
	return endpoint, nil
}

// GroupFile 只把当前群号发给群文件下载地址接口。
func GroupFile(instanceID, to, endpoint string, params map[string]any) (string, *errcode.Error) {
	return fileTarget(instanceID, to, endpoint, params, "group", "group_id")
}

// PrivateFile 只把当前私聊对象发给私聊文件下载地址接口。
func PrivateFile(instanceID, to, endpoint string, params map[string]any) (string, *errcode.Error) {
	return fileTarget(instanceID, to, endpoint, params, "private", "user_id")
}

// fileTarget 清除请求里提供的两种身份，只留下与实际会话匹配的一种。
func fileTarget(instanceID, to, endpoint string, params map[string]any, kind, key string) (string, *errcode.Error) {
	target, err := protocol.TargetParams(instanceID, to)
	if err != nil {
		return "", protocol.MapError(err)
	}
	if target["message_type"] != kind {
		return "", errcode.InvalidArgument.New("file URL action requires matching session")
	}
	delete(params, "group_id")
	delete(params, "user_id")
	params[key] = target[key]
	return endpoint, nil
}
