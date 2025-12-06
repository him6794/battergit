package gui

import (
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/user/battergit/pkg/checker"
	"github.com/user/battergit/pkg/config"
	"github.com/user/battergit/pkg/gitops"
	"github.com/user/battergit/pkg/logger"
	"github.com/user/battergit/pkg/storage"
)

// 專有名詞說明對照表
var helpTexts = map[string]string{
	"staged":     "Staged (暫存區)\n\n已加入暫存區的檔案，準備好被 commit。\n相當於 git add 後的狀態。",
	"unstaged":   "Changes (變更)\n\n已追蹤但尚未暫存的修改。\n需要 Stage 後才能 commit。",
	"untracked":  "Untracked (未追蹤)\n\n新檔案，Git 尚未追蹤。\n需要 Track 才能納入版本控制。",
	"commit":     "Commit (提交)\n\n將暫存區的變更存成一個版本紀錄。\n每個 commit 都有唯一的 hash ID。",
	"push":       "Push (推送)\n\n將本地的 commits 上傳到遠端 (如 GitHub)。\n讓其他人可以看到你的變更。",
	"pull":       "Pull (拉取)\n\n從遠端下載最新的變更到本地。\n保持與團隊同步。",
	"branch":     "Branch (分支)\n\n獨立的開發線，不影響主線。\n適合開發新功能或修 bug。",
	"merge":      "Merge (合併)\n\n將一個分支的變更合併到另一個分支。",
	"remote":     "Remote (遠端)\n\n遠端的 Git 伺服器，如 GitHub。\n用來備份和協作。",
	"diff":       "Diff (差異)\n\n顯示檔案修改前後的差異。\n+ 表示新增，- 表示刪除。",
	"stage":      "Stage (暫存)\n\n將檔案加入暫存區。\n相當於 git add 指令。",
	"discard":    "Discard (放棄)\n\n放棄檔案的變更，還原到上次 commit 的狀態。\n⚠️ 此操作無法復原！",
	"gitignore":  ".gitignore\n\n指定哪些檔案不要被 Git 追蹤。\n例如：node_modules、.env 等。",
	"init":       "Git Init (初始化)\n\n在資料夾建立 Git 版本控制。\n會產生隱藏的 .git 資料夾。",
	"clone":      "Clone (複製)\n\n從遠端複製整個專案到本地。",
	"fetch":      "Fetch (取得)\n\n從遠端取得最新資訊，但不合併。",
	"stash":      "Stash (暫存)\n\n暫時保存目前的變更，清空工作區。\n之後可以取回。",
	"revert":     "Revert (還原)\n\n建立一個新 commit 來撤銷指定 commit 的變更。",
	"reset":      "Reset (重設)\n\n將 HEAD 移到指定的 commit。\n可能會遺失變更，請小心使用。",
	"head":       "HEAD\n\n目前所在的 commit 位置。\n通常指向最新的 commit。",
	"upstream":   "Upstream (上游)\n\n遠端追蹤的分支。\n用來追蹤本地分支對應的遠端分支。",
	"ahead":      "Ahead (領先)\n\n本地有 N 個 commit 還沒推送到遠端。",
	"behind":     "Behind (落後)\n\n遠端有 N 個 commit 還沒拉取到本地。",
}

// App 代表 BatterGit GUI 應用程式
type App struct {
	fyneApp     fyne.App
	mainWindow  fyne.Window
	content     *fyne.Container
	navButtons  map[string]*widget.Button
	currentPage string
}

// NewApp 建立新的 GUI 應用程式
func NewApp() *App {
	a := app.NewWithID("com.battergit.app")
	a.Settings().SetTheme(&chineseTheme{})

	return &App{
		fyneApp:    a,
		navButtons: make(map[string]*widget.Button),
	}
}

// Run 啟動 GUI 應用程式
func (a *App) Run() {
	// 載入儲存的 GitHub Token
	if savedToken := storage.GetGitHubToken(); savedToken != "" {
		gitops.SetGitHubToken(savedToken)
	}

	a.mainWindow = a.fyneApp.NewWindow("BatterGit - Git 新手智慧工具")
	a.mainWindow.Resize(fyne.NewSize(900, 650))
	a.mainWindow.CenterOnScreen()

	// 建立主要內容
	a.content = container.NewMax()

	// 建立側邊導航
	nav := a.createNavigation()

	// 主要佈局：左側導航 + 右側內容
	split := container.NewHSplit(nav, a.content)
	split.SetOffset(0.18) // 導航佔 18%

	a.mainWindow.SetContent(split)

	// 先顯示首頁，然後在背景檢查 Git
	a.showHome()

	// 非同步檢查 Git 是否安裝（避免視窗閃爍）
	go func() {
		gitStatus := checker.CheckGit()
		if !gitStatus.Installed {
			// 在主執行緒更新 UI
			a.mainWindow.Canvas().Refresh(a.content)
			a.showGitNotInstalled()
		} else {
			logger.Infof("Git 已安裝: %s", gitStatus.Version)
		}
	}()

	a.mainWindow.ShowAndRun()
}

