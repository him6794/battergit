package gui

import (
	"fmt"

	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/user/battergit/pkg/config"
	"github.com/user/battergit/pkg/gitops"
)

// showHome 顯示首頁
func (a *App) showHome() {
	// 標題
	title := canvas.NewText("BatterGit", color.White)
	title.TextSize = 24
	title.TextStyle = fyne.TextStyle{Bold: true}

	subtitle := widget.NewLabel("Git 視覺化管理工具")

	// 目前狀態檢查
	statusCard := a.createStatusCard()

	// 功能卡片
	cards := container.NewGridWithColumns(2,
		a.createFeatureCard("", "Git 設定", "設定 user.name / email"),
		a.createFeatureCard("", "專案管理", "初始化 + .gitignore"),
		a.createFeatureCard("", "GitHub", "連結遠端 Repository"),
		a.createFeatureCard("", "推送", "Commit + Push"),
	)

	// 智能建議按鈕
	nextStepBtn, nextStepLabel := a.createNextStepButton()

	content := container.NewVBox(
		container.NewCenter(title),
		container.NewCenter(subtitle),
		widget.NewSeparator(),
		statusCard,
		widget.NewSeparator(),
		cards,
		widget.NewSeparator(),
		container.NewCenter(nextStepLabel),
		container.NewCenter(nextStepBtn),
	)

	a.setContent(container.NewScroll(container.NewPadded(content)))
}

// createStatusCard 建立狀態卡片
func (a *App) createStatusCard() fyne.CanvasObject {
	titleLabel := widget.NewLabelWithStyle("狀態", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	// 檢查各項狀態
	userName, userEmail := config.GetGitConfig()
	var gitConfigStatus string
	if userName != "" && userEmail != "" {
		gitConfigStatus = fmt.Sprintf("[OK] Git: %s <%s>", userName, userEmail)
	} else {
		gitConfigStatus = "[--] Git: 未設定"
	}

	var repoStatus string
	if gitops.IsGitRepo(currentProjectPath) {
		repoStatus = "[OK] 專案: 已初始化"
	} else {
		repoStatus = "[--] 專案: 未初始化"
	}

	var remoteStatus string
	if gitops.IsGitRepo(currentProjectPath) && gitops.HasRemote(currentProjectPath) {
		remoteURL := gitops.GetRemoteURL(currentProjectPath)
		remoteStatus = fmt.Sprintf("[OK] 遠端: %s", remoteURL)
	} else {
		remoteStatus = "[--] 遠端: 未連結"
	}

	var changesStatus string
	if gitops.IsGitRepo(currentProjectPath) {
		status := gitops.GetStatusQuick(currentProjectPath)
		if status.HasChanges {
			changesStatus = fmt.Sprintf("[!!] 變更: %d 檔案", status.ChangedFiles)
		} else {
			changesStatus = "[OK] 變更: 無"
		}
	} else {
		changesStatus = "[--] 變更: N/A"
	}

	statusBox := container.NewVBox(
		titleLabel,
		widget.NewLabel(gitConfigStatus),
		widget.NewLabel(repoStatus),
		widget.NewLabel(remoteStatus),
		widget.NewLabel(changesStatus),
	)

	return container.NewPadded(statusBox)
}

// createNextStepButton 建立智能下一步按鈕
func (a *App) createNextStepButton() (*widget.Button, *widget.Label) {
	// 判斷下一步
	userName, userEmail := config.GetGitConfig()

	if userName == "" || userEmail == "" {
		label := widget.NewLabel("建議: 設定 Git 使用者")
		btn := widget.NewButton("設定 Git", func() {
			a.showSetup()
		})
		btn.Importance = widget.HighImportance
		return btn, label
	}

	if !gitops.IsGitRepo(currentProjectPath) {
		label := widget.NewLabel("建議: 初始化專案")
		btn := widget.NewButton("初始化", func() {
			a.showProject()
		})
		btn.Importance = widget.HighImportance
		return btn, label
	}

	if !gitops.HasRemote(currentProjectPath) {
		label := widget.NewLabel("建議: 連結 GitHub")
		btn := widget.NewButton("連結 GitHub", func() {
			a.showGitHub()
		})
		btn.Importance = widget.HighImportance
		return btn, label
	}

	status := gitops.GetStatusQuick(currentProjectPath)
	if status.HasChanges {
		label := widget.NewLabel("建議: 推送變更")
		btn := widget.NewButton("推送", func() {
			a.showPush()
		})
		btn.Importance = widget.HighImportance
		return btn, label
	}

	if status.Behind > 0 {
		label := widget.NewLabel("建議: 同步遠端更新")
		btn := widget.NewButton("Pull", func() {
			a.showStatus()
		})
		btn.Importance = widget.HighImportance
		return btn, label
	}

	// 一切就緒
	label := widget.NewLabel("已就緒")
	btn := widget.NewButton("查看狀態", func() {
		a.showStatus()
	})
	return btn, label
}

// createFeatureCard 建立功能卡片
func (a *App) createFeatureCard(icon, title, desc string) fyne.CanvasObject {
	titleLabel := widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	descLabel := widget.NewLabel(desc)
	descLabel.Wrapping = fyne.TextWrapWord
	descLabel.Alignment = fyne.TextAlignCenter

	card := container.NewVBox(
		titleLabel,
		descLabel,
	)

	return container.NewPadded(card)
}
