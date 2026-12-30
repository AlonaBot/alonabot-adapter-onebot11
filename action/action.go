// Package action 声明可由插件直接调用的 OneBot 11 平台动作，无需导入连接实现。
package action

import (
	sdkaction "github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	sdkmessage "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
)

// OneBot11 为平台调用绑定当前账号或显式指定的会话。
const OneBot11 = adapter.Namespace("onebot11")

// groupManager 要求触发 Agent 的用户是当前群的管理员或 Core 管理员。
var groupManager = permission.ChatAdmin.Or(permission.Admin)

// Receipt 保留写操作的可选平台回执；没有内容的 data 为 null。
type Receipt struct {
	Result *bool `json:"result,omitempty"` // NapCat 表情操作会返回明确的确认结果。
}

// SetGroupBanDef 在当前群禁言成员，时长为 0 表示解除。
var SetGroupBanDef, SetGroupBan = sdkaction.Chat[SetGroupBanParams, *Receipt](OneBot11).Name("set_group_ban").Description("设置群成员禁言时长，0 秒表示解除禁言").Effect(sdkaction.Write).Permission(groupManager).ChatTypes(sdkmessage.ChatGroup).Export()

// SetGroupWholeBanDef 切换全员禁言。
var SetGroupWholeBanDef, SetGroupWholeBan = sdkaction.Chat[SetGroupWholeBanParams, *Receipt](OneBot11).Name("set_group_whole_ban").Description("开启或关闭当前群的全员禁言").Effect(sdkaction.Write).Permission(groupManager).ChatTypes(sdkmessage.ChatGroup).Export()

// SetGroupKickDef 从当前群移出成员。
var SetGroupKickDef, SetGroupKick = sdkaction.Chat[SetGroupKickParams, *Receipt](OneBot11).Name("set_group_kick").Description("移出当前群的成员，可拒绝其后续申请").Effect(sdkaction.Destructive).Permission(groupManager).ChatTypes(sdkmessage.ChatGroup).Export()

// SetGroupCardDef 设置或清空群名片。
var SetGroupCardDef, SetGroupCard = sdkaction.Chat[SetGroupCardParams, *Receipt](OneBot11).Name("set_group_card").Description("设置或清空成员的群名片").Effect(sdkaction.Write).Permission(groupManager).ChatTypes(sdkmessage.ChatGroup).Export()

// SetGroupSpecialTitleDef 区分省略时长、零时长和永久头衔。
var SetGroupSpecialTitleDef, SetGroupSpecialTitle = sdkaction.Chat[SetGroupSpecialTitleParams, *Receipt](OneBot11).Name("set_group_special_title").Description("设置或清空群成员的专属头衔").Effect(sdkaction.Write).Permission(groupManager).ChatTypes(sdkmessage.ChatGroup).Export()

// SetGroupAdminDef 变更成员的群管理员身份。
var SetGroupAdminDef, SetGroupAdmin = sdkaction.Chat[SetGroupAdminParams, *Receipt](OneBot11).Name("set_group_admin").Description("设置或撤销群管理员").Effect(sdkaction.Write).Permission(permission.Admin).ChatTypes(sdkmessage.ChatGroup).Export()

// SetGroupNameDef 修改当前群名。
var SetGroupNameDef, SetGroupName = sdkaction.Chat[SetGroupNameParams, *Receipt](OneBot11).Name("set_group_name").Description("修改当前群的名称").Effect(sdkaction.Write).Permission(groupManager).ChatTypes(sdkmessage.ChatGroup).Export()

// SetGroupLeaveDef 按机器人身份选择退出或解散群。
var SetGroupLeaveDef, SetGroupLeave = sdkaction.Chat[SetGroupLeaveParams, *Receipt](OneBot11).Name("set_group_leave").Description("退出当前群，机器人是群主时可解散群").Effect(sdkaction.Destructive).Permission(permission.Admin).ChatTypes(sdkmessage.ChatGroup).Export()

// GetGroupInfoDef 查询当前群的名称、人数和上限。
var GetGroupInfoDef, GetGroupInfo = sdkaction.Chat[GetGroupInfoParams, Group](OneBot11).Name("get_group_info").
	Description("获取当前群的名称、成员数和人数上限").Example(GetGroupInfoParams{NoCache: true}).Effect(sdkaction.ReadOnly).ChatTypes(sdkmessage.ChatGroup).Export()

