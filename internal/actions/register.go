// Package actions 集中注册 OneBot 11 公开的类型化动作。
package actions

import (
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/binding"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/forwardmessage"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/friendlist"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/friendrequest"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/groupadmin"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/groupfileurl"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/groupinfo"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/groupleave"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/grouplist"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/groupmute"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/groupname"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/grouprequest"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/like"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/membercard"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/memberinfo"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/memberkick"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/memberlist"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/membermute"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/membertitle"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/messageinfo"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/poke"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/privatefileurl"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/reaction"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/strangerinfo"
)

// Register 按声明顺序返回各动作绑定；实例连接由调用方提供。
func Register[I adapter.Instance](runtime binding.Runtime[I]) []adapter.ActionBinding[I] {
	return []adapter.ActionBinding[I]{
		reaction.Bind(runtime),
		groupfileurl.Bind(runtime),
		privatefileurl.Bind(runtime),
		membermute.Bind(runtime),
		groupmute.Bind(runtime),
		memberkick.Bind(runtime),
		membercard.Bind(runtime),
		membertitle.Bind(runtime),
		groupadmin.Bind(runtime),
		groupname.Bind(runtime),
		groupleave.Bind(runtime),
		groupinfo.Bind(runtime),
		memberinfo.Bind(runtime),
		memberlist.Bind(runtime),
		messageinfo.Bind(runtime),
		forwardmessage.Bind(runtime),
		poke.Bind(runtime),
		friendrequest.Bind(runtime),
		grouprequest.Bind(runtime),
		strangerinfo.Bind(runtime),
		friendlist.Bind(runtime),
		grouplist.Bind(runtime),
		like.Bind(runtime),
	}
}
