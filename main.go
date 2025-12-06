package main

import (
	"os"

	"github.com/user/battergit/cmd"
	"github.com/user/battergit/gui"
	"github.com/user/battergit/pkg/logger"
)

func main() {
	// 初始化日誌系統
	logger.Init()
	defer logger.Close()

	// 檢查是否有 --cli 參數
	for _, arg := range os.Args[1:] {
		if arg == "--cli" || arg == "-cli" {
			cmd.Execute()
			return
		}
	}

	// 預設直接啟動 GUI
	app := gui.NewApp()
	app.Run()
}