// GetGroupShutListDef 查询当前群的禁言名单。
var GetGroupShutListDef, GetGroupShutList = sdkaction.Chat[GetGroupShutListParams, []MutedMember](OneBot11).Name("get_group_shut_list").Description(actionText("get_group_shut_list.description")).Effect(sdkaction.ReadOnly).Permission(groupManager).ChatTypes(sdkmessage.ChatGroup).Export()

// GetGroupHonorInfoDef 按类别查询当前群荣誉。
var GetGroupHonorInfoDef, GetGroupHonorInfo = sdkaction.Chat[GetGroupHonorInfoParams, GroupHonor](OneBot11).Name("get_group_honor_info").Description(actionText("get_group_honor_info.description")).Effect(sdkaction.ReadOnly).ChatTypes(sdkmessage.ChatGroup).Export()

// SetEssenceMessageDef 将当前群的消息设为精华。
var SetEssenceMessageDef, SetEssenceMessage = sdkaction.Chat[EssenceMessageParams, *GroupContentReceipt](OneBot11).Name("set_essence_msg").Description(actionText("set_essence_msg.description")).Effect(sdkaction.Write).Permission(groupManager).ChatTypes(sdkmessage.ChatGroup).Export()

// DeleteEssenceMessageDef 取消精华标记，不撤回原消息。
var DeleteEssenceMessageDef, DeleteEssenceMessage = sdkaction.Chat[EssenceMessageParams, *GroupContentReceipt](OneBot11).Name("delete_essence_msg").Description(actionText("delete_essence_msg.description")).Effect(sdkaction.Destructive).Permission(groupManager).ChatTypes(sdkmessage.ChatGroup).Export()

// GetEssenceMessageListDef 查询当前群的精华消息。
var GetEssenceMessageListDef, GetEssenceMessageList = sdkaction.Chat[GetEssenceMessageListParams, []EssenceMessage](OneBot11).Name("get_essence_msg_list").Description(actionText("get_essence_msg_list.description")).Effect(sdkaction.ReadOnly).ChatTypes(sdkmessage.ChatGroup).Export()

// GetGroupNoticeDef 查询当前群的公告。
var GetGroupNoticeDef, GetGroupNotice = sdkaction.Chat[GetGroupNoticeParams, []GroupNotice](OneBot11).Name("get_group_notice").Description(actionText("get_group_notice.description")).Effect(sdkaction.ReadOnly).ChatTypes(sdkmessage.ChatGroup).Export()

// SendGroupNoticeDef 在当前群发布纯文本公告。
var SendGroupNoticeDef, SendGroupNotice = sdkaction.Chat[SendGroupNoticeParams, *GroupContentReceipt](OneBot11).Name("send_group_notice").Description(actionText("send_group_notice.description")).Effect(sdkaction.Write).Permission(groupManager).ChatTypes(sdkmessage.ChatGroup).Export()

// DeleteGroupNoticeDef 从当前群删除指定公告。
var DeleteGroupNoticeDef, DeleteGroupNotice = sdkaction.Chat[DeleteGroupNoticeParams, *GroupContentReceipt](OneBot11).Name("delete_group_notice").Description(actionText("delete_group_notice.description")).Effect(sdkaction.Destructive).Permission(groupManager).ChatTypes(sdkmessage.ChatGroup).Export()

// GetGroupMemberInfoDef 查询指定的群成员。
var GetGroupMemberInfoDef, GetGroupMemberInfo = sdkaction.Chat[GetGroupMemberInfoParams, Member](OneBot11).Name("get_group_member_info").Description("获取当前群中指定成员的资料").Effect(sdkaction.ReadOnly).ChatTypes(sdkmessage.ChatGroup).Export()

// GetGroupMemberListDef 查询当前群成员列表。
var GetGroupMemberListDef, GetGroupMemberList = sdkaction.Chat[GetGroupMemberListParams, []Member](OneBot11).Name("get_group_member_list").Description("列出当前群的所有成员").Effect(sdkaction.ReadOnly).ChatTypes(sdkmessage.ChatGroup).Export()

// GetGroupMessageHistoryDef 读取当前群的一页历史消息。
var GetGroupMessageHistoryDef, GetGroupMessageHistory = sdkaction.Chat[GetGroupMessageHistoryParams, MessageHistory](OneBot11).Name("get_group_msg_history").Description(actionText("get_group_msg_history.description")).Effect(sdkaction.ReadOnly).ChatTypes(sdkmessage.ChatGroup).Export()

