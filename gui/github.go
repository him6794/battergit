package gui

import (
	"net/url"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/user/battergit/pkg/github"
	"github.com/user/battergit/pkg/gitops"
	"github.com/user/battergit/pkg/storage"
)

// showGitHub 顯示 GitHub 連結畫面
func (a *App) showGitHub() {
	title := widget.NewLabelWithStyle("GitHub", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	desc := widget.NewLabel("連結現有 Repository 或建立新的")
	desc.Wrapping = fyne.TextWrapWord

	// 檢查是否已初始化 Git
	if !gitops.IsGitRepo(currentProjectPath) {
		a.setContent(container.NewPadded(container.NewVBox(
			title,
			widget.NewSeparator(),
			widget.NewLabel("不是 Git 專案"),
			widget.NewButton("前往專案管理", func() { a.showProject() }),
		)))
		return
	}

	// 檢查目前遠端狀態
	hasRemote := gitops.HasRemote(currentProjectPath)
	var remoteStatusLabel *widget.Label
	if hasRemote {
		remoteURL := gitops.GetRemoteURL(currentProjectPath)
		remoteStatusLabel = widget.NewLabel("[OK] " + remoteURL)
	} else {
		remoteStatusLabel = widget.NewLabel("[--] 未設定遠端")
	}

	// Token 輸入 - 載入已儲存的 Token
	tokenEntry := widget.NewPasswordEntry()
	tokenEntry.SetPlaceHolder("ghp_xxxxxxxxxxxxxxxx")
	savedToken := storage.GetGitHubToken()
	if savedToken != "" {
		tokenEntry.SetText(savedToken)
	}
	
	// 已登入狀態顯示
	var loginStatusLabel *widget.Label
	savedUsername := storage.GetGitHubUsername()
	if savedUsername != "" && savedToken != "" {
		loginStatusLabel = widget.NewLabel("[OK] " + savedUsername)
	} else {
		loginStatusLabel = widget.NewLabel("[--] 未登入")
	}

	// 驗證並儲存 Token 按鈕
	verifyTokenBtn := widget.NewButton("驗證 Token", func() {
		token := tokenEntry.Text
		if token == "" {
			dialog.ShowInformation("錯誤", "請輸入 Token", a.mainWindow)
			return
		}
		
		// 驗證 Token
		username, err := github.GetUser(token)
		if err != nil {
			dialog.ShowInformation("錯誤", "Token 無效："+err.Error(), a.mainWindow)
			return
		}
		
		// 儲存 Token 和使用者名稱
		storage.SetGitHubCredentials(token, username)
		gitops.SetGitHubToken(token)
		
		dialog.ShowInformation("成功", "已登入: "+username, a.mainWindow)
		a.showGitHub() // 重新整理
	})

	// 登出按鈕
	logoutBtn := widget.NewButton("登出", func() {
		dialog.ShowConfirm("確認登出", "清除儲存的 Token？", func(confirm bool) {
			if confirm {
				storage.ClearGitHubCredentials()
				tokenEntry.SetText("")
				dialog.ShowInformation("已登出", "Token 已清除", a.mainWindow)
				a.showGitHub()
			}
		}, a.mainWindow)
	})
	if savedToken == "" {
		logoutBtn.Disable()
	}

	// 開啟 GitHub 建立 Token 頁面的按鈕
	openTokenPageBtn := widget.NewButton("前往 GitHub 建立 Token", func() {
		// 打開 GitHub Token 建立頁面，預設勾選 repo 權限
		tokenURL := "https://github.com/settings/tokens/new?scopes=repo&description=BatterGit"
		parsedURL, _ := url.Parse(tokenURL)
		_ = a.fyneApp.OpenURL(parsedURL)
	})

	tokenHelp := widget.NewLabel("建立後複製貼到下方")

	// 方式一：直接輸入 URL
	urlEntry := widget.NewEntry()
	urlEntry.SetPlaceHolder("https://github.com/user/repo.git")

	connectURLBtn := widget.NewButton("連結", func() {
		url := urlEntry.Text
		token := tokenEntry.Text
		
		if url == "" {
			dialog.ShowInformation("錯誤", "請輸入 Repository URL", a.mainWindow)
			return
		}

		// 再次檢查是否是 Git repo
		if !gitops.IsGitRepo(currentProjectPath) {
			dialog.ShowInformation("錯誤", "請先到「專案管理」初始化 Git", a.mainWindow)
			return
		}

		var err error
		if token != "" {
			// 有 token 就用帶認證的方式
			err = gitops.AddRemoteWithToken(currentProjectPath, url, token)
		} else {
			// 沒 token 就用普通方式（適用於 SSH 或已設定 credential helper）
			err = gitops.SetRemote(currentProjectPath, url)
		}
		
		if err != nil {
			dialog.ShowInformation("錯誤", "設定遠端失敗："+err.Error(), a.mainWindow)
			return
		}

		dialog.ShowInformation("成功", "遠端設定完成", a.mainWindow)
		a.showGitHub()
	})

	// 方式二：建立新 Repo
	repoNameEntry := widget.NewEntry()
	repoNameEntry.SetPlaceHolder("my-project")

	privateCheck := widget.NewCheck("私有倉庫", nil)

	createRepoBtn := widget.NewButton("建立新倉庫", func() {
		token := tokenEntry.Text
		repoName := repoNameEntry.Text

		if token == "" || repoName == "" {
			dialog.ShowInformation("錯誤", "請填寫 Token 和倉庫名稱", a.mainWindow)
			return
		}

		// 再次檢查是否是 Git repo
		if !gitops.IsGitRepo(currentProjectPath) {
			dialog.ShowInformation("錯誤", "請先到「專案管理」初始化 Git", a.mainWindow)
			return
		}

		a.createAndLinkRepo(token, repoName, privateCheck.Checked, remoteStatusLabel)
	})
	createRepoBtn.Importance = widget.HighImportance

	// 下一步
	nextBtn := widget.NewButton("下一步: 推送", func() {
		if !gitops.HasRemote(currentProjectPath) {
			dialog.ShowConfirm("提醒", "尚未連結遠端，確定要跳過嗎？", func(confirm bool) {
				if confirm {
					a.showPush()
				}
			}, a.mainWindow)
			return
		}
		a.showPush()
	})

	// 如果已連結，顯示快捷按鈕和更新 Token 功能
	var quickAction fyne.CanvasObject
	if hasRemote {
		updateTokenBtn := widget.NewButton("更新 Token", func() {
			token := tokenEntry.Text
			if token == "" {
				dialog.ShowInformation("錯誤", "請輸入 Token", a.mainWindow)
				return
			}
			
			err := gitops.UpdateRemoteToken(currentProjectPath, token)
			if err != nil {
				dialog.ShowInformation("錯誤", err.Error(), a.mainWindow)
				return
			}
			
			dialog.ShowInformation("成功", "Token 已更新", a.mainWindow)
			a.showGitHub()
		})
		
		quickAction = container.NewVBox(
			container.NewHBox(
				widget.NewButton("推送", func() { a.showPush() }),
				widget.NewButton("狀態", func() { a.showStatus() }),
			),
			updateTokenBtn,
		)
	} else {
		quickAction = widget.NewLabel("")
	}

	content := container.NewVBox(
		title,
		desc,
		widget.NewSeparator(),
		container.NewHBox(remoteStatusLabel, a.helpButton("remote")),
		quickAction,
		widget.NewSeparator(),

		// GitHub 登入狀態
		widget.NewLabelWithStyle("GitHub 帳戶", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		loginStatusLabel,
		openTokenPageBtn,
		tokenHelp,
		tokenEntry,
		container.NewHBox(verifyTokenBtn, logoutBtn),
		widget.NewSeparator(),

		// 方式一
		container.NewHBox(
			widget.NewLabelWithStyle("連結現有 Repository", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			a.helpButton("remote"),
		),
		urlEntry,
		connectURLBtn,
		widget.NewSeparator(),

		// 方式二
		widget.NewLabelWithStyle("建立新 Repository", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		repoNameEntry,
		privateCheck,
		createRepoBtn,
		widget.NewSeparator(),

		nextBtn,
	)

	a.setContent(container.NewScroll(container.NewPadded(content)))
}

// createAndLinkRepo 建立並連結 Repository
func (a *App) createAndLinkRepo(token, repoName string, isPrivate bool, statusLabel *widget.Label) {
	// 再次檢查
	if !gitops.IsGitRepo(currentProjectPath) {
		dialog.ShowInformation("錯誤", "請先初始化 Git", a.mainWindow)
		return
	}

	// 顯示進度
	progress := dialog.NewCustomWithoutButtons("處理中...",
		widget.NewProgressBarInfinite(), a.mainWindow)
	progress.Show()

	// 建立 Repo
	repoURL, err := github.CreateRepo(token, repoName, isPrivate)
	
	if err != nil {
		progress.Hide()
		errStr := err.Error()
		
		// 如果是名稱已存在，提供使用現有 repo 的選項
		if strings.Contains(errStr, "已存在") {
			dialog.ShowConfirm("倉庫已存在", 
				"「"+repoName+"」已存在於你的 GitHub 帳號。\n\n要連結到這個現有的倉庫嗎？",
				func(confirm bool) {
					if confirm {
						a.linkExistingRepo(token, repoName)
					}
				}, a.mainWindow)
			return
		}
		
		dialog.ShowInformation("錯誤", errStr, a.mainWindow)
		return
	}

	// 使用帶 token 的 URL 設定遠端（這樣 push 時不用再輸入密碼）
	err = gitops.AddRemoteWithToken(currentProjectPath, repoURL, token)
	progress.Hide()

	if err != nil {
		dialog.ShowInformation("錯誤", "設定遠端失敗："+err.Error(), a.mainWindow)
		return
	}

	dialog.ShowInformation("成功", "倉庫建立並連結完成！\n\n"+repoURL, a.mainWindow)
	a.showGitHub() // 重新整理
}

// linkExistingRepo 連結到現有的 Repository
func (a *App) linkExistingRepo(token, repoName string) {
	progress := dialog.NewCustomWithoutButtons("處理中...",
		widget.NewProgressBarInfinite(), a.mainWindow)
	progress.Show()

	// 取得現有 repo 的 URL
	repoURL, err := github.GetRepoURL(token, repoName)
	if err != nil {
		progress.Hide()
		dialog.ShowInformation("錯誤", err.Error(), a.mainWindow)
		return
	}

	// 使用帶 token 的 URL 設定遠端
	err = gitops.AddRemoteWithToken(currentProjectPath, repoURL, token)
	progress.Hide()

	if err != nil {
		dialog.ShowInformation("錯誤", err.Error(), a.mainWindow)
		return
	}

	dialog.ShowInformation("成功", "已連結", a.mainWindow)
	a.showGitHub()
}
