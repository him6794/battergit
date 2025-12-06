package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/user/battergit/pkg/config"
)

// showSetup 顯示 Git 設定畫面
func (a *App) showSetup() {
	title := widget.NewLabelWithStyle("Git 設定", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	desc := widget.NewLabel("設定 Git 的 user.name 和 user.email")
	desc.Wrapping = fyne.TextWrapWord

	// 取得目前設定
	currentName, currentEmail := config.GetGitConfig()

	// 狀態顯示
	var statusLabel *widget.Label
	isConfigured := currentName != "" && currentEmail != ""
	if isConfigured {
		statusLabel = widget.NewLabel("[OK] 已設定")
	} else {
		statusLabel = widget.NewLabel("[--] 未設定")
	}

	// 輸入欄位
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("請輸入使用者名稱")
	if currentName != "" {
		nameEntry.SetText(currentName)
	}

	emailEntry := widget.NewEntry()
	emailEntry.SetPlaceHolder("請輸入 Email")
	if currentEmail != "" {
		emailEntry.SetText(currentEmail)
	}

	// 表單
	form := container.NewVBox(
		widget.NewLabel("使用者名稱"),
		nameEntry,
		widget.NewLabel("Email"),
		emailEntry,
	)

	// 儲存按鈕
	saveBtn := widget.NewButton("儲存設定", func() {
		name := nameEntry.Text
		email := emailEntry.Text

		if name == "" || email == "" {
			dialog.ShowInformation("錯誤", "請填寫所有欄位", a.mainWindow)
			return
		}

		err := config.SetGitConfig(name, email)
		if err != nil {
			dialog.ShowError(err, a.mainWindow)
			return
		}

		statusLabel.SetText("[OK] 已設定")
		dialog.ShowInformation("成功", "Git 設定已儲存", a.mainWindow)
	})
	saveBtn.Importance = widget.HighImportance

	// 下一步按鈕
	nextBtn := widget.NewButton("下一步: 專案管理", func() {
		// 檢查是否已設定
		name := nameEntry.Text
		email := emailEntry.Text
		if name == "" || email == "" {
			dialog.ShowConfirm("提醒", "尚未完成設定，確定要跳過嗎？", func(confirm bool) {
				if confirm {
					a.showProject()
				}
			}, a.mainWindow)
			return
		}
		a.showProject()
	})

	// 跳過按鈕（如果已設定）
	var skipSection fyne.CanvasObject
	if isConfigured {
		skipBtn := widget.NewButton("跳過", func() {
			a.showProject()
		})
		skipSection = container.NewHBox(skipBtn)
	} else {
		skipSection = widget.NewLabel("")
	}

	content := container.NewVBox(
		title,
		desc,
		widget.NewSeparator(),
		statusLabel,
		widget.NewSeparator(),
		form,
		widget.NewSeparator(),
		container.NewHBox(saveBtn, nextBtn),
		skipSection,
	)

	a.setContent(container.NewPadded(content))
}
