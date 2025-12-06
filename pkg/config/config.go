package config

import (
	"os/exec"
	"strings"
	"sync"
	"time"
)

// 快取結構
var (
	cachedName      string
	cachedEmail     string
	cacheTime       time.Time
	cacheMutex      sync.RWMutex
	cacheExpiration = 30 * time.Second // 快取 30 秒
)

// GetGitConfig 取得全域 Git 設定的 user.name 和 user.email（有快取）
func GetGitConfig() (name string, email string) {
	cacheMutex.RLock()
	if time.Since(cacheTime) < cacheExpiration && (cachedName != "" || cachedEmail != "") {
		name, email = cachedName, cachedEmail
		cacheMutex.RUnlock()
		return
	}
	cacheMutex.RUnlock()

	// 快取過期，重新讀取
	name, email = getGitConfigFromSystem()

	// 更新快取
	cacheMutex.Lock()
	cachedName = name
	cachedEmail = email
	cacheTime = time.Now()
	cacheMutex.Unlock()

	return name, email
}

// getGitConfigFromSystem 從系統讀取 Git 設定
func getGitConfigFromSystem() (name string, email string) {
	// 取得 user.name
	nameCmd := exec.Command("git", "config", "--global", "user.name")
	hideWindow(nameCmd)
	nameOutput, err := nameCmd.Output()
	if err == nil {
		name = strings.TrimSpace(string(nameOutput))
	}

	// 取得 user.email
	emailCmd := exec.Command("git", "config", "--global", "user.email")
	hideWindow(emailCmd)
	emailOutput, err := emailCmd.Output()
	if err == nil {
		email = strings.TrimSpace(string(emailOutput))
	}

	return name, email
}

// InvalidateCache 清除快取（設定後呼叫）
func InvalidateCache() {
	cacheMutex.Lock()
	cacheTime = time.Time{}
	cacheMutex.Unlock()
}

// SetGitConfig 設定全域 Git 的 user.name 和 user.email
func SetGitConfig(name, email string) error {
	// 設定 user.name
	if name != "" {
		nameCmd := exec.Command("git", "config", "--global", "user.name", name)
		hideWindow(nameCmd)
		if err := nameCmd.Run(); err != nil {
			return err
		}
	}

	// 設定 user.email
	if email != "" {
		emailCmd := exec.Command("git", "config", "--global", "user.email", email)
		hideWindow(emailCmd)
		if err := emailCmd.Run(); err != nil {
			return err
		}
	}

	// 清除快取
	InvalidateCache()

	return nil
}

// IsGitInstalled 檢查系統是否已安裝 Git
func IsGitInstalled() bool {
	cmd := exec.Command("git", "--version")
	hideWindow(cmd)
	err := cmd.Run()
	return err == nil
}
