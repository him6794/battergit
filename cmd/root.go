package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/battergit/gui"
)

// cliMode 標記是否使用命令列模式
var cliMode bool

var rootCmd = &cobra.Command{
	Use:   "battergit",
	Short: "BatterGit - Git 新手的智慧上手工具",
	Long: `BatterGit 是一款專為 Git 新手設計的自動化入門工具。
讓你從安裝 Git 到第一次 Push 只需按幾個按鈕，
不再害怕 CLI、不再 google「git push 錯誤怎麼辦」。

功能包含：
  - 自動偵測並設定 Git 使用者資訊
  - 一鍵初始化專案
  - 智能生成 .gitignore
  - 一鍵建立 GitHub 遠端並推送
  - 同步狀態檢測與建議`,
	Run: func(cmd *cobra.Command, args []string) {
		if cliMode {
			// CLI 模式：執行互動式導覽
			runWizard()
		} else {
			// 預設啟動 GUI
			app := gui.NewApp()
			app.Run()
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// 全域 flags
	rootCmd.PersistentFlags().StringP("path", "p", ".", "專案路徑")
	rootCmd.Flags().BoolVar(&cliMode, "cli", false, "使用命令列模式")
}
