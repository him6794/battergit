package gui

import (
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/user/battergit/pkg/gitops"
	"github.com/user/battergit/pkg/ignore"
	"github.com/user/battergit/pkg/storage"
)

var currentProjectPath string = "."

func init() {
	// 嘗試載入上次的專案路徑
	if savedPath := storage.GetLastProjectPath(); savedPath != "" {
		// 確認路徑還存在
		if info, err := os.Stat(savedPath); err == nil && info.IsDir() {
			currentProjectPath = savedPath
			return
		}
	}
	
	// 沒有儲存的路徑，使用執行目錄
	if cwd, err := os.Getwd(); err == nil {
		currentProjectPath = cwd
	}
}

// showProject 顯示專案管理畫面
func (a *App) showProject() {
	title := widget.NewLabelWithStyle("專案管理", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	desc := widget.NewLabel("選擇專案資料夾、初始化 Git，並生成 .gitignore")
	desc.Wrapping = fyne.TextWrapWord

	// ===== 路徑輸入區 =====
	pathEntry := widget.NewEntry()
	pathEntry.SetText(currentProjectPath)
	pathEntry.SetPlaceHolder("輸入或貼上資料夾路徑...")

	// 狀態標籤（會動態更新）
	statusLabel := widget.NewLabel("")
	gitStatusLabel := widget.NewLabel("")
	ignoreStatusLabel := widget.NewLabel("")

	// 更新狀態的函數
	updateStatus := func() {
		path := strings.TrimSpace(pathEntry.Text)
		if path == "" {
			statusLabel.SetText("[請輸入路徑]")
			gitStatusLabel.SetText("")
			ignoreStatusLabel.SetText("")
			return
		}

		// 檢查路徑是否存在
		info, err := os.Stat(path)
		if err != nil || !info.IsDir() {
			statusLabel.SetText("[路徑無效]")
			gitStatusLabel.SetText("")
			ignoreStatusLabel.SetText("")
			return
		}

		// 路徑有效
		currentProjectPath = path
		gitops.InvalidateRepoCache(path)
		statusLabel.SetText("[OK] " + filepath.Base(path))
		
		// 儲存路徑
		storage.SetLastProjectPath(path)

		// 檢查 Git 狀態
		if gitops.IsGitRepo(path) {
			gitStatusLabel.SetText("[OK] Git 已初始化")
		} else {
			gitStatusLabel.SetText("[--] Git 未初始化")
		}

		// 檢查 .gitignore
		if ignore.Exists(path) {
			ignoreStatusLabel.SetText("[OK] .gitignore 存在")
		} else {
			ignoreStatusLabel.SetText("[--] 無 .gitignore")
		}
	}

	// 輸入時即時更新（用 OnChanged）
	pathEntry.OnChanged = func(s string) {
		// 延遲更新，避免每次按鍵都檢查
	}

	// 確認按鈕
	confirmPathBtn := widget.NewButton("確認路徑", func() {
		updateStatus()
	})
	confirmPathBtn.Importance = widget.HighImportance

	// 瀏覽按鈕（用系統對話框）
	browseBtn := widget.NewButton("瀏覽...", func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil || uri == nil {
				return
			}
			pathEntry.SetText(uri.Path())
			updateStatus()
		}, a.mainWindow)
	})

	// 常用路徑快捷按鈕
	homeDir, _ := os.UserHomeDir()
	desktopPath := filepath.Join(homeDir, "Desktop")
	documentsPath := filepath.Join(homeDir, "Documents")

	quickPathBtns := container.NewHBox(
		widget.NewButton("Home", func() {
			pathEntry.SetText(homeDir)
			updateStatus()
		}),
		widget.NewButton("Desktop", func() {
			pathEntry.SetText(desktopPath)
			updateStatus()
		}),
		widget.NewButton("Documents", func() {
			pathEntry.SetText(documentsPath)
			updateStatus()
		}),
	)

	// 路徑輸入區塊
	pathSection := container.NewVBox(
		widget.NewLabelWithStyle("專案路徑", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		pathEntry,
		container.NewHBox(confirmPathBtn, browseBtn),
		quickPathBtns,
		statusLabel,
	)

	// ===== Git 初始化區 =====
	initBtn := widget.NewButton("初始化 Git", func() {
		path := strings.TrimSpace(pathEntry.Text)
		if gitops.IsGitRepo(path) {
			dialog.ShowInformation("提示", "已是 Git 專案", a.mainWindow)
			return
		}

		err := gitops.Init(path)
		if err != nil {
			dialog.ShowError(err, a.mainWindow)
			return
		}

		dialog.ShowInformation("成功", "Git 初始化完成", a.mainWindow)
		updateStatus()
	})

	gitSection := container.NewVBox(
		container.NewHBox(
			widget.NewLabelWithStyle("Git 初始化", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			a.helpButton("init"),
		),
		gitStatusLabel,
		initBtn,
	)

	// ===== .gitignore 區 =====
	projectTypes := []string{"general", "python", "node", "go", "java", "unity", "rust", "csharp"}
	typeSelect := widget.NewSelect(projectTypes, nil)
	typeSelect.SetSelected("general")

	generateIgnoreBtn := widget.NewButton("生成 .gitignore", func() {
		path := strings.TrimSpace(pathEntry.Text)
		projectType := typeSelect.Selected
		if projectType == "" {
			projectType = "general"
		}

		err := ignore.Generate(path, projectType)
		if err != nil {
			dialog.ShowError(err, a.mainWindow)
			return
		}

		dialog.ShowInformation("成功", ".gitignore 已生成", a.mainWindow)
		updateStatus()
	})

	ignoreSection := container.NewVBox(
		container.NewHBox(
			widget.NewLabelWithStyle(".gitignore", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			a.helpButton("gitignore"),
		),
		container.NewHBox(widget.NewLabel("專案類型:"), typeSelect),
		ignoreStatusLabel,
		generateIgnoreBtn,
	)

	// 下一步
	nextBtn := widget.NewButton("下一步: GitHub", func() {
		path := strings.TrimSpace(pathEntry.Text)
		if !gitops.IsGitRepo(path) {
			dialog.ShowConfirm("提醒", "尚未初始化 Git，確定跳過？", func(confirm bool) {
				if confirm {
					a.showGitHub()
				}
			}, a.mainWindow)
			return
		}
		a.showGitHub()
	})

	content := container.NewVBox(
		title,
		desc,
		widget.NewSeparator(),
		pathSection,
		widget.NewSeparator(),
		gitSection,
		widget.NewSeparator(),
		ignoreSection,
		widget.NewSeparator(),
		nextBtn,
	)

	a.setContent(container.NewScroll(container.NewPadded(content)))

	// 初始化狀態顯示
	updateStatus()
}
