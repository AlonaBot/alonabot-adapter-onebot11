// alonabot-adapter-onebot11 命令运行官方 OneBot 11 Adapter。
package main

import (
	"log/slog"
	"os"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/alonabot-adapter-onebot11"
)

// main 启动 SDK Adapter 运行时，并在运行失败时返回非零退出码。
func main() {
	if err := sdk.RunAdapter(onebot11.New()); err != nil {
		slog.Error("onebot adapter stopped with an error", "error", err)
		os.Exit(1)
	}
}