// showGitNotInstalled 顯示 Git 未安裝畫面
func (a *App) showGitNotInstalled() {
	title := widget.NewLabelWithStyle("Git 未安裝", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	
	instructions := widget.NewLabel(checker.GetGitInstallInstructions())
	instructions.Wrapping = fyne.TextWrapWord
	
	downloadBtn := widget.NewButton("下載 Git", func() {
		downloadURL := checker.GetGitDownloadURL()
		parsedURL, _ := url.Parse(downloadURL)
		a.fyneApp.OpenURL(parsedURL)
	})
	downloadBtn.Importance = widget.HighImportance
	
	retryBtn := widget.NewButton("重新檢測", func() {
		gitStatus := checker.CheckGit()
		if gitStatus.Installed {
			dialog.ShowInformation("成功", "Git 已安裝！\n"+gitStatus.Version, a.mainWindow)
			a.smartNavigate()
		} else {
			dialog.ShowInformation("未偵測到", "仍未偵測到 Git，請確認已安裝並重新啟動程式", a.mainWindow)
		}
	})
	
	content := container.NewVBox(
		title,
		widget.NewSeparator(),
		instructions,
		widget.NewSeparator(),
		container.NewHBox(downloadBtn, retryBtn),
	)
	
	a.setContent(container.NewPadded(content))
}

// smartNavigate 智能導航 - 直接顯示首頁（避免啟動時卡頓）
func (a *App) smartNavigate() {
	a.showHome()
}

// createNavigation 建立側邊導航列
func (a *App) createNavigation() fyne.CanvasObject {
	// Logo / 標題
	title := widget.NewLabelWithStyle("🚀 BatterGit", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})

	// 導航按鈕
	homeBtn := widget.NewButtonWithIcon("首頁", theme.HomeIcon(), func() {
		a.showHome()
	})
	a.navButtons["home"] = homeBtn

	setupBtn := widget.NewButtonWithIcon("Git 設定", theme.AccountIcon(), func() {
		a.showSetup()
	})
	a.navButtons["setup"] = setupBtn

	projectBtn := widget.NewButtonWithIcon("專案管理", theme.FolderIcon(), func() {
		a.showProject()
	})
	a.navButtons["project"] = projectBtn

	githubBtn := widget.NewButtonWithIcon("GitHub 連結", theme.ComputerIcon(), func() {
		a.showGitHub()
	})
	a.navButtons["github"] = githubBtn

	pushBtn := widget.NewButtonWithIcon("推送變更", theme.UploadIcon(), func() {
		a.showPush()
	})
	a.navButtons["push"] = pushBtn

	statusBtn := widget.NewButtonWithIcon("狀態檢查", theme.InfoIcon(), func() {
		a.showStatus()
	})
	a.navButtons["status"] = statusBtn

	branchBtn := widget.NewButtonWithIcon("分支管理", theme.ContentCopyIcon(), func() {
		a.showBranch()
	})
	a.navButtons["branch"] = branchBtn

	historyBtn := widget.NewButtonWithIcon("歷史紀錄", theme.HistoryIcon(), func() {
		a.showHistory()
	})
	a.navButtons["history"] = historyBtn

	// 版本資訊
	version := widget.NewLabelWithStyle("v0.2.0", fyne.TextAlignCenter, fyne.TextStyle{Italic: true})

	// 新增一鍵快捷按鈕
	quickPushBtn := widget.NewButton("⚡ 快速推送", func() {
		a.quickPush()
	})
	quickPushBtn.Importance = widget.HighImportance

	return container.NewVBox(
		title,
		widget.NewSeparator(),
		homeBtn,
		setupBtn,
		projectBtn,
		githubBtn,
		pushBtn,
		statusBtn,
		branchBtn,
		historyBtn,
		widget.NewSeparator(),
		quickPushBtn,
		widget.NewSeparator(),
		version,
	)
}

// setContent 設定主要內容區域
func (a *App) setContent(content fyne.CanvasObject) {
	a.content.Objects = []fyne.CanvasObject{content}
	a.content.Refresh()
}

// helpButton 建立帶有說明的 ? 圖示按鈕
func (a *App) helpButton(key string) fyne.CanvasObject {
	btn := widget.NewButtonWithIcon("", theme.QuestionIcon(), func() {
		helpText := helpTexts[key]
		if helpText == "" {
			helpText = "尚無說明"
		}
		dialog.ShowInformation("說明", helpText, a.mainWindow)
	})
	btn.Importance = widget.LowImportance
	return btn
}

// labelWithHelp 建立帶有說明按鈕的標籤
func (a *App) labelWithHelp(text string, helpKey string) fyne.CanvasObject {
	label := widget.NewLabel(text)
	return container.NewHBox(label, a.helpButton(helpKey))
}

// boldLabelWithHelp 建立帶有說明按鈕的粗體標籤
func (a *App) boldLabelWithHelp(text string, helpKey string) fyne.CanvasObject {
	label := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	return container.NewHBox(label, a.helpButton(helpKey))
}

// quickPush 快速推送功能 - 一鍵完成所有操作
func (a *App) quickPush() {
	// 檢查 Git 設定
	userName, userEmail := config.GetGitConfig()
	if userName == "" || userEmail == "" {
		a.showSetup()
		return
	}

	// 檢查是否在 Git 專案
	if !gitops.IsGitRepo(currentProjectPath) {
		a.showProject()
		return
	}

	// 檢查遠端
	if !gitops.HasRemote(currentProjectPath) {
		a.showGitHub()
		return
	}

	// 直接進入推送頁面
	a.showPush()
}
