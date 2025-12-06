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

	// 狀態區塊（先顯示載入中）
	statusTitle := widget.NewLabelWithStyle("狀態", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	gitConfigLabel := widget.NewLabel("Git: 讀取中...")
	repoLabel := widget.NewLabel("專案: 讀取中...")
	remoteLabel := widget.NewLabel("遠端: 讀取中...")
	changesLabel := widget.NewLabel("變更: 讀取中...")

	statusBox := container.NewVBox(
		statusTitle,
		gitConfigLabel,
		repoLabel,
		remoteLabel,
		changesLabel,
	)
	statusCard := container.NewPadded(statusBox)

	// 功能卡片
	cards := container.NewGridWithColumns(2,
		a.createFeatureCard("", "Git 設定", "設定 user.name / email"),
		a.createFeatureCard("", "專案管理", "初始化 + .gitignore"),
		a.createFeatureCard("", "GitHub", "連結遠端 Repository"),
		a.createFeatureCard("", "推送", "Commit + Push"),
	)

	// 智能建議（先顯示預設）
	nextStepLabel := widget.NewLabel("讀取中...")
	nextStepBtn := widget.NewButton("請稍候", func() {})
	nextStepBtn.Disable()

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

	// 非同步載入狀態（避免 UI 卡頓）
	go func() {
		// 檢查 Git 設定
		userName, userEmail := config.GetGitConfig()
		if userName != "" && userEmail != "" {
			gitConfigLabel.SetText(fmt.Sprintf("[OK] Git: %s <%s>", userName, userEmail))
		} else {
			gitConfigLabel.SetText("[--] Git: 未設定")
		}

		// 檢查專案狀態
		if gitops.IsGitRepo(currentProjectPath) {
			repoLabel.SetText("[OK] 專案: 已初始化")
		} else {
			repoLabel.SetText("[--] 專案: 未初始化")
		}

		// 檢查遠端
		if gitops.IsGitRepo(currentProjectPath) && gitops.HasRemote(currentProjectPath) {
			remoteURL := gitops.GetRemoteURL(currentProjectPath)
			remoteLabel.SetText(fmt.Sprintf("[OK] 遠端: %s", remoteURL))
		} else {
			remoteLabel.SetText("[--] 遠端: 未連結")
		}

		// 檢查變更
		var status gitops.RepoStatus
		if gitops.IsGitRepo(currentProjectPath) {
			status = gitops.GetStatusQuick(currentProjectPath)
			if status.HasChanges {
				changesLabel.SetText(fmt.Sprintf("[!!] 變更: %d 檔案", status.ChangedFiles))
			} else {
				changesLabel.SetText("[OK] 變更: 無")
			}
		} else {
			changesLabel.SetText("[--] 變更: N/A")
		}

		// 更新智能建議按鈕
		a.updateNextStepButton(nextStepLabel, nextStepBtn, userName, userEmail, status)
	}()
}

// updateNextStepButton 更新智能下一步按鈕
func (a *App) updateNextStepButton(label *widget.Label, btn *widget.Button, userName, userEmail string, status gitops.RepoStatus) {
	if userName == "" || userEmail == "" {
		label.SetText("建議: 設定 Git 使用者")
		btn.SetText("設定 Git")
		btn.OnTapped = func() { a.showSetup() }
		btn.Importance = widget.HighImportance
		btn.Enable()
		return
	}

	if !gitops.IsGitRepo(currentProjectPath) {
		label.SetText("建議: 初始化專案")
		btn.SetText("初始化")
		btn.OnTapped = func() { a.showProject() }
		btn.Importance = widget.HighImportance
		btn.Enable()
		return
	}

	if !gitops.HasRemote(currentProjectPath) {
		label.SetText("建議: 連結 GitHub")
		btn.SetText("連結 GitHub")
		btn.OnTapped = func() { a.showGitHub() }
		btn.Importance = widget.HighImportance
		btn.Enable()
		return
	}

	if status.HasChanges {
		label.SetText("建議: 推送變更")
		btn.SetText("推送")
		btn.OnTapped = func() { a.showPush() }
		btn.Importance = widget.HighImportance
		btn.Enable()
		return
	}

	if status.Behind > 0 {
		label.SetText("建議: 同步遠端更新")
		btn.SetText("Pull")
		btn.OnTapped = func() { a.showStatus() }
		btn.Importance = widget.HighImportance
		btn.Enable()
		return
	}

	// 一切就緒
	label.SetText("已就緒")
	btn.SetText("查看狀態")
	btn.OnTapped = func() { a.showStatus() }
	btn.Importance = widget.MediumImportance
	btn.Enable()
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
