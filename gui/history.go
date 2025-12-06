package gui

import (
	"fmt"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/user/battergit/pkg/gitops"
)

// showHistory 顯示 Git 歷史畫面
func (a *App) showHistory() {
	title := widget.NewLabelWithStyle("Git 歷史", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	// 說明
	helpText := widget.NewLabel("查看過去的變更紀錄，可還原檔案到之前的版本")

	// 檢查是否是 Git 專案
	if !gitops.IsGitRepo(currentProjectPath) {
		a.setContent(container.NewPadded(container.NewVBox(
			title,
			widget.NewSeparator(),
			widget.NewLabel("不是 Git 專案"),
			widget.NewButton("前往專案管理", func() { a.showProject() }),
		)))
		return
	}

	// 取得 commit 歷史
	commits := gitops.GetCommitHistory(currentProjectPath, 50)

	if len(commits) == 0 {
		a.setContent(container.NewPadded(container.NewVBox(
			title,
			helpText,
			widget.NewSeparator(),
			widget.NewLabel("無提交紀錄"),
			widget.NewButton("前往推送", func() { a.showPush() }),
		)))
		return
	}

	// Commit 列表
	commitList := widget.NewList(
		func() int { return len(commits) },
		func() fyne.CanvasObject {
			return container.NewVBox(
				widget.NewLabelWithStyle("commit message", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				widget.NewLabel("hash - date - author"),
			)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			box := o.(*fyne.Container)
			msgLabel := box.Objects[0].(*widget.Label)
			infoLabel := box.Objects[1].(*widget.Label)

			commit := commits[i]
			
			// 限制訊息長度
			msg := commit.Message
			if len(msg) > 50 {
				msg = msg[:47] + "..."
			}
			msgLabel.SetText(msg)
			
			// 格式化顯示
			info := fmt.Sprintf("%s | %s | %s",
				commit.ShortHash, commit.Date, commit.Author)
			infoLabel.SetText(info)
		},
	)

	// 選擇 commit 時顯示詳情
	commitList.OnSelected = func(id widget.ListItemID) {
		commit := commits[id]
		a.showCommitDetail(commit)
		commitList.UnselectAll()
	}

	// 列表容器
	listContainer := container.NewGridWrap(fyne.NewSize(500, 300), commitList)

	// ===== 檔案歷史還原 =====
	fileRestoreSection := a.createFileRestoreSection()

	// 重新整理
	refreshBtn := widget.NewButton("重新整理", func() {
		a.showHistory()
	})

	content := container.NewVBox(
		title,
		helpText,
		widget.NewSeparator(),
		widget.NewLabelWithStyle("提交歷史", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		listContainer,
		widget.NewSeparator(),
		fileRestoreSection,
		widget.NewSeparator(),
		refreshBtn,
	)

	a.setContent(container.NewScroll(container.NewPadded(content)))
}

// showCommitDetail 顯示 commit 詳情
func (a *App) showCommitDetail(commit gitops.CommitInfo) {
	// 取得這個 commit 變更的檔案
	files := gitops.GetCommitFiles(currentProjectPath, commit.Hash)

	// 建立檔案列表
	var fileItems []fyne.CanvasObject
	fileItems = append(fileItems, widget.NewLabelWithStyle("變更的檔案:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))

	if len(files) == 0 {
		fileItems = append(fileItems, widget.NewLabel("(無檔案資訊)"))
	} else {
		for _, f := range files {
			fileName := f // 複製變數避免閉包問題
			fileBtn := widget.NewButton(fileName, func() {
				a.showFileHistory(fileName)
			})
			fileItems = append(fileItems, fileBtn)
		}
	}

	// 還原按鈕
	restoreAllBtn := widget.NewButton("還原到此版本", func() {
		dialog.ShowConfirm("確認還原",
			fmt.Sprintf("還原到此版本？\n%s\n%s", 
				commit.ShortHash, commit.Message),
			func(confirm bool) {
				if confirm {
					a.revertToCommit(commit.Hash)
				}
			}, a.mainWindow)
	})

	// 返回按鈕
	backBtn := widget.NewButton("返回", func() {
		a.showHistory()
	})

	content := container.NewVBox(
		widget.NewLabelWithStyle("提交詳情", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewSeparator(),
		widget.NewLabel(fmt.Sprintf("雜湊值: %s", commit.Hash)),
		widget.NewLabel(fmt.Sprintf("作者: %s", commit.Author)),
		widget.NewLabel(fmt.Sprintf("日期: %s", commit.Date)),
		widget.NewLabel(fmt.Sprintf("訊息: %s", commit.Message)),
		widget.NewSeparator(),
	)

	for _, item := range fileItems {
		content.Add(item)
	}

	content.Add(widget.NewSeparator())
	content.Add(restoreAllBtn)
	content.Add(backBtn)

	a.setContent(container.NewScroll(container.NewPadded(content)))
}

// createFileRestoreSection 建立檔案還原區塊
func (a *App) createFileRestoreSection() fyne.CanvasObject {
	// 取得所有被追蹤的檔案
	trackedFiles := gitops.GetTrackedFiles(currentProjectPath)

	if len(trackedFiles) == 0 {
		return container.NewVBox(
			widget.NewLabelWithStyle("檔案歷史", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			widget.NewLabel("無追蹤的檔案"),
		)
	}

	// 只顯示前 20 個檔案
	displayFiles := trackedFiles
	if len(displayFiles) > 20 {
		displayFiles = displayFiles[:20]
	}

	fileSelect := widget.NewSelect(displayFiles, nil)
	fileSelect.PlaceHolder = "選擇檔案"

	viewHistoryBtn := widget.NewButton("查看歷史", func() {
		if fileSelect.Selected == "" {
			dialog.ShowInformation("提示", "請選擇檔案", a.mainWindow)
			return
		}
		a.showFileHistory(fileSelect.Selected)
	})

	return container.NewVBox(
		widget.NewLabelWithStyle("檔案歷史", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		fileSelect,
		viewHistoryBtn,
	)
}

// showFileHistory 顯示單一檔案的歷史
func (a *App) showFileHistory(filePath string) {
	commits := gitops.GetFileHistory(currentProjectPath, filePath, 30)

	fileName := filepath.Base(filePath)

	if len(commits) == 0 {
		a.setContent(container.NewPadded(container.NewVBox(
			widget.NewLabelWithStyle(fileName+" 歷史", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			widget.NewSeparator(),
			widget.NewLabel("無歷史紀錄"),
			widget.NewButton("返回", func() { a.showHistory() }),
		)))
		return
	}

	// 建立歷史列表
	commitList := widget.NewList(
		func() int { return len(commits) },
		func() fyne.CanvasObject {
			return container.NewVBox(
				widget.NewLabel("commit message"),
				container.NewHBox(
					widget.NewLabel("date"),
					widget.NewButton("還原", nil),
				),
			)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			box := o.(*fyne.Container)
			msgLabel := box.Objects[0].(*widget.Label)
			infoBox := box.Objects[1].(*fyne.Container)
			dateLabel := infoBox.Objects[0].(*widget.Label)
			restoreBtn := infoBox.Objects[1].(*widget.Button)

			commit := commits[i]
			
			msg := commit.Message
			if len(msg) > 40 {
				msg = msg[:37] + "..."
			}
			msgLabel.SetText(msg)
			dateLabel.SetText(fmt.Sprintf("%s | %s", commit.Date, commit.ShortHash))
			
			restoreBtn.SetText("還原")
			restoreBtn.OnTapped = func() {
				a.confirmRestoreFile(filePath, commit)
			}
		},
	)

	listContainer := container.NewGridWrap(fyne.NewSize(500, 250), commitList)

	// 返回按鈕
	backBtn := widget.NewButton("返回", func() {
		a.showHistory()
	})

	content := container.NewVBox(
		widget.NewLabelWithStyle(fileName+" 歷史", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel("路徑: "+filePath),
		widget.NewSeparator(),
		listContainer,
		widget.NewSeparator(),
		backBtn,
	)

	a.setContent(container.NewScroll(container.NewPadded(content)))
}

// confirmRestoreFile 確認還原檔案
func (a *App) confirmRestoreFile(filePath string, commit gitops.CommitInfo) {
	dialog.ShowConfirm("確認還原",
		fmt.Sprintf("還原 %s 到 %s 版本？\n目前內容會被覆蓋",
			filepath.Base(filePath), commit.ShortHash),
		func(confirm bool) {
			if confirm {
				err := gitops.RestoreFile(currentProjectPath, filePath, commit.Hash)
				if err != nil {
					dialog.ShowError(err, a.mainWindow)
					return
				}
				dialog.ShowInformation("成功",
					fmt.Sprintf("%s 已還原",
						filepath.Base(filePath)),
					a.mainWindow)
			}
		}, a.mainWindow)
}

// revertToCommit 還原到指定 commit
func (a *App) revertToCommit(hash string) {
	progress := dialog.NewCustomWithoutButtons("處理中...",
		widget.NewProgressBarInfinite(), a.mainWindow)
	progress.Show()

	err := gitops.RevertCommit(currentProjectPath, hash)
	progress.Hide()

	if err != nil {
		dialog.ShowError(err, a.mainWindow)
		return
	}

	dialog.ShowInformation("成功", "還原完成", a.mainWindow)
	a.showHistory()
}
