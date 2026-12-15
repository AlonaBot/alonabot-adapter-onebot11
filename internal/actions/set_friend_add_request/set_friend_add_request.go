package setfriendaddrequest

import (
	"github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/binding"
)

// Bind 注册 set_friend_add_request 的账号作用域、参数与返回类型。
func Bind[I adapter.Instance](runtime binding.Runtime[I]) adapter.ActionBinding[I] {
	return binding.Bind[client.SetFriendAddRequestParams, map[string]any](runtime, "set_friend_add_request", action.ScopeAccount, binding.Account)
}
