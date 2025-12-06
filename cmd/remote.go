package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/battergit/pkg/gitops"
	"github.com/user/battergit/pkg/github"
)

var remoteCmd = &cobra.Command{
	Use:   "remote",
	Short: "設定或建立 GitHub 遠端",
	Long:  `連結現有 GitHub repository 或建立新的 repository。`,
	Run: func(cmd *cobra.Command, args []string) {
		path, _ := cmd.Flags().GetString("path")
		token, _ := cmd.Flags().GetString("token")
		repoName, _ := cmd.Flags().GetString("repo")
		url, _ := cmd.Flags().GetString("url")
		private, _ := cmd.Flags().GetBool("private")

		// 檢查是否是 Git 專案
		if !gitops.IsGitRepo(path) {
			fmt.Println("❌ 此資料夾不是 Git 專案")
			fmt.Println("   請先執行: battergit init")
			return
		}

		// 檢查是否已有遠端
		if gitops.HasRemote(path) {
			remoteURL := gitops.GetRemoteURL(path)
			fmt.Printf("⚠️  已設定遠端: %s\n", remoteURL)
			fmt.Println("   如需更改，請先手動移除現有 remote")
			return
		}

		// 方式 1: 直接設定 URL
		if url != "" {
			fmt.Printf("🔗 正在連結遠端: %s\n", url)
			if err := gitops.AddRemote(path, url); err != nil {
				fmt.Printf("❌ 設定失敗: %v\n", err)
				return
			}
			fmt.Println("✅ 遠端設定完成！")
			return
		}

		// 方式 2: 建立新 GitHub repo
		if token != "" && repoName != "" {
			fmt.Printf("🔧 正在建立 GitHub repository: %s\n", repoName)

			repoURL, err := github.CreateRepo(token, repoName, private)
			if err != nil {
				fmt.Printf("❌ 建立失敗: %v\n", err)
				return
			}

			fmt.Printf("✅ Repository 建立成功: %s\n", repoURL)

			if err := gitops.AddRemote(path, repoURL); err != nil {
				fmt.Printf("❌ 設定 remote 失敗: %v\n", err)
				return
			}

			fmt.Println("✅ 遠端設定完成！")
			return
		}

		// 缺少參數
		fmt.Println("⚠️  請提供以下其中一種方式:")
		fmt.Println()
		fmt.Println("   方式 1 - 連結現有 repo:")
		fmt.Println("   battergit remote --url https://github.com/user/repo.git")
		fmt.Println()
		fmt.Println("   方式 2 - 建立新 repo:")
		fmt.Println("   battergit remote --token YOUR_TOKEN --repo my-project")
		fmt.Println("   battergit remote --token YOUR_TOKEN --repo my-project --private")
	},
}

func init() {
	rootCmd.AddCommand(remoteCmd)
	remoteCmd.Flags().StringP("path", "p", ".", "專案路徑")
	remoteCmd.Flags().StringP("token", "t", "", "GitHub Personal Access Token")
	remoteCmd.Flags().StringP("repo", "r", "", "要建立的 Repository 名稱")
	remoteCmd.Flags().StringP("url", "u", "", "現有 Repository URL")
	remoteCmd.Flags().BoolP("private", "", false, "是否設為私有 Repository")
}
