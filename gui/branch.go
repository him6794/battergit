package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/user/battergit/pkg/gitops"
	"github.com/user/battergit/pkg/storage"
)

// showBranch 顯示分支管理畫面
func (a *App) showBranch() {
	title := container.NewHBox(
		widget.NewLabelWithStyle("分支管理", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		a.helpButton("branch"),
	)

	// 說明區塊
	helpText := widget.NewLabel("分支可以讓你在不影響主程式碼的情況下開發新功能")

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

	// 目前分支
	currentBranch := gitops.GetCurrentBranch(currentProjectPath)
	currentLabel := widget.NewLabelWithStyle(
		fmt.Sprintf("目前: %s", currentBranch),
		fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	// 分支列表
	branches := gitops.ListBranches(currentProjectPath)
	
	branchList := widget.NewList(
		func() int { return len(branches) },
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewLabel("branch name"),
				widget.NewLabel("(current)"),
			)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			box := o.(*fyne.Container)
			nameLabel := box.Objects[0].(*widget.Label)
			statusLabel := box.Objects[1].(*widget.Label)
			
			branchName := branches[i]
			nameLabel.SetText("  " + branchName)
			
			if branchName == currentBranch {
				statusLabel.SetText("<- current")
			} else {
				statusLabel.SetText("")
			}
		},
	)
	branchList.OnSelected = func(id widget.ListItemID) {
		selectedBranch := branches[id]
		if selectedBranch == currentBranch {
			dialog.ShowInformation("提示", "已在此分支", a.mainWindow)
			branchList.UnselectAll()
			return
		}
		
		// 確認切換
		dialog.ShowConfirm("切換分支",
			fmt.Sprintf("切換到 %s？", selectedBranch),
			func(confirm bool) {
				if confirm {
					a.switchBranch(selectedBranch)
				}
				branchList.UnselectAll()
			}, a.mainWindow)
	}

	// 分支列表容器（固定高度）
	branchListContainer := container.NewVBox(
		widget.NewLabelWithStyle("分支列表", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewGridWrap(fyne.NewSize(400, 150), branchList),
	)

	// ===== 建立新分支 =====
	newBranchEntry := widget.NewEntry()
	newBranchEntry.SetPlaceHolder("輸入新分支名稱，例如：feature-login")

	createBranchBtn := widget.NewButton("建立分支", func() {
		name := newBranchEntry.Text
		if name == "" {
			dialog.ShowInformation("錯誤", "請輸入分支名稱", a.mainWindow)
			return
		}
		
		// 檢查名稱是否合法
		if !isValidBranchName(name) {
			dialog.ShowInformation("錯誤", "分支名稱不能包含空格或特殊字元\n建議使用：英文、數字、連字號(-)", a.mainWindow)
			return
		}
		
		err := gitops.CreateBranch(currentProjectPath, name)
		if err != nil {
			dialog.ShowError(err, a.mainWindow)
			return
		}
		
		dialog.ShowConfirm("建立成功",
			fmt.Sprintf("分支 %s 已建立，立即切換？", name),
			func(confirm bool) {
				if confirm {
					a.switchBranch(name)
				} else {
					a.showBranch()
				}
			}, a.mainWindow)
	})
	createBranchBtn.Importance = widget.HighImportance

	createSection := container.NewVBox(
		container.NewHBox(
			widget.NewLabelWithStyle("建立新分支", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			a.helpButton("branch"),
		),
		newBranchEntry,
		createBranchBtn,
	)

	// ===== 合併分支 =====
	mergeSection := a.createMergeSection(currentBranch, branches)

	// ===== 刪除分支 =====
	deleteSection := a.createDeleteSection(currentBranch, branches)

	// 重新整理
	refreshBtn := widget.NewButton("重新整理", func() {
		a.showBranch()
	})

	content := container.NewVBox(
		title,
		helpText,
		widget.NewSeparator(),
		currentLabel,
		widget.NewSeparator(),
		branchListContainer,
		widget.NewSeparator(),
		createSection,
		widget.NewSeparator(),
		mergeSection,
		widget.NewSeparator(),
		deleteSection,
		widget.NewSeparator(),
		refreshBtn,
	)

	a.setContent(container.NewScroll(container.NewPadded(content)))
}

// createMergeSection 建立合併區塊
func (a *App) createMergeSection(currentBranch string, branches []string) fyne.CanvasObject {
	// 過濾掉目前分支
	var otherBranches []string
	for _, b := range branches {
		if b != currentBranch {
			otherBranches = append(otherBranches, b)
		}
	}

	if len(otherBranches) == 0 {
		return container.NewVBox(
			container.NewHBox(
				widget.NewLabelWithStyle("合併分支", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				a.helpButton("merge"),
			),
			widget.NewLabel("無其他分支"),
		)
	}

	mergeSelect := widget.NewSelect(otherBranches, nil)
	mergeSelect.PlaceHolder = "選擇分支"

	mergeBtn := widget.NewButton("合併", func() {
		if mergeSelect.Selected == "" {
			dialog.ShowInformation("錯誤", "請選擇要合併的分支", a.mainWindow)
			return
		}

		dialog.ShowConfirm("確認合併",
			fmt.Sprintf("將「%s」的變更合併到「%s」？\n\n這會把選擇的分支的所有變更加入目前分支", 
				mergeSelect.Selected, currentBranch),
			func(confirm bool) {
				if confirm {
					a.mergeBranch(mergeSelect.Selected)
				}
			}, a.mainWindow)
	})

	return container.NewVBox(
		container.NewHBox(
			widget.NewLabelWithStyle("合併分支", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			a.helpButton("merge"),
		),
		mergeSelect,
		mergeBtn,
	)
}

// createDeleteSection 建立刪除區塊
func (a *App) createDeleteSection(currentBranch string, branches []string) fyne.CanvasObject {
	// 過濾掉目前分支和主分支
	var deletableBranches []string
	for _, b := range branches {
		if b != currentBranch && b != "main" && b != "master" {
			deletableBranches = append(deletableBranches, b)
		}
	}

	if len(deletableBranches) == 0 {
		return container.NewVBox(
			widget.NewLabelWithStyle("刪除分支", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			widget.NewLabel("無可刪除的分支"),
		)
	}

	deleteSelect := widget.NewSelect(deletableBranches, nil)
	deleteSelect.PlaceHolder = "選擇分支"

	deleteBtn := widget.NewButton("刪除分支", func() {
		if deleteSelect.Selected == "" {
			dialog.ShowInformation("錯誤", "請選擇分支", a.mainWindow)
			return
		}

		dialog.ShowConfirm("確認刪除",
			fmt.Sprintf("刪除 %s？\n此操作無法復原", deleteSelect.Selected),
			func(confirm bool) {
				if confirm {
					err := gitops.DeleteBranch(currentProjectPath, deleteSelect.Selected)
					if err != nil {
						dialog.ShowError(err, a.mainWindow)
						return
					}
					dialog.ShowInformation("成功", "已刪除", a.mainWindow)
					a.showBranch()
				}
			}, a.mainWindow)
	})

	return container.NewVBox(
		widget.NewLabelWithStyle("刪除分支", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		deleteSelect,
		deleteBtn,
	)
}

// switchBranch 切換分支
func (a *App) switchBranch(branchName string) {
	// 檢查是否有未提交的變更
	status := gitops.GetStatusQuick(currentProjectPath)
	if status.HasChanges {
		dialog.ShowConfirm("有未儲存的變更",
			"切換分支可能會遣失這些變更，繼續？",
			func(confirm bool) {
				if confirm {
					a.doSwitchBranch(branchName)
				}
			}, a.mainWindow)
		return
	}
	
	a.doSwitchBranch(branchName)
}

// doSwitchBranch 執行切換分支
func (a *App) doSwitchBranch(branchName string) {
	err := gitops.SwitchBranch(currentProjectPath, branchName)
	if err != nil {
		dialog.ShowError(err, a.mainWindow)
		return
	}
	
	// 儲存分支
	storage.SetLastBranch(branchName)
	
	dialog.ShowInformation("成功", fmt.Sprintf("已切換到 %s", branchName), a.mainWindow)
	a.showBranch()
}

// mergeBranch 合併分支
func (a *App) mergeBranch(branchName string) {
	progress := dialog.NewCustomWithoutButtons("Processing...",
		widget.NewProgressBarInfinite(), a.mainWindow)
	progress.Show()

	err := gitops.MergeBranch(currentProjectPath, branchName)
	progress.Hide()

	if err != nil {
		// 檢查是否是衝突
		if gitops.HasMergeConflict(currentProjectPath) {
			dialog.ShowInformation("合併衝突",
				"合併時發生衝突，請手動解決後再提交",
				a.mainWindow)
		} else {
			dialog.ShowError(err, a.mainWindow)
		}
		return
	}

	dialog.ShowInformation("成功", fmt.Sprintf("已合併 %s", branchName), a.mainWindow)
	a.showBranch()
}

// isValidBranchName 檢查分支名稱是否合法
func isValidBranchName(name string) bool {
	if name == "" {
		return false
	}
	// 不能包含空格和一些特殊字元
	invalid := []string{" ", "..", "~", "^", ":", "?", "*", "[", "\\"}
	for _, char := range invalid {
		if contains(name, char) {
			return false
		}
	}
	return true
}

// contains 檢查字串是否包含子字串
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
