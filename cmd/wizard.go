package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/user/battergit/pkg/config"
	"github.com/user/battergit/pkg/gitops"
	"github.com/user/battergit/pkg/github"
	"github.com/user/battergit/pkg/ignore"
)

// runWizard 執行互動式導覽流程
func runWizard() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("╔══════════════════════════════════════════════════════════╗")
	fmt.Println("║          🚀 歡迎使用 BatterGit 新手導覽！                ║")
	fmt.Println("╚══════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Step 1: 檢查 Git 設定
	fmt.Println("📋 Step 1: 檢查 Git 使用者設定...")
	userName, userEmail := config.GetGitConfig()

	if userName == "" || userEmail == "" {
		fmt.Println("   ⚠️  尚未設定 Git 使用者資訊")
		fmt.Println()

		if userName == "" {
			fmt.Print("   請輸入使用者名稱: ")
			userName, _ = reader.ReadString('\n')
			userName = strings.TrimSpace(userName)
		}

		if userEmail == "" {
			fmt.Print("   請輸入 Email: ")
			userEmail, _ = reader.ReadString('\n')
			userEmail = strings.TrimSpace(userEmail)
		}

		if err := config.SetGitConfig(userName, userEmail); err != nil {
			fmt.Printf("   ❌ 設定失敗: %v\n", err)
			return
		}
		fmt.Println("   ✅ Git 使用者資訊設定完成！")
	} else {
		fmt.Printf("   ✅ 已設定: %s <%s>\n", userName, userEmail)
	}
	fmt.Println()

	// Step 2: 選擇專案路徑
	fmt.Println("📂 Step 2: 選擇專案路徑...")
	fmt.Print("   請輸入專案路徑 (按 Enter 使用當前目錄): ")
	projectPath, _ := reader.ReadString('\n')
	projectPath = strings.TrimSpace(projectPath)
	if projectPath == "" {
		projectPath = "."
	}

	// 檢查路徑是否存在
	if _, err := os.Stat(projectPath); os.IsNotExist(err) {
		fmt.Printf("   ⚠️  路徑不存在，是否建立？(y/n): ")
		confirm, _ := reader.ReadString('\n')
		if strings.ToLower(strings.TrimSpace(confirm)) == "y" {
			os.MkdirAll(projectPath, 0755)
			fmt.Println("   ✅ 資料夾已建立")
		} else {
			fmt.Println("   ❌ 已取消")
			return
		}
	}
	fmt.Println()

	// Step 3: 初始化 Git
	fmt.Println("🔧 Step 3: 檢查 Git 初始化狀態...")
	isRepo := gitops.IsGitRepo(projectPath)

	if !isRepo {
		fmt.Println("   ⚠️  此資料夾尚未初始化 Git")
		fmt.Print("   是否要初始化？(y/n): ")
		confirm, _ := reader.ReadString('\n')
		if strings.ToLower(strings.TrimSpace(confirm)) == "y" {
			if err := gitops.Init(projectPath); err != nil {
				fmt.Printf("   ❌ 初始化失敗: %v\n", err)
				return
			}
			fmt.Println("   ✅ Git 初始化完成！")
		}
	} else {
		fmt.Println("   ✅ 已是 Git 專案")
	}
	fmt.Println()

	// Step 4: 生成 .gitignore
	fmt.Println("📝 Step 4: 設定 .gitignore...")
	if !ignore.Exists(projectPath) {
		fmt.Println("   可選擇的專案類型:")
		fmt.Println("   1. Python")
		fmt.Println("   2. Node.js")
		fmt.Println("   3. Go")
		fmt.Println("   4. Java")
		fmt.Println("   5. Unity")
		fmt.Println("   6. 通用")
		fmt.Println("   0. 跳過")
		fmt.Print("   請選擇 (0-6): ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		projectTypes := map[string]string{
			"1": "python",
			"2": "node",
			"3": "go",
			"4": "java",
			"5": "unity",
			"6": "general",
		}

		if projectType, ok := projectTypes[choice]; ok {
			if err := ignore.Generate(projectPath, projectType); err != nil {
				fmt.Printf("   ❌ 生成失敗: %v\n", err)
			} else {
				fmt.Println("   ✅ .gitignore 已生成！")
			}
		} else if choice != "0" {
			fmt.Println("   ⚠️  無效選擇，已跳過")
		}
	} else {
		fmt.Println("   ✅ .gitignore 已存在")
	}
	fmt.Println()

	// Step 5: 連結 GitHub
	fmt.Println("🔗 Step 5: 連結 GitHub 遠端...")
	hasRemote := gitops.HasRemote(projectPath)

	if !hasRemote {
		fmt.Print("   是否要連結 GitHub？(y/n): ")
		confirm, _ := reader.ReadString('\n')
		if strings.ToLower(strings.TrimSpace(confirm)) == "y" {
			fmt.Print("   請輸入 GitHub Personal Access Token: ")
			token, _ := reader.ReadString('\n')
			token = strings.TrimSpace(token)

			fmt.Print("   請輸入要建立的 Repo 名稱: ")
			repoName, _ := reader.ReadString('\n')
			repoName = strings.TrimSpace(repoName)

			fmt.Print("   是否設為私有 Repo？(y/n): ")
			privateConfirm, _ := reader.ReadString('\n')
			isPrivate := strings.ToLower(strings.TrimSpace(privateConfirm)) == "y"

			repoURL, err := github.CreateRepo(token, repoName, isPrivate)
			if err != nil {
				fmt.Printf("   ❌ 建立失敗: %v\n", err)
			} else {
				if err := gitops.AddRemote(projectPath, repoURL); err != nil {
					fmt.Printf("   ❌ 設定 remote 失敗: %v\n", err)
				} else {
					fmt.Printf("   ✅ 已連結: %s\n", repoURL)
				}
			}
		}
	} else {
		remoteURL := gitops.GetRemoteURL(projectPath)
		fmt.Printf("   ✅ 已連結: %s\n", remoteURL)
	}
	fmt.Println()

	// Step 6: 一鍵推送
	fmt.Println("🚀 Step 6: 準備推送...")
	status := gitops.GetStatus(projectPath)
	if status.HasChanges {
		fmt.Printf("   📊 %d 個檔案有變更\n", status.ChangedFiles)
		fmt.Print("   是否要一鍵 Commit + Push？(y/n): ")
		confirm, _ := reader.ReadString('\n')
		if strings.ToLower(strings.TrimSpace(confirm)) == "y" {
			fmt.Print("   請輸入 Commit 訊息 (按 Enter 使用預設): ")
			message, _ := reader.ReadString('\n')
			message = strings.TrimSpace(message)
			if message == "" {
				message = "Update via BatterGit"
			}

			if err := gitops.CommitAndPush(projectPath, message); err != nil {
				fmt.Printf("   ❌ 推送失敗: %v\n", err)
			} else {
				fmt.Println("   ✅ 推送成功！")
			}
		}
	} else {
		fmt.Println("   ✅ 沒有需要提交的變更")
	}
	fmt.Println()

	// 完成
	fmt.Println("╔══════════════════════════════════════════════════════════╗")
	fmt.Println("║          🎉 設定完成！開始享受 Git 吧！                  ║")
	fmt.Println("╚══════════════════════════════════════════════════════════╝")
}
