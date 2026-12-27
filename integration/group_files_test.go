package onebot11_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	sdkaction "github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11"
	"github.com/AlonaBot/alonabot-adapter-onebot11/action"
	"github.com/AlonaBot/alonabot-adapter-onebot11/onebottest"
)

// TestGroupFileActions 经公开注册入口和模拟 WebSocket 核对当前群、目录定位及原始回执。
func TestGroupFileActions(t *testing.T) {
	// 1. 使用已知清单，目标文件位于服务端第二页，与根目录文件同名。
	server := onebottest.NewServer(t, "")
	bound := adapter.Bind(onebot11.New())
	if _, err := bound.Freeze(); err != nil {
		t.Fatal(err)
	}
	running := startInstance(t, t.Context(), server, "", newRecordingCore(t))
	group := message.SID("integration", message.ChatGroup, "9", "")
	call := func(name, params, status string, code int, data any, want errcode.Code) json.RawMessage {
		t.Helper()
		var args map[string]any
		decoder := json.NewDecoder(strings.NewReader(params))
		decoder.UseNumber()
		if err := decoder.Decode(&args); err != nil {
			t.Fatal(err)
		}
		args["group_id"] = json.Number("9")
		server.Respond(name, func(got map[string]any) (string, int, any) {
			if !maps.Equal(got, args) {
				t.Errorf("%s: got %v, want %v", name, got, args)
			}
			return status, code, data
		})
		raw, failure := bound.Action(running, t.Context(), group, "onebot11."+name, 1, json.RawMessage(params))
		if (want == 0 && failure != nil) || (want != 0 && (failure == nil || failure.Code != want)) {
			t.Fatalf("%s: %v, want %v", name, failure, want)
		}
		if status == "async" {
			return raw
		}
		expected, err := json.Marshal(data)
		if err != nil || string(raw) != string(expected) {
			t.Fatalf("%s: got %s, want %s (%v)", name, raw, expected, err)
		}
		return raw
	}
	call("get_group_file_system_info", `{}`, "ok", 0, json.RawMessage(`{"file_count":22,"limit_count":10000,"used_space":0,"total_space":10737418240}`), 0)
	call("get_group_root_files", `{}`, "ok", 0, json.RawMessage(`{"files":[{"file_id":"root","file_name":"a"}],"folders":[{"folder_id":"d","total_file_count":21}]}`), 0)
	files := make([]action.GroupFile, 21)
	for i := range files {
		files[i] = action.GroupFile{FileID: fmt.Sprint(i), FileName: "a", GroupID: 9}
	}
	raw := call("get_group_files_by_folder", `{"folder_id":"d","file_count":21}`, "ok", 0, action.GroupFiles{Files: files, Folders: []action.GroupFolder{}}, 0)
	var listing action.GroupFiles
	if err := json.Unmarshal(raw, &listing); err != nil || len(listing.Files) != 21 || listing.Files[20].FileID != "20" {
		t.Fatalf("listing %s: %v", raw, err)
	}

	// 2. 同名文件按 ID 取址和删除，非空目录拒绝后保留原因。
	call("get_group_file_url", `{"file_id":"20"}`, "ok", 0, json.RawMessage(`{"url":"https://example.invalid/a"}`), 0)
	call("delete_group_folder", `{"folder_id":"d"}`, "failed", 403, json.RawMessage(`{"reason":"not empty"}`), errcode.FailedPrecondition)
	call("delete_group_file", `{"file_id":"20","busid":102}`, "ok", 0, json.RawMessage(`{"result":0,"transGroupFileResult":{"successFileIdList":["20"],"failFileIdList":[]}}`), 0)
	call("delete_group_file", `{"file_id":"20"}`, "failed", 404, nil, errcode.FailedPrecondition)
	call("delete_group_file", `{"file_id":"19"}`, "ok", 0, json.RawMessage(`{"result":0,"transGroupFileResult":{"successFileIdList":["20"]}}`), errcode.Unavailable)
	call("delete_group_file", `{"file_id":"19"}`, "ok", 0, json.RawMessage(`{"result":0,"transGroupFileResult":{"successFileIdList":[]}}`), errcode.Unavailable)
	call("delete_group_file", `{"file_id":"19"}`, "ok", 0, nil, 0)
	call("delete_group_file", `{"file_id":"18"}`, "ok", 0, json.RawMessage(`{"result":0,"transGroupFileResult":{"failFileIdList":["18"]}}`), errcode.FailedPrecondition)
	call("delete_group_folder", `{"folder_id":"d"}`, "async", 1, nil, errcode.Unavailable)
	call("get_group_file_url", `{"file_id":"20"}`, "failed", 404, json.RawMessage(`{"reason":"expired"}`), errcode.FailedPrecondition)
	call("create_group_file_folder", `{"name":"test"}`, "ok", 0, json.RawMessage(`{"result":{"retCode":0},"groupItem":{"folderInfo":{"folderId":"new"}}}`), 0)
	call("get_group_files_by_folder", `{"folder_id":"new"}`, "ok", 0, action.GroupFiles{Files: []action.GroupFile{}, Folders: []action.GroupFolder{}}, 0)
	call("delete_group_folder", `{"folder_id":"new"}`, "ok", 0, nil, 0)

	// 3. 列表缺失、动作缺失及私聊目标均返回错误。
	call("get_group_root_files", `{}`, "ok", 0, json.RawMessage(`{"files":[]}`), errcode.Unavailable)
	call("get_group_root_files", `{}`, "failed", 1404, json.RawMessage(`{"reason":"unsupported"}`), errcode.Unsupported)
	before := len(server.Calls())
	_, failure := bound.Action(running, t.Context(), message.SID("integration", message.ChatPrivate, "7", ""), "onebot11.delete_group_file", 1, json.RawMessage(`{"file_id":"20"}`))
	if failure == nil || failure.Code != errcode.Unsupported || len(server.Calls()) != before {
		t.Fatalf("private deletion: %v", failure)
	}
}

