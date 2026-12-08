// alonabot-adapter-onebot11 命令运行官方 OneBot 11 Adapter。
package main

import (
	"log/slog"
	"os"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/alonabot-adapter-onebot11"
)

// main 从当前工作目录读取 bot.json，启动失败或运行出错时返回非零退出码。
func main() {
	if err := adapter.NewBot(onebot11.New()).Run(); err != nil {
		slog.Error("onebot adapter stopped with an error", "error", err)
		os.Exit(1)
	}
}
