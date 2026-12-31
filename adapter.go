// Package onebot11 提供 OneBot 11 适配器的公开入口，实例由 internal/instance 管理。
package onebot11

import (
	"embed"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/component"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/instance"
)

// AdapterID 标识平台名称。
const AdapterID = instance.AdapterID

// Instance 暴露 OneBot 11 账号的生命周期、标准发送与平台操作方法。
type Instance = instance.Instance

//go:embed plugin.yaml adapter_config_schema.json i18n assets skills
var projectFiles embed.FS

// oneBotComponent 保持入口包身份，业务实现由内部适配器持有。
type oneBotComponent struct{ *instance.Adapter }

var _ adapter.HTTPRegistrar = (*oneBotComponent)(nil)

// New 创建供 SDK 运行时和泛型规则构造器使用的独立适配器。
func New() adapter.Adapter[*Instance] {
	return &oneBotComponent{instance.New(component.FromFS(projectFiles))}
}
