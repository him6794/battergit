package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/battergit/pkg/gitops"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "同步遠端變更",
	Long:  `從遠端拉取最新變更並合併到本地分支。`,
	Run: func(cmd *cobra.Command, args []string) {
		path, _ := cmd.Flags().GetString("path")

		// 檢查是否是 Git 專案
		if !gitops.IsGitRepo(path) {
			fmt.Println("❌ 此資料夾不是 Git 專案")
			return
		}

		// 檢查是否有遠端
		if !gitops.HasRemote(path) {
			fmt.Println("❌ 尚未設定遠端 repository")
			return
		}

		// 檢查同步狀態
		status := gitops.GetStatus(path)
		if status.Behind == 0 {
			fmt.Println("✅ 已是最新，不需要同步")
			return
		}

		fmt.Printf("⬇️  落後遠端 %d 個 commit，正在同步...\n", status.Behind)

		if err := gitops.Pull(path); err != nil {
			fmt.Printf("❌ 同步失敗: %v\n", err)
			fmt.Println("   💡 可能有衝突，請手動解決後再試")
			return
		}

		fmt.Println("✅ 同步完成！")
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
	syncCmd.Flags().StringP("path", "p", ".", "專案路徑")
}
