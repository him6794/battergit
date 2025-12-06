package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/battergit/pkg/gitops"
	"github.com/user/battergit/pkg/ignore"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "初始化 Git 專案",
	Long:  `在指定路徑初始化 Git 專案，並可選擇自動生成 .gitignore。`,
	Run: func(cmd *cobra.Command, args []string) {
		path, _ := cmd.Flags().GetString("path")
		projectType, _ := cmd.Flags().GetString("type")

		// 檢查是否已經是 Git 專案
		if gitops.IsGitRepo(path) {
			fmt.Printf("⚠️  %s 已經是 Git 專案\n", path)
			return
		}

		// 初始化
		fmt.Printf("🔧 正在初始化 Git 專案: %s\n", path)
		if err := gitops.Init(path); err != nil {
			fmt.Printf("❌ 初始化失敗: %v\n", err)
			return
		}
		fmt.Println("✅ Git 初始化完成！")

		// 生成 .gitignore
		if projectType != "" {
			fmt.Printf("📝 正在生成 .gitignore (%s)...\n", projectType)
			if err := ignore.Generate(path, projectType); err != nil {
				fmt.Printf("⚠️  生成 .gitignore 失敗: %v\n", err)
			} else {
				fmt.Println("✅ .gitignore 已生成！")
			}
		}
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
	initCmd.Flags().StringP("path", "p", ".", "專案路徑")
	initCmd.Flags().StringP("type", "t", "", "專案類型 (python/node/go/java/unity/general)")
}