// TestDeleteRequiresConfirmation 验证异步撤回停止后续操作，已确认的条目仍然保留。
func TestDeleteRequiresConfirmation(t *testing.T) {
	server := onebottest.NewServer(t, "")
	running := startInstance(t, t.Context(), server, "", newRecordingCore(t))
	server.Respond("delete_msg", func(args map[string]any) (string, int, any) {
		switch fmt.Sprint(args["message_id"]) {
		case "21":
			return "ok", 0, nil
		case "22":
			return "async", 1, nil
		default:
			t.Errorf("unexpected delete %v", args)
			return "failed", 400, nil
		}
	})
	result, err := running.(adapter.Deleter).Delete(t.Context(), message.SID("integration", message.ChatGroup, "9", ""), []string{"21", "22", "23"})
	if err == nil || err.Code != errcode.Unavailable || len(result.Items) != 3 || result.Items[0].Status != message.PartAccepted || result.Items[1].Status != message.PartUnknown || result.Items[1].Error == nil || result.Items[2].Status != message.PartNotAttempted {
		t.Fatalf("delete: %+v, %v", result, err)
	}
}

// TestGroupFileDiscovery 核对冻结后交给 Core 的群聊范围和操作影响。
func TestGroupFileDiscovery(t *testing.T) {
	descriptor, err := adapter.Bind(onebot11.New()).Freeze()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []adapter.ActionDeclaration{
		action.GetGroupFileSystemInfoDef.ChatTypes(message.ChatGroup).Effect(sdkaction.ReadOnly).Declaration(),
		action.GetGroupRootFilesDef.ChatTypes(message.ChatGroup).Effect(sdkaction.ReadOnly).Declaration(),
		action.GetGroupFilesByFolderDef.ChatTypes(message.ChatGroup).Effect(sdkaction.ReadOnly).Declaration(),
		action.CreateGroupFileFolderDef.ChatTypes(message.ChatGroup).Effect(sdkaction.Write).Declaration(),
		action.DeleteGroupFolderDef.ChatTypes(message.ChatGroup).Effect(sdkaction.Destructive).Declaration(),
		action.DeleteGroupFileDef.ChatTypes(message.ChatGroup).Effect(sdkaction.Destructive).Declaration(),
	} {
		if !slices.ContainsFunc(descriptor.Actions, func(got adapter.ActionDeclaration) bool { return reflect.DeepEqual(got, want) }) {
			t.Errorf("missing group-only declaration with expected effect for %s", want.Name())
		}
	}
}
