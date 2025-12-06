package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/battergit/pkg/gitops"
)

var pushCmd = &cobra.Command{
	Use:   "push",
	Short: "一鍵 Commit + Push",
	Long:  `自動 stage 所有變更、commit 並 push 到遠端。`,
	Run: func(cmd *cobra.Command, args []string) {
		path, _ := cmd.Flags().GetString("path")
		message, _ := cmd.Flags().GetString("message")

		// 檢查是否是 Git 專案
		if !gitops.IsGitRepo(path) {
			fmt.Println("❌ 此資料夾不是 Git 專案")
			fmt.Println("   請先執行: battergit init")
			return
		}

		// 檢查是否有遠端
		if !gitops.HasRemote(path) {
			fmt.Println("❌ 尚未設定遠端 repository")
			fmt.Println("   請先執行: battergit remote")
			return
		}

		// 檢查變更狀態
		status := gitops.GetStatus(path)
		if !status.HasChanges {
			fmt.Println("✅ 沒有需要提交的變更")
			return
		}

		fmt.Printf("📊 偵測到 %d 個檔案有變更\n", status.ChangedFiles)

		// 執行 commit + push
		if message == "" {
			message = "Update via BatterGit"
		}

		fmt.Printf("🚀 正在推送... (訊息: %s)\n", message)
		if err := gitops.CommitAndPush(path, message); err != nil {
			fmt.Printf("❌ 推送失敗: %v\n", err)
			return
		}

		fmt.Println("✅ 推送成功！")
	},
}

func init() {
	rootCmd.AddCommand(pushCmd)
	pushCmd.Flags().StringP("path", "p", ".", "專案路徑")
	pushCmd.Flags().StringP("message", "m", "", "Commit 訊息")
}
