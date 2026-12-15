// Package actions 集中注册 OneBot 11 公开的类型化动作。
package actions

import (
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/add_reaction"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/binding"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/get_forward_msg"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/get_friend_list"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/get_group_file_url"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/get_group_info"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/get_group_list"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/get_group_member_info"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/get_group_member_list"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/get_msg"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/get_private_file_url"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/get_stranger_info"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/poke"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/send_like"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/set_friend_add_request"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/set_group_add_request"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/set_group_admin"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/set_group_ban"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/set_group_card"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/set_group_kick"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/set_group_leave"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/set_group_name"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/set_group_special_title"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/set_group_whole_ban"
)

// Register 按声明顺序返回各动作绑定；实例连接由调用方提供。
func Register[I adapter.Instance](runtime binding.Runtime[I]) []adapter.ActionBinding[I] {
	return []adapter.ActionBinding[I]{
		addreaction.Bind(runtime),
		getgroupfileurl.Bind(runtime),
		getprivatefileurl.Bind(runtime),
		setgroupban.Bind(runtime),
		setgroupwholeban.Bind(runtime),
		setgroupkick.Bind(runtime),
		setgroupcard.Bind(runtime),
		setgroupspecialtitle.Bind(runtime),
		setgroupadmin.Bind(runtime),
		setgroupname.Bind(runtime),
		setgroupleave.Bind(runtime),
		getgroupinfo.Bind(runtime),
		getgroupmemberinfo.Bind(runtime),
		getgroupmemberlist.Bind(runtime),
		getmsg.Bind(runtime),
		getforwardmsg.Bind(runtime),
		poke.Bind(runtime),
		setfriendaddrequest.Bind(runtime),
		setgroupaddrequest.Bind(runtime),
		getstrangerinfo.Bind(runtime),
		getfriendlist.Bind(runtime),
		getgrouplist.Bind(runtime),
		sendlike.Bind(runtime),
	}
}
