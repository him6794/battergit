package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// AppState 應用程式狀態
type AppState struct {
	LastProjectPath string `json:"last_project_path"` // 上次開啟的資料夾
	LastBranch      string `json:"last_branch"`       // 上次選擇的分支
	GitHubToken     string `json:"github_token"`      // GitHub Token
	GitHubUsername  string `json:"github_username"`   // GitHub 使用者名稱
}

// 設定檔路徑
func getConfigPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}
	configDir := filepath.Join(homeDir, ".battergit")
	
	// 確保目錄存在
	os.MkdirAll(configDir, 0755)
	
	return filepath.Join(configDir, "config.json")
}

// LoadState 載入應用程式狀態
func LoadState() (*AppState, error) {
	configPath := getConfigPath()
	
	data, err := os.ReadFile(configPath)
	if err != nil {
		// 檔案不存在，回傳預設值
		if os.IsNotExist(err) {
			return &AppState{}, nil
		}
		return nil, err
	}
	
	var state AppState
	if err := json.Unmarshal(data, &state); err != nil {
		return &AppState{}, nil // 解析失敗就回傳空的
	}
	
	return &state, nil
}

// SaveState 儲存應用程式狀態
func SaveState(state *AppState) error {
	configPath := getConfigPath()
	
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(configPath, data, 0600) // 0600 = 只有擁有者可讀寫
}

// GetLastProjectPath 取得上次開啟的專案路徑
func GetLastProjectPath() string {
	state, err := LoadState()
	if err != nil {
		return ""
	}
	return state.LastProjectPath
}

// SetLastProjectPath 儲存專案路徑
func SetLastProjectPath(path string) error {
	state, _ := LoadState()
	state.LastProjectPath = path
	return SaveState(state)
}

// GetLastBranch 取得上次選擇的分支
func GetLastBranch() string {
	state, err := LoadState()
	if err != nil {
		return ""
	}
	return state.LastBranch
}

// SetLastBranch 儲存分支
func SetLastBranch(branch string) error {
	state, _ := LoadState()
	state.LastBranch = branch
	return SaveState(state)
}

// GetGitHubToken 取得儲存的 GitHub Token
func GetGitHubToken() string {
	state, err := LoadState()
	if err != nil {
		return ""
	}
	return state.GitHubToken
}

// SetGitHubToken 儲存 GitHub Token
func SetGitHubToken(token string) error {
	state, _ := LoadState()
	state.GitHubToken = token
	return SaveState(state)
}

// GetGitHubUsername 取得儲存的 GitHub 使用者名稱
func GetGitHubUsername() string {
	state, err := LoadState()
	if err != nil {
		return ""
	}
	return state.GitHubUsername
}

// SetGitHubCredentials 儲存 GitHub 認證資訊
func SetGitHubCredentials(token, username string) error {
	state, _ := LoadState()
	state.GitHubToken = token
	state.GitHubUsername = username
	return SaveState(state)
}

// ClearGitHubCredentials 清除 GitHub 認證資訊
func ClearGitHubCredentials() error {
	state, _ := LoadState()
	state.GitHubToken = ""
	state.GitHubUsername = ""
	return SaveState(state)
}

// SaveAll 一次儲存所有狀態
func SaveAll(projectPath, branch, token, username string) error {
	state := &AppState{
		LastProjectPath: projectPath,
		LastBranch:      branch,
		GitHubToken:     token,
		GitHubUsername:  username,
	}
	return SaveState(state)
}