// GetFriendMessageHistoryDef 读取当前私聊的一页历史消息。
var GetFriendMessageHistoryDef, GetFriendMessageHistory = sdkaction.Chat[GetFriendMessageHistoryParams, MessageHistory](OneBot11).Name("get_friend_msg_history").Description(actionText("get_friend_msg_history.description")).Effect(sdkaction.ReadOnly).ChatTypes(sdkmessage.ChatPrivate).Export()

// GetMessageDef 以平台消息编号查询消息。
var GetMessageDef, GetMessage = sdkaction.Chat[GetMessageParams, Message](OneBot11).Name("get_msg").Description("按平台消息 ID 获取消息内容和发送者").Effect(sdkaction.ReadOnly).ChatTypes(sdkmessage.ChatPrivate, sdkmessage.ChatGroup).Export()

// GetForwardMessageDef 读取标准和 SnowLuma 两种节点结构。
var GetForwardMessageDef, GetForwardMessage = sdkaction.Chat[GetForwardMessageParams, ForwardMessage](OneBot11).Name("get_forward_msg").Description("读取一条合并转发的节点").Effect(sdkaction.ReadOnly).ChatTypes(sdkmessage.ChatPrivate, sdkmessage.ChatGroup).Export()

// PokeDef 在当前群或私聊戳一戳。
var PokeDef, Poke = sdkaction.Chat[PokeParams, *Receipt](OneBot11).Name("poke").Description(actionText("poke.description")).Effect(sdkaction.Write).ChatTypes(sdkmessage.ChatPrivate, sdkmessage.ChatGroup).Export()

// AddReactionDef 为当前会话中已核验的消息添加 QQ 表情。
var AddReactionDef, AddReaction = sdkaction.Chat[AddReactionParams, *Receipt](OneBot11).Name("add_reaction").Description("给当前会话中的消息添加 QQ 表情回应").Effect(sdkaction.Write).ChatTypes(sdkmessage.ChatPrivate, sdkmessage.ChatGroup).Export()

// RemoveReactionDef 从当前会话的消息上撤销自己的 QQ 表情回应。
var RemoveReactionDef, RemoveReaction = sdkaction.Chat[RemoveReactionParams, *Receipt](OneBot11).Name("remove_reaction").Description(actionText("remove_reaction.description")).Effect(sdkaction.Write).ChatTypes(sdkmessage.ChatPrivate, sdkmessage.ChatGroup).Export()

// GetReactionUsersDef 查询当前群指定消息上回应某个表情的账号。
var GetReactionUsersDef, GetReactionUsers = sdkaction.Chat[GetReactionUsersParams, ReactionUsers](OneBot11).Name("get_reaction_users").Description(actionText("get_reaction_users.description")).Effect(sdkaction.ReadOnly).ChatTypes(sdkmessage.ChatGroup).Export()

// SetFriendAddRequestDef 处理账号收到的好友申请。
var SetFriendAddRequestDef, SetFriendAddRequest = sdkaction.Account[SetFriendAddRequestParams, *Receipt](OneBot11).Name("set_friend_add_request").Description("同意或拒绝好友申请").Effect(sdkaction.Write).Permission(permission.Admin).Export()

// SetGroupAddRequestDef 处理加群申请或邀请。
var SetGroupAddRequestDef, SetGroupAddRequest = sdkaction.Account[SetGroupAddRequestParams, *Receipt](OneBot11).Name("set_group_add_request").Description("处理加群申请或邀请").Effect(sdkaction.Write).Permission(permission.Admin).Export()

// GetStrangerInfoDef 查询陌生人资料。
var GetStrangerInfoDef, GetStrangerInfo = sdkaction.Account[GetStrangerInfoParams, User](OneBot11).Name("get_stranger_info").Description("按用户编号查询陌生人资料").Effect(sdkaction.ReadOnly).Export()

// GetFriendListDef 查询当前账号好友列表。
var GetFriendListDef, GetFriendList = sdkaction.Account[GetFriendListParams, []User](OneBot11).Name("get_friend_list").Description("列出机器人账号的好友").Effect(sdkaction.ReadOnly).Permission(permission.Admin).Export()

// GetGroupListDef 查询当前账号的群列表。
var GetGroupListDef, GetGroupList = sdkaction.Account[GetGroupListParams, []Group](OneBot11).Name("get_group_list").Description("列出机器人账号加入的群").Effect(sdkaction.ReadOnly).Permission(permission.Admin).Export()

