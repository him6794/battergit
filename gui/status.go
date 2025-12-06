package gui

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/user/battergit/pkg/gitops"
)

// 目前選中的檔案
var selectedFile *gitops.FileChange

// showStatus 顯示狀態檢查畫面（VS Code 風格）
func (a *App) showStatus() {
	// 檢查是否是 Git 專案
	if !gitops.IsGitRepo(currentProjectPath) {
		a.setContent(container.NewPadded(container.NewVBox(
			widget.NewLabelWithStyle("狀態", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			widget.NewSeparator(),
			widget.NewLabel("此資料夾不是 Git 專案"),
			widget.NewButton("前往專案管理", func() { a.showProject() }),
		)))
		return
	}

	// 取得狀態
	status := gitops.GetStatusQuick(currentProjectPath)
	changes, _ := gitops.GetChangedFilesDetailed(currentProjectPath)
	hasRemote := gitops.HasRemote(currentProjectPath)

	// ========== 左側：檔案列表 ==========
	fileListContainer := container.NewVBox()
	
	// Diff 顯示區（右側）- 使用 RichText 支援顏色
	diffContainer := container.NewVBox()
	
	diffTitleLabel := widget.NewLabel("Diff")
	diffTitleLabel.TextStyle = fyne.TextStyle{Bold: true}
	
	diffFileLabel := widget.NewLabel("")
	
	// 操作按鈕（根據選中檔案變化）
	stageBtn := widget.NewButton("暫存", nil)
	stageBtn.Importance = widget.HighImportance
	stageBtn.Disable()
	
	discardBtn := widget.NewButton("放棄", nil)
	discardBtn.Disable()

	// 建立帶顏色的 Diff 行
	createDiffLine := func(line string) fyne.CanvasObject {
		var clr color.Color
		if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
			clr = color.RGBA{115, 201, 145, 255} // 綠色 - 新增
		} else if strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---") {
			clr = color.RGBA{241, 76, 76, 255} // 紅色 - 刪除
		} else if strings.HasPrefix(line, "@@") {
			clr = color.RGBA{86, 156, 214, 255} // 藍色 - 區塊標記
		} else if strings.HasPrefix(line, "diff ") || strings.HasPrefix(line, "index ") {
			clr = color.RGBA{128, 128, 128, 255} // 灰色 - 標頭
		} else {
			clr = color.RGBA{200, 200, 200, 255} // 淺灰 - 一般
		}
		text := canvas.NewText(line, clr)
		text.TextStyle = fyne.TextStyle{Monospace: true}
		text.TextSize = 12
		return text
	}

	// 更新 Diff 顯示的函數
	updateDiffDisplay := func(file *gitops.FileChange) {
		if file == nil {
			diffContainer.Objects = []fyne.CanvasObject{
				canvas.NewText("← 點選左側檔案查看差異", color.RGBA{128, 128, 128, 255}),
			}
			diffContainer.Refresh()
			diffFileLabel.SetText("")
			stageBtn.Disable()
			discardBtn.Disable()
			return
		}

		// 取得 diff
		diff, _ := gitops.GetFileDiff(currentProjectPath, file.FilePath, file.Staged)
		
		// 清空並重建 diff 顯示
		diffContainer.Objects = nil
		
		if diff == "" {
			var msg string
			if file.Status == "?" {
				msg = "[新檔案] 尚未被 Git 追蹤"
			} else if file.Status == "A" {
				msg = "[新增] 檔案已暫存"
			} else {
				msg = "[無差異]"
			}
			text := canvas.NewText(msg, color.RGBA{128, 128, 128, 255})
			text.TextSize = 13
			diffContainer.Add(text)
		} else {
			lines := strings.Split(diff, "\n")
			// 限制顯示行數避免太慢
			maxLines := 500
			if len(lines) > maxLines {
				lines = lines[:maxLines]
				lines = append(lines, fmt.Sprintf("... 還有 %d 行 ...", len(lines)-maxLines))
			}
			for _, line := range lines {
				diffContainer.Add(createDiffLine(line))
			}
		}
		diffContainer.Refresh()

		// 狀態文字
		var statusText string
		switch file.Status {
		case "A":
			statusText = "[A] 新增"
		case "M":
			statusText = "[M] 修改"
		case "D":
			statusText = "[D] 刪除"
		case "R":
			statusText = "[R] 重命名"
		case "?":
			statusText = "[U] 未追蹤"
		default:
			statusText = "變更"
		}
		diffFileLabel.SetText(fmt.Sprintf("%s  %s", statusText, file.FilePath))

		// 更新按鈕
		stageBtn.Enable()
		if file.Status == "?" {
			stageBtn.SetText("追蹤")
			stageBtn.OnTapped = func() {
				gitops.StageFile(currentProjectPath, file.FilePath)
				a.showStatus()
			}
		} else if file.Staged {
			stageBtn.SetText("取消暫存")
			stageBtn.OnTapped = func() {
				gitops.UnstageFile(currentProjectPath, file.FilePath)
				a.showStatus()
			}
		} else {
			stageBtn.SetText("暫存")
			stageBtn.OnTapped = func() {
				gitops.StageFile(currentProjectPath, file.FilePath)
				a.showStatus()
			}
		}

		// 放棄按鈕
		if file.Status == "?" || file.Status == "A" {
			discardBtn.Disable()
		} else {
			discardBtn.Enable()
			discardBtn.OnTapped = func() {
				dialog.ShowConfirm("確認放棄",
					fmt.Sprintf("放棄 %s 的變更？\n此操作無法復原", file.FilePath),
					func(ok bool) {
						if ok {
							gitops.DiscardFileChanges(currentProjectPath, file.FilePath)
							a.showStatus()
						}
					}, a.mainWindow)
			}
		}
	}

	// 建立檔案項目的函數
	createFileRow := func(file gitops.FileChange) fyne.CanvasObject {
		f := file

		// 狀態標籤顏色
		var statusChar string
		var statusClr color.Color
		switch f.Status {
		case "A":
			statusClr = color.RGBA{115, 201, 145, 255} // 綠色
			statusChar = "A"
		case "M":
			statusClr = color.RGBA{226, 192, 141, 255} // 黃色
			statusChar = "M"
		case "D":
			statusClr = color.RGBA{241, 76, 76, 255} // 紅色
			statusChar = "D"
		case "R":
			statusClr = color.RGBA{55, 148, 255, 255} // 藍色
			statusChar = "R"
		case "?":
			statusClr = color.RGBA{117, 190, 255, 255} // 淺藍
			statusChar = "U"
		default:
			statusClr = color.RGBA{200, 200, 200, 255}
			statusChar = "?"
		}

		// 檔案名稱
		fileName := f.FilePath
		parts := strings.Split(f.FilePath, "/")
		if len(parts) > 1 {
			fileName = parts[len(parts)-1]
		}

		// 狀態指示器
		statusLabel := canvas.NewText(statusChar, statusClr)
		statusLabel.TextStyle = fyne.TextStyle{Bold: true}
		statusLabel.TextSize = 12

		// 檔案按鈕
		fileBtn := widget.NewButton(fileName, func() {
			selectedFile = &f
			updateDiffDisplay(&f)
		})
		fileBtn.Alignment = widget.ButtonAlignLeading
		fileBtn.Importance = widget.LowImportance

		// 快捷操作
		var quickBtn *widget.Button
		if f.Status == "?" || !f.Staged {
			quickBtn = widget.NewButtonWithIcon("", theme.ContentAddIcon(), func() {
				gitops.StageFile(currentProjectPath, f.FilePath)
				a.showStatus()
			})
		} else {
			quickBtn = widget.NewButtonWithIcon("", theme.ContentRemoveIcon(), func() {
				gitops.UnstageFile(currentProjectPath, f.FilePath)
				a.showStatus()
			})
		}
		quickBtn.Importance = widget.LowImportance

		return container.NewBorder(nil, nil,
			container.NewHBox(statusLabel),
			quickBtn,
			fileBtn,
		)
	}

	// 分類檔案
	var staged, unstaged, untracked []gitops.FileChange
	for _, c := range changes {
		if c.Status == "?" {
			untracked = append(untracked, c)
		} else if c.Staged {
			staged = append(staged, c)
		} else {
			unstaged = append(unstaged, c)
		}
	}

	// 建立檔案列表
	if len(changes) == 0 {
		fileListContainer.Add(widget.NewLabel("無變更"))
	} else {
		// 已暫存
		if len(staged) > 0 {
			header := container.NewHBox(
				widget.NewLabelWithStyle(
					fmt.Sprintf("已暫存 (%d)", len(staged)),
					fyne.TextAlignLeading,
					fyne.TextStyle{Bold: true},
				),
				a.helpButton("staged"),
			)
			fileListContainer.Add(header)
			for _, f := range staged {
				fileListContainer.Add(createFileRow(f))
			}
			fileListContainer.Add(widget.NewSeparator())
		}

		// 變更
		if len(unstaged) > 0 {
			header := container.NewHBox(
				widget.NewLabelWithStyle(
					fmt.Sprintf("變更 (%d)", len(unstaged)),
					fyne.TextAlignLeading,
					fyne.TextStyle{Bold: true},
				),
				a.helpButton("unstaged"),
			)
			fileListContainer.Add(header)
			for _, f := range unstaged {
				fileListContainer.Add(createFileRow(f))
			}
			fileListContainer.Add(widget.NewSeparator())
		}

		// 未追蹤
		if len(untracked) > 0 {
			header := container.NewHBox(
				widget.NewLabelWithStyle(
					fmt.Sprintf("未追蹤 (%d)", len(untracked)),
					fyne.TextAlignLeading,
					fyne.TextStyle{Bold: true},
				),
				a.helpButton("untracked"),
			)
			fileListContainer.Add(header)
			for _, f := range untracked {
				fileListContainer.Add(createFileRow(f))
			}
		}
	}

	// ========== 頂部：狀態列 ==========
	branchLabel := widget.NewLabel(fmt.Sprintf("[%s]", status.Branch))
	branchLabel.TextStyle = fyne.TextStyle{Bold: true}

	syncLabel := widget.NewLabel("...")
	if hasRemote {
		go func() {
			time.Sleep(100 * time.Millisecond)
			s := gitops.GetStatus(currentProjectPath)
			if s.Ahead > 0 && s.Behind > 0 {
				syncLabel.SetText(fmt.Sprintf("+%d -%d", s.Ahead, s.Behind))
			} else if s.Ahead > 0 {
				syncLabel.SetText(fmt.Sprintf("+%d", s.Ahead))
			} else if s.Behind > 0 {
				syncLabel.SetText(fmt.Sprintf("-%d", s.Behind))
			} else {
				syncLabel.SetText("已同步")
			}
		}()
	} else {
		syncLabel.SetText("無遠端")
	}

	// ========== 快捷按鈕 ==========
	stageAllBtn := widget.NewButtonWithIcon("全部暫存", theme.ContentAddIcon(), func() {
		gitops.StageAll(currentProjectPath)
		a.showStatus()
	})

	pullBtn := widget.NewButtonWithIcon("拉取", theme.DownloadIcon(), func() {
		if !hasRemote {
			dialog.ShowInformation("提示", "未設定遠端", a.mainWindow)
			return
		}
		progress := dialog.NewCustomWithoutButtons("同步中...", widget.NewProgressBarInfinite(), a.mainWindow)
		progress.Show()
		err := gitops.Pull(currentProjectPath)
		progress.Hide()
		if err != nil {
			dialog.ShowError(err, a.mainWindow)
			return
		}
		a.showStatus()
	})
	if !hasRemote {
		pullBtn.Disable()
	}

	pushBtn := widget.NewButtonWithIcon("推送", theme.UploadIcon(), func() {
		a.showPush()
	})

	refreshBtn := widget.NewButtonWithIcon("", theme.ViewRefreshIcon(), func() {
		a.showStatus()
	})

	// ========== 組裝介面 ==========
	// 頂部狀態列
	topBar := container.NewHBox(
		container.NewHBox(branchLabel, a.helpButton("branch")),
		widget.NewSeparator(),
		container.NewHBox(syncLabel, a.helpButton("ahead")),
		widget.NewSeparator(),
		stageAllBtn,
		container.NewHBox(pullBtn, a.helpButton("pull")),
		container.NewHBox(pushBtn, a.helpButton("push")),
		refreshBtn,
	)

	// 左側檔案列表（可滾動）
	leftPanel := container.NewVScroll(fileListContainer)
	leftPanel.SetMinSize(fyne.NewSize(250, 400))

	// 右側 Diff 顯示 - 使用深色背景
	diffBg := canvas.NewRectangle(color.RGBA{30, 30, 30, 255})
	diffScroll := container.NewScroll(diffContainer)
	diffScroll.SetMinSize(fyne.NewSize(500, 400))
	
	diffPanel := container.NewStack(diffBg, container.NewPadded(diffScroll))

	// Diff 標題區
	diffHeader := container.NewHBox(
		container.NewHBox(diffTitleLabel, a.helpButton("diff")),
		layout.NewSpacer(),
		diffFileLabel,
	)

	rightPanel := container.NewBorder(
		container.NewVBox(diffHeader, widget.NewSeparator()),
		container.NewHBox(stageBtn, a.helpButton("stage"), discardBtn, a.helpButton("discard")),
		nil, nil,
		diffPanel,
	)

	// 左右分割
	split := container.NewHSplit(leftPanel, rightPanel)
	split.SetOffset(0.3)

	// 主內容
	content := container.NewBorder(
		container.NewVBox(topBar, widget.NewSeparator()),
		nil, nil, nil,
		split,
	)

	a.setContent(container.NewPadded(content))
}
