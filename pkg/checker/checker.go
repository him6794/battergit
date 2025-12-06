package checker

import (
	"os/exec"
	"runtime"
	"strings"
)

// GitStatus Git 安裝狀態
type GitStatus struct {
	Installed bool
	Version   string
	Path      string
}

// CheckGit 檢查 Git 是否安裝
func CheckGit() GitStatus {
	status := GitStatus{}
	
	// 嘗試執行 git --version
	cmd := exec.Command("git", "--version")
	hideWindow(cmd)
	output, err := cmd.Output()
	
	if err != nil {
		status.Installed = false
		return status
	}
	
	status.Installed = true
	status.Version = strings.TrimSpace(string(output))
	
	// 取得 git 路徑
	pathCmd := exec.Command("git", "--exec-path")
	hideWindow(pathCmd)
	pathOutput, _ := pathCmd.Output()
	status.Path = strings.TrimSpace(string(pathOutput))
	
	return status
}

// GetGitDownloadURL 取得 Git 下載網址
func GetGitDownloadURL() string {
	switch runtime.GOOS {
	case "windows":
		return "https://git-scm.com/download/win"
	case "darwin":
		return "https://git-scm.com/download/mac"
	default:
		return "https://git-scm.com/download/linux"
	}
}

// GetGitInstallInstructions 取得安裝說明
func GetGitInstallInstructions() string {
	switch runtime.GOOS {
	case "windows":
		return `Git 未安裝！

請依照以下步驟安裝：

1. 點擊下方按鈕下載 Git
2. 執行下載的安裝檔
3. 安裝過程中保持預設選項即可
4. 安裝完成後重新啟動 BatterGit

或使用 winget 安裝：
winget install Git.Git`
	case "darwin":
		return `Git 未安裝！

請使用以下方式安裝：

方式一：使用 Homebrew
brew install git

方式二：下載安裝檔
點擊下方按鈕前往下載頁面`
	default:
		return `Git 未安裝！

請使用套件管理器安裝：

Ubuntu/Debian:
sudo apt install git

Fedora:
sudo dnf install git

Arch:
sudo pacman -S git`
	}
}
