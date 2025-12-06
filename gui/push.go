package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/user/battergit/pkg/gitops"
)

// showPush 顯示推送畫面
func (a *App) showPush() {
	title := widget.NewLabelWithStyle("推送", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	desc := widget.NewLabel("Commit + Push")
	desc.Wrapping = fyne.TextWrapWord

	// 檢查狀態
	if !gitops.IsGitRepo(currentProjectPath) {
		a.setContent(container.NewPadded(container.NewVBox(
			title,
			widget.NewSeparator(),
			widget.NewLabel("不是 Git 專案"),
			widget.NewButton("前往專案管理", func() { a.showProject() }),
		)))
		return
	}

	// 檢查遠端
	if !gitops.HasRemote(currentProjectPath) {
		a.setContent(container.NewPadded(container.NewVBox(
			title,
			widget.NewSeparator(),
			widget.NewLabel("未設定遠端"),
			widget.NewButton("前往 GitHub 連結", func() { a.showGitHub() }),
		)))
		return
	}

	// 取得狀態（快速版，不做 fetch）
	status := gitops.GetStatusQuick(currentProjectPath)

	// 分支資訊
	branchLabel := widget.NewLabel(fmt.Sprintf("分支: %s", status.Branch))

	// 遠端資訊
	remoteURL := gitops.GetRemoteURL(currentProjectPath)
	remoteLabel := widget.NewLabel(fmt.Sprintf("遠端: %s", remoteURL))

	// 變更狀態
	var changesLabel *widget.Label
	if status.HasChanges {
		changesLabel = widget.NewLabel(fmt.Sprintf("變更: %d 檔案", status.ChangedFiles))
	} else {
		changesLabel = widget.NewLabel("變更: 無")
	}

	// Commit 訊息輸入
	messageEntry := widget.NewMultiLineEntry()
	messageEntry.SetPlaceHolder("請輸入 Commit 訊息（留空使用預設）")
	messageEntry.SetMinRowsVisible(3)

	// 快速 Commit 訊息按鈕
	quickMessages := container.NewGridWithColumns(4,
		widget.NewButton("feat", func() {
			messageEntry.SetText("feat: ")
		}),
		widget.NewButton("fix", func() {
			messageEntry.SetText("fix: ")
		}),
		widget.NewButton("docs", func() {
			messageEntry.SetText("docs: ")
		}),
		widget.NewButton("refactor", func() {
			messageEntry.SetText("refactor: ")
		}),
		widget.NewButton("style", func() {
			messageEntry.SetText("style: ")
		}),
		widget.NewButton("test", func() {
			messageEntry.SetText("test: ")
		}),
		widget.NewButton("chore", func() {
			messageEntry.SetText("chore: ")
		}),
		widget.NewButton("perf", func() {
			messageEntry.SetText("perf: ")
		}),
	)

	// 推送按鈕
	pushBtn := widget.NewButton("提交並推送", func() {
		if !status.HasChanges {
			dialog.ShowInformation("提示", "無變更", a.mainWindow)
			return
		}

		message := messageEntry.Text
		if message == "" {
			message = "Update"
		}

		// 顯示進度
		progress := dialog.NewCustomWithoutButtons("處理中...",
			widget.NewProgressBarInfinite(), a.mainWindow)
		progress.Show()

		// 執行推送
		err := gitops.CommitAndPush(currentProjectPath, message)
		progress.Hide()

		if err != nil {
			dialog.ShowError(err, a.mainWindow)
			return
		}

		dialog.ShowInformation("成功", "推送完成", a.mainWindow)
		a.showPush() // 重新整理
	})
	pushBtn.Importance = widget.HighImportance

	if !status.HasChanges {
		pushBtn.Disable()
	}

	// 只 Commit 不 Push
	commitOnlyBtn := widget.NewButton("僅提交", func() {
		if !status.HasChanges {
			dialog.ShowInformation("提示", "無變更", a.mainWindow)
			return
		}

		message := messageEntry.Text
		if message == "" {
			message = "Update"
		}

		err := gitops.CommitAll(currentProjectPath, message)
		if err != nil {
			dialog.ShowError(err, a.mainWindow)
			return
		}

		dialog.ShowInformation("成功", "提交完成", a.mainWindow)
		a.showPush() // 重新整理
	})

	if !status.HasChanges {
		commitOnlyBtn.Disable()
	}

	// 強制推送按鈕
	forcePushBtn := widget.NewButton("強制推送", func() {
		// 第一次確認
		dialog.ShowConfirm("危險操作",
			"強制推送會覆蓋遠端的歷史紀錄！\n\n這可能會導致其他人的工作遺失。\n\n確定要繼續嗎？",
			func(firstConfirm bool) {
				if !firstConfirm {
					return
				}
				// 第二次確認
				dialog.ShowConfirm("再次確認",
					"你真的確定要強制推送嗎？\n\n此操作無法復原！",
					func(secondConfirm bool) {
						if !secondConfirm {
							return
						}
						// 執行強制推送
						progress := dialog.NewCustomWithoutButtons("強制推送中...",
							widget.NewProgressBarInfinite(), a.mainWindow)
						progress.Show()

						err := gitops.ForcePush(currentProjectPath)
						progress.Hide()

						if err != nil {
							dialog.ShowError(err, a.mainWindow)
							return
						}

						dialog.ShowInformation("成功", "強制推送完成", a.mainWindow)
						a.showPush()
					}, a.mainWindow)
			}, a.mainWindow)
	})
	forcePushBtn.Importance = widget.DangerImportance

	// 重新整理
	refreshBtn := widget.NewButton("重新整理", func() {
		a.showPush()
	})

	content := container.NewVBox(
		title,
		desc,
		widget.NewSeparator(),
		container.NewHBox(branchLabel, a.helpButton("branch")),
		container.NewHBox(remoteLabel, a.helpButton("remote")),
		changesLabel,
		widget.NewSeparator(),
		container.NewHBox(
			widget.NewLabelWithStyle("提交訊息", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			a.helpButton("commit"),
		),
		messageEntry,
		quickMessages,
		widget.NewSeparator(),
		container.NewHBox(pushBtn, a.helpButton("push"), commitOnlyBtn, refreshBtn),
		widget.NewSeparator(),
		container.NewHBox(forcePushBtn, widget.NewLabel("(危險：會覆蓋遠端歷史)")),
	)

	a.setContent(container.NewScroll(container.NewPadded(content)))
}
