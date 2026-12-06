// Package onebot11 提供官方平台适配器的公开构造入口。
package onebot11

import (
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	implementation "github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11"
)

// AdapterID 标识平台名称。
const AdapterID = implementation.AdapterID

// Instance 暴露 OneBot 11 账号的生命周期、标准发送与平台操作方法。
type Instance = implementation.Instance

// component 保持入口包身份，业务实现由内部适配器持有。
type component struct{ *implementation.Adapter }

var _ adapter.HTTPRegistrar = (*component)(nil)

// New 创建供 SDK 运行时和泛型规则构造器使用的独立适配器。
func New() adapter.Adapter[*Instance] { return &component{implementation.New()} }

//go:generate go run ./internal/schema
