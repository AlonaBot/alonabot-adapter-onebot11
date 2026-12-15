package getprivatefileurl

import (
	"github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/alonabot-adapter-onebot11/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/actions/binding"
)

// Bind 注册 get_private_file_url 的会话作用域、参数与返回类型。
func Bind[I adapter.Instance](runtime binding.Runtime[I]) adapter.ActionBinding[I] {
	return binding.Bind[client.GetPrivateFileURLParams, map[string]any](runtime, "get_private_file_url", action.ScopeChat, binding.PrivateFile)
}
