package cmd

import (
	"github.com/spf13/cobra"
	"github.com/user/battergit/gui"
)

var guiCmd = &cobra.Command{
	Use:   "gui",
	Short: "啟動圖形化介面",
	Long:  `啟動 BatterGit 的桌面圖形化介面，提供更友善的操作體驗。`,
	Run: func(cmd *cobra.Command, args []string) {
		app := gui.NewApp()
		app.Run()
	},
}

func init() {
	rootCmd.AddCommand(guiCmd)
}
