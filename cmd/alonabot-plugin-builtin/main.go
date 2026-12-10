// alonabot-plugin-builtin 命令运行官方内置插件。
package main

import (
	"log/slog"
	"os"

	"github.com/AlonaBot/AlonaBot/embedded"
	"github.com/AlonaBot/alonabot-plugin-builtin"
)

// main 装配内置插件并启动交互运行，失败时记录原因并退出。
func main() {
	if err := embedded.New().Plugin(builtin.New()).Console().Run(); err != nil {
		slog.Error("Builtin plugin stopped", "error", err)
		os.Exit(1)
	}
}
