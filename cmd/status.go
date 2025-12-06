package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/battergit/pkg/gitops"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "檢查專案狀態與同步建議",
	Long:  `顯示目前專案的 Git 狀態，包含變更檔案數、分支資訊與同步建議。`,
	Run: func(cmd *cobra.Command, args []string) {
		path, _ := cmd.Flags().GetString("path")

		// 檢查是否是 Git 專案
		if !gitops.IsGitRepo(path) {
			fmt.Println("❌ 此資料夾不是 Git 專案")
			return
		}

		fmt.Println("📊 專案狀態")
		fmt.Println("════════════════════════════════════════")

		// 取得狀態
		status := gitops.GetStatus(path)

		// 分支資訊
		fmt.Printf("🌿 目前分支: %s\n", status.Branch)

		// 遠端資訊
		if gitops.HasRemote(path) {
			remoteURL := gitops.GetRemoteURL(path)
			fmt.Printf("🔗 遠端: %s\n", remoteURL)
		} else {
			fmt.Println("🔗 遠端: 尚未設定")
		}

		fmt.Println()

		// 變更狀態
		if status.HasChanges {
			fmt.Printf("📝 變更檔案: %d 個\n", status.ChangedFiles)
			fmt.Println("   💡 建議: 執行 `battergit push` 推送變更")
		} else {
			fmt.Println("📝 變更檔案: 無")
		}

		// 同步狀態
		fmt.Println()
		if status.Ahead > 0 {
			fmt.Printf("⬆️  領先遠端: %d 個 commit\n", status.Ahead)
			fmt.Println("   💡 建議: 執行 `battergit push` 推送到遠端")
		}
		if status.Behind > 0 {
			fmt.Printf("⬇️  落後遠端: %d 個 commit\n", status.Behind)
			fmt.Println("   💡 建議: 執行 `battergit sync` 同步遠端變更")
		}
		if status.Ahead == 0 && status.Behind == 0 && !status.HasChanges {
			fmt.Println("✅ 已與遠端同步，沒有待處理的變更")
		}

		fmt.Println("════════════════════════════════════════")
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
	statusCmd.Flags().StringP("path", "p", ".", "專案路徑")
}
