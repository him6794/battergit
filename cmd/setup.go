package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/battergit/pkg/config"
)

var setupCmd = &cobra.Command{
	Use:   "setup",
	Short: "設定 Git 使用者資訊",
	Long:  `設定 Git 的 user.name 和 user.email，這是使用 Git 的第一步。`,
	Run: func(cmd *cobra.Command, args []string) {
		name, _ := cmd.Flags().GetString("name")
		email, _ := cmd.Flags().GetString("email")

		// 檢查現有設定
		currentName, currentEmail := config.GetGitConfig()
		if currentName != "" && currentEmail != "" && name == "" && email == "" {
			fmt.Printf("✅ Git 已設定:\n")
			fmt.Printf("   使用者名稱: %s\n", currentName)
			fmt.Printf("   Email: %s\n", currentEmail)
			return
		}

		// 設定新值
		if name != "" || email != "" {
			if name == "" {
				name = currentName
			}
			if email == "" {
				email = currentEmail
			}

			if err := config.SetGitConfig(name, email); err != nil {
				fmt.Printf("❌ 設定失敗: %v\n", err)
				return
			}
			fmt.Println("✅ Git 使用者資訊已更新！")
			fmt.Printf("   使用者名稱: %s\n", name)
			fmt.Printf("   Email: %s\n", email)
		} else {
			fmt.Println("⚠️  請提供 --name 和 --email 參數")
			fmt.Println("   範例: battergit setup --name \"Your Name\" --email \"you@example.com\"")
		}
	},
}

func init() {
	rootCmd.AddCommand(setupCmd)
	setupCmd.Flags().StringP("name", "n", "", "使用者名稱")
	setupCmd.Flags().StringP("email", "e", "", "Email")
}