// SendLikeDef 给指定用户点赞。
var SendLikeDef, SendLike = sdkaction.Account[SendLikeParams, *Receipt](OneBot11).Name("send_like").Description("给指定用户的资料卡点赞").Effect(sdkaction.Write).Export()

// GetGroupFileSystemInfoDef 查询当前群文件数和容量（字节）。
var GetGroupFileSystemInfoDef, GetGroupFileSystemInfo = sdkaction.Chat[GetGroupFileSystemInfoParams, GroupFileSystem](OneBot11).ChatTypes(sdkmessage.ChatGroup).Name("get_group_file_system_info").Description(actionText("get_group_file_system_info.description")).Effect(sdkaction.ReadOnly).Export()

// GetGroupRootFilesDef 列出当前群根目录，结果可能不完整。
var GetGroupRootFilesDef, GetGroupRootFiles = sdkaction.Chat[GetGroupRootFilesParams, GroupFiles](OneBot11).ChatTypes(sdkmessage.ChatGroup).Name("get_group_root_files").Description(actionText("get_group_root_files.description")).Effect(sdkaction.ReadOnly).Export()

// GetGroupFilesByFolderDef 按目录 ID 列出当前群子项，结果可能不完整。
var GetGroupFilesByFolderDef, GetGroupFilesByFolder = sdkaction.Chat[GetGroupFilesByFolderParams, GroupFiles](OneBot11).ChatTypes(sdkmessage.ChatGroup).Name("get_group_files_by_folder").Description(actionText("get_group_files_by_folder.description")).Effect(sdkaction.ReadOnly).Export()

// CreateGroupFileFolderDef 在当前群根目录创建文件夹。
var CreateGroupFileFolderDef, CreateGroupFileFolder = sdkaction.Chat[CreateGroupFileFolderParams, *CreatedGroupFolder](OneBot11).ChatTypes(sdkmessage.ChatGroup).Name("create_group_file_folder").Description(actionText("create_group_file_folder.description")).Effect(sdkaction.Write).Export()

// MoveGroupFileDef 按文件和目录 ID 在当前群内移动文件。
var MoveGroupFileDef, MoveGroupFile = sdkaction.Chat[MoveGroupFileParams, *GroupFileChange](OneBot11).ChatTypes(sdkmessage.ChatGroup).Name("move_group_file").Description(actionText("move_group_file.description")).Effect(sdkaction.Write).Permission(groupManager).Export()

// RenameGroupFileDef 在文件所在目录重命名当前群文件。
var RenameGroupFileDef, RenameGroupFile = sdkaction.Chat[RenameGroupFileParams, *GroupFileChange](OneBot11).ChatTypes(sdkmessage.ChatGroup).Name("rename_group_file").Description(actionText("rename_group_file.description")).Effect(sdkaction.Write).Permission(groupManager).Export()

// DeleteGroupFolderDef 按 ID 删除当前群文件夹，可能连同内容一起删除。
var DeleteGroupFolderDef, DeleteGroupFolder = sdkaction.Chat[DeleteGroupFolderParams, *GroupFileReceipt](OneBot11).ChatTypes(sdkmessage.ChatGroup).Name("delete_group_folder").Description(actionText("delete_group_folder.description")).Effect(sdkaction.Destructive).Export()

// DeleteGroupFileDef 按文件 ID 删除当前群指定目录中已核实的文件。
var DeleteGroupFileDef, DeleteGroupFile = sdkaction.Chat[DeleteGroupFileParams, *DeletedGroupFile](OneBot11).ChatTypes(sdkmessage.ChatGroup).Name("delete_group_file").Description(actionText("delete_group_file.description")).Effect(sdkaction.Destructive).Export()

// GetGroupFileURLDef 获取当前群文件的下载地址。
var GetGroupFileURLDef, GetGroupFileURL = sdkaction.Chat[GetGroupFileURLParams, FileURL](OneBot11).Name("get_group_file_url").Description("获取当前群文件下载地址").Effect(sdkaction.ReadOnly).ChatTypes(sdkmessage.ChatGroup).Export()

// GetPrivateFileURLDef 获取当前私聊文件的下载地址。
var GetPrivateFileURLDef, GetPrivateFileURL = sdkaction.Chat[GetPrivateFileURLParams, FileURL](OneBot11).Name("get_private_file_url").Description("获取当前私聊文件下载地址").Effect(sdkaction.ReadOnly).ChatTypes(sdkmessage.ChatPrivate).Export()
