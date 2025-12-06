package gitops

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/user/battergit/pkg/logger"
)

// 儲存 GitHub token 供推送使用
var githubToken string

// SetGitHubToken 設定 GitHub token
func SetGitHubToken(token string) {
	githubToken = token
}

// GetGitHubToken 取得目前的 GitHub token
func GetGitHubToken() string {
	return githubToken
}

// ensureSafeDirectory 確保目錄被標記為安全（解決 Windows 的 dubious ownership 問題）
func ensureSafeDirectory(path string) {
	// 將路徑加入 safe.directory
	cmd := exec.Command("git", "config", "--global", "--add", "safe.directory", path)
	hideWindow(cmd)
	cmd.Run() // 忽略錯誤
	
	// 也加入斜線版本
	slashPath := strings.ReplaceAll(path, "\\", "/")
	if slashPath != path {
		cmd2 := exec.Command("git", "config", "--global", "--add", "safe.directory", slashPath)
		hideWindow(cmd2)
		cmd2.Run()
	}
}

// 快取結構
type repoCache struct {
	hasRemote bool
	remoteURL string
	cacheTime time.Time
}

var (
	repoCacheMap    = make(map[string]*repoCache)
	repoCacheMutex  sync.RWMutex
	repoCacheExpiry = 10 * time.Second
)

// InvalidateRepoCache 清除指定路徑的快取
func InvalidateRepoCache(path string) {
	repoCacheMutex.Lock()
	delete(repoCacheMap, path)
	repoCacheMutex.Unlock()
}

// getRepoCache 取得快取
func getRepoCache(path string) (*repoCache, bool) {
	repoCacheMutex.RLock()
	defer repoCacheMutex.RUnlock()
	cache, exists := repoCacheMap[path]
	if !exists || time.Since(cache.cacheTime) > repoCacheExpiry {
		return nil, false
	}
	return cache, true
}

// setRepoCache 設定快取
func setRepoCache(path string, hasRemote bool, remoteURL string) {
	repoCacheMutex.Lock()
	repoCacheMap[path] = &repoCache{
		hasRemote: hasRemote,
		remoteURL: remoteURL,
		cacheTime: time.Now(),
	}
	repoCacheMutex.Unlock()
}

// filterSensitiveInfo 過濾敏感資訊（如 Token）
func filterSensitiveInfo(text string) string {
	// 過濾 GitHub Token (ghp_xxx, gho_xxx, github_pat_xxx)
	// ghp_ 開頭的 token
	if idx := strings.Index(text, "ghp_"); idx != -1 {
		text = filterTokenAt(text, idx, 4)
	}
	// gho_ 開頭的 token
	if idx := strings.Index(text, "gho_"); idx != -1 {
		text = filterTokenAt(text, idx, 4)
	}
	// github_pat_ 開頭的 token
	if idx := strings.Index(text, "github_pat_"); idx != -1 {
		text = filterTokenAt(text, idx, 11)
	}
	
	// 過濾 URL 中的 token (https://xxx@github.com)
	if strings.Contains(text, "@github.com") {
		// 找到 https:// 和 @github.com 之間的內容並替換
		start := strings.Index(text, "https://")
		if start != -1 {
			end := strings.Index(text[start:], "@github.com")
			if end != -1 {
				prefix := text[:start+8] // "https://"
				suffix := text[start+end:]
				text = prefix + "***" + suffix
			}
		}
	}
	
	return text
}

// filterTokenAt 從指定位置過濾 token
func filterTokenAt(text string, startIdx int, prefixLen int) string {
	// 找到 token 的結尾（空格、@、換行等）
	endIdx := startIdx + prefixLen
	for endIdx < len(text) {
		ch := text[endIdx]
		if ch == ' ' || ch == '@' || ch == '\n' || ch == '\r' || ch == '"' || ch == '\'' {
			break
		}
		endIdx++
	}
	// 替換 token
	return text[:startIdx] + "***TOKEN***" + text[endIdx:]
}

// parseGitError 解析 Git 錯誤訊息，翻譯成友善的中文
func parseGitError(errMsg string) string {
	// 先過濾敏感資訊
	errMsg = filterSensitiveInfo(strings.TrimSpace(errMsg))
	
	// ===== 認證相關 =====
	if strings.Contains(errMsg, "Authentication failed") || strings.Contains(errMsg, "403") {
		return "認證失敗！\n\n可能原因：\n• Token 已過期或無效\n• Token 沒有 repo 權限\n\n請到「GitHub 連結」頁面重新設定 Token"
	}
	if strings.Contains(errMsg, "Permission denied") {
		return "權限被拒絕！\n\n請確認 Token 有正確的權限"
	}
	if strings.Contains(errMsg, "could not read Username") || strings.Contains(errMsg, "terminal prompts disabled") {
		return "需要認證！\n\n請到「GitHub 連結」頁面設定 Token"
	}
	if strings.Contains(errMsg, "Invalid username or password") {
		return "帳號或密碼錯誤！\n\n如果使用 Token，請確認 Token 是否正確"
	}
	if strings.Contains(errMsg, "support for password authentication was removed") {
		return "GitHub 已停用密碼驗證！\n\n請改用 Personal Access Token\n到「GitHub 連結」頁面設定"
	}
	
	// ===== 網路相關 =====
	if strings.Contains(errMsg, "Could not resolve host") {
		return "無法連線到 GitHub！\n\n請檢查網路連線"
	}
	if strings.Contains(errMsg, "Connection refused") {
		return "連線被拒絕！\n\n請檢查網路連線或防火牆設定"
	}
	if strings.Contains(errMsg, "Connection timed out") || strings.Contains(errMsg, "timed out") {
		return "連線逾時！\n\n網路可能不穩定，請稍後再試"
	}
	if strings.Contains(errMsg, "unable to access") {
		return "無法存取遠端！\n\n請檢查網路連線或 Repository 網址"
	}
	if strings.Contains(errMsg, "SSL certificate problem") {
		return "SSL 憑證錯誤！\n\n網路環境可能有問題"
	}
	
	// ===== 推送/拉取衝突 =====
	if strings.Contains(errMsg, "CONFLICT") || strings.Contains(errMsg, "Merge conflict") {
		return "發生合併衝突！\n\n你的變更與遠端的變更衝突\n請手動編輯衝突的檔案後再提交"
	}
	if strings.Contains(errMsg, "non-fast-forward") {
		return "推送被拒絕！\n\n遠端有新的變更\n請先 Pull 取得最新版本再推送"
	}
	if strings.Contains(errMsg, "rejected") && strings.Contains(errMsg, "push") {
		return "推送被拒絕！\n\n可能原因：\n• 遠端有新的變更，請先 Pull\n• 分支受保護，無法直接推送"
	}
	if strings.Contains(errMsg, "You have divergent branches") {
		return "分支已分歧！\n\n本地和遠端的歷史不同\n請先 Pull 並解決衝突"
	}
	if strings.Contains(errMsg, "Need to specify how to reconcile") {
		return "需要指定合併策略！\n\n請先設定 Git 的 pull 策略"
	}
	
	// ===== 分支相關 =====
	if strings.Contains(errMsg, "does not have a commit checked out") {
		return "分支錯誤！\n\n請先切換到正確的分支"
	}
	if strings.Contains(errMsg, "refusing to merge unrelated histories") {
		return "歷史紀錄不相關！\n\n本地和遠端的歷史完全不同\n這通常發生在新建立的倉庫"
	}
	if strings.Contains(errMsg, "already exists") && strings.Contains(errMsg, "branch") {
		return "分支已存在！\n\n請使用不同的名稱"
	}
	if strings.Contains(errMsg, "not a valid branch name") {
		return "分支名稱無效！\n\n請使用英文、數字、連字號(-)"
	}
	if strings.Contains(errMsg, "Cannot delete branch") {
		return "無法刪除分支！\n\n可能是目前所在的分支或有未合併的變更"
	}
	if strings.Contains(errMsg, "checked out at") {
		return "無法操作！\n\n此分支目前正在使用中"
	}
	
	// ===== 遠端相關 =====
	if strings.Contains(errMsg, "remote origin already exists") {
		return "遠端 origin 已存在！\n\n如需更換，請到「GitHub 連結」頁面更新"
	}
	if strings.Contains(errMsg, "does not appear to be a git repository") {
		return "遠端網址無效！\n\n請確認 Repository 網址是否正確"
	}
	if strings.Contains(errMsg, "Repository not found") {
		return "找不到 Repository！\n\n可能原因：\n• 網址錯誤\n• Repository 已刪除\n• 沒有存取權限"
	}
	if strings.Contains(errMsg, "remote: Repository not found") {
		return "遠端找不到此倉庫！\n\n請確認：\n• Repository 名稱是否正確\n• Token 是否有權限存取"
	}
	
	// ===== 檔案相關 =====
	if strings.Contains(errMsg, "nothing to commit") {
		return "沒有需要提交的變更"
	}
	if strings.Contains(errMsg, "file too large") || strings.Contains(errMsg, "exceeds") {
		return "檔案太大！\n\nGitHub 限制單一檔案不能超過 100MB\n請使用 Git LFS 或移除大檔案"
	}
	if strings.Contains(errMsg, "pathspec") && strings.Contains(errMsg, "did not match") {
		return "找不到指定的檔案或路徑！"
	}
	if strings.Contains(errMsg, "would be overwritten") {
		return "本地變更會被覆蓋！\n\n請先提交或暫存(stash)你的變更"
	}
	if strings.Contains(errMsg, "untracked working tree files would be overwritten") {
		return "未追蹤的檔案會被覆蓋！\n\n請先刪除或移動這些檔案"
	}
	
	// ===== 設定相關 =====
	if strings.Contains(errMsg, "please tell me who you are") || strings.Contains(errMsg, "user.name") {
		return "Git 使用者未設定！\n\n請到「Git 設定」頁面設定使用者名稱和 Email"
	}
	if strings.Contains(errMsg, "bad config") {
		return "Git 設定檔錯誤！\n\n請檢查 .git/config 檔案"
	}
	
	// ===== 鎖定相關 =====
	if strings.Contains(errMsg, "index.lock") || strings.Contains(errMsg, "Unable to create") {
		return "Git 被鎖定！\n\n可能有其他 Git 操作正在進行\n如確定沒有，可刪除 .git/index.lock 檔案"
	}
	if strings.Contains(errMsg, "Another git process seems to be running") {
		return "另一個 Git 程序正在執行！\n\n請等待完成或關閉其他 Git 工具"
	}
	
	// ===== 空間相關 =====
	if strings.Contains(errMsg, "No space left") || strings.Contains(errMsg, "disk full") {
		return "磁碟空間不足！\n\n請清理磁碟空間後再試"
	}
	if strings.Contains(errMsg, "quota exceeded") {
		return "超出配額！\n\n可能是 GitHub 儲存空間已滿"
	}
	
	// ===== Submodule 相關 =====
	if strings.Contains(errMsg, "submodule") {
		return "子模組(Submodule)錯誤！\n\n請檢查子模組設定"
	}
	
	// ===== 其他常見錯誤 =====
	if strings.Contains(errMsg, "fatal:") {
		// 提取 fatal: 後面的訊息
		parts := strings.SplitN(errMsg, "fatal:", 2)
		if len(parts) > 1 {
			return "錯誤: " + strings.TrimSpace(parts[1])
		}
	}
	if strings.Contains(errMsg, "error:") {
		parts := strings.SplitN(errMsg, "error:", 2)
		if len(parts) > 1 {
			return "錯誤: " + strings.TrimSpace(parts[1])
		}
	}
	
	// 如果沒有匹配，返回原始訊息（截取前 300 字元）
	if len(errMsg) > 300 {
		errMsg = errMsg[:300] + "..."
	}
	return errMsg
}

// RepoStatus 代表 Git repository 的狀態
type RepoStatus struct {
	Branch       string
	HasChanges   bool
	ChangedFiles int
	Ahead        int
	Behind       int
}

// IsGitRepo 檢查指定路徑是否為 Git repository
func IsGitRepo(path string) bool {
	gitPath := filepath.Join(path, ".git")
	info, err := os.Stat(gitPath)
	if err != nil {
		return false
	}
	if info.IsDir() {
		// 確保目錄安全
		ensureSafeDirectory(path)
		return true
	}
	return false
}

// Init 在指定路徑初始化 Git repository
func Init(path string) error {
	ensureSafeDirectory(path)
	cmd := exec.Command("git", "init")
	hideWindow(cmd)
	cmd.Dir = path
	InvalidateRepoCache(path)
	return cmd.Run()
}

// HasRemote 檢查是否已設定遠端 origin（有快取）
func HasRemote(path string) bool {
	if cache, ok := getRepoCache(path); ok {
		return cache.hasRemote
	}
	
	cmd := exec.Command("git", "remote", "get-url", "origin")
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.Output()
	hasRemote := err == nil
	remoteURL := ""
	if hasRemote {
		remoteURL = strings.TrimSpace(string(output))
	}
	setRepoCache(path, hasRemote, remoteURL)
	return hasRemote
}

// GetRemoteURL 取得遠端 origin 的 URL（有快取）
func GetRemoteURL(path string) string {
	if cache, ok := getRepoCache(path); ok {
		return cache.remoteURL
	}
	
	cmd := exec.Command("git", "remote", "get-url", "origin")
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.Output()
	if err != nil {
		setRepoCache(path, false, "")
		return ""
	}
	url := strings.TrimSpace(string(output))
	setRepoCache(path, true, url)
	return url
}

// AddRemote 新增遠端 origin
func AddRemote(path, url string) error {
	// 確保目錄安全
	ensureSafeDirectory(path)
	
	// 如果已經有 origin，先移除
	if HasRemote(path) {
		RemoveRemote(path)
	}
	cmd := exec.Command("git", "remote", "add", "origin", url)
	hideWindow(cmd)
	cmd.Dir = path
	InvalidateRepoCache(path)
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(string(output)))
	}
	return nil
}

// AddRemoteWithToken 新增遠端 origin（帶 token 認證）
func AddRemoteWithToken(path, url, token string) error {
	// 確保目錄安全
	ensureSafeDirectory(path)
	
	// 如果已經有 origin，先移除
	if HasRemote(path) {
		RemoveRemote(path)
	}
	
	// 儲存 token
	SetGitHubToken(token)
	
	// 將 token 嵌入 URL (https://TOKEN@github.com/user/repo.git)
	authURL := embedTokenInURL(url, token)
	
	cmd := exec.Command("git", "remote", "add", "origin", authURL)
	hideWindow(cmd)
	cmd.Dir = path
	InvalidateRepoCache(path)
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(string(output)))
	}
	return nil
}

// embedTokenInURL 將 token 嵌入 GitHub URL
func embedTokenInURL(url, token string) string {
	if token == "" {
		return url
	}
	// https://github.com/user/repo.git -> https://TOKEN@github.com/user/repo.git
	if strings.HasPrefix(url, "https://github.com/") {
		return strings.Replace(url, "https://github.com/", fmt.Sprintf("https://%s@github.com/", token), 1)
	}
	// 其他 https URL
	if strings.HasPrefix(url, "https://") {
		return strings.Replace(url, "https://", fmt.Sprintf("https://%s@", token), 1)
	}
	return url
}

// RemoveRemote 移除遠端 origin
func RemoveRemote(path string) error {
	if !HasRemote(path) {
		return nil // 沒有遠端就不用移除
	}
	cmd := exec.Command("git", "remote", "remove", "origin")
	hideWindow(cmd)
	cmd.Dir = path
	InvalidateRepoCache(path)
	return cmd.Run()
}

// SetRemote 設定遠端 origin（會覆蓋現有的）
func SetRemote(path, url string) error {
	if HasRemote(path) {
		// 使用 set-url 更新
		cmd := exec.Command("git", "remote", "set-url", "origin", url)
		hideWindow(cmd)
		cmd.Dir = path
		InvalidateRepoCache(path)
		return cmd.Run()
	}
	// 沒有就新增
	return AddRemote(path, url)
}

// SetRemoteWithToken 設定遠端 origin（帶 token）
func SetRemoteWithToken(path, url, token string) error {
	SetGitHubToken(token)
	authURL := embedTokenInURL(url, token)
	return SetRemote(path, authURL)
}

// UpdateRemoteToken 更新現有 remote 的 token
func UpdateRemoteToken(path, token string) error {
	if !HasRemote(path) {
		return fmt.Errorf("尚未設定遠端")
	}
	
	// 取得現有 URL
	currentURL := GetRemoteURL(path)
	
	// 移除舊的 token（如果有）
	cleanURL := removeTokenFromURL(currentURL)
	
	// 加入新 token
	return SetRemoteWithToken(path, cleanURL, token)
}

// removeTokenFromURL 從 URL 移除 token
func removeTokenFromURL(url string) string {
	// https://token@github.com/user/repo.git -> https://github.com/user/repo.git
	if strings.Contains(url, "@github.com") {
		parts := strings.SplitN(url, "@", 2)
		if len(parts) == 2 {
			return "https://" + parts[1]
		}
	}
	return url
}

// GetStatusQuick 快速取得本地狀態（不做 fetch，速度快）
func GetStatusQuick(path string) RepoStatus {
	status := RepoStatus{
		Branch: getCurrentBranch(path),
	}

	// 檢查是否有變更
	statusCmd := exec.Command("git", "status", "--porcelain")
	hideWindow(statusCmd)
	statusCmd.Dir = path
	output, err := statusCmd.Output()
	if err == nil {
		lines := strings.Split(strings.TrimSpace(string(output)), "\n")
		if len(lines) > 0 && lines[0] != "" {
			status.HasChanges = true
			status.ChangedFiles = len(lines)
		}
	}

	// 只用本地快取的 ahead/behind（不 fetch）
	if HasRemote(path) {
		revCmd := exec.Command("git", "rev-list", "--left-right", "--count", "HEAD...@{upstream}")
		hideWindow(revCmd)
		revCmd.Dir = path
		revOutput, err := revCmd.Output()
		if err == nil {
			parts := strings.Fields(string(revOutput))
			if len(parts) >= 2 {
				status.Ahead, _ = strconv.Atoi(parts[0])
				status.Behind, _ = strconv.Atoi(parts[1])
			}
		}
	}

	return status
}

// GetStatus 取得 repository 狀態（包含 fetch，較慢）
func GetStatus(path string) RepoStatus {
	status := GetStatusQuick(path)

	// 如果有遠端，做 fetch 更新
	if HasRemote(path) {
		// 先 fetch
		fetchCmd := exec.Command("git", "fetch", "--quiet")
		hideWindow(fetchCmd)
		fetchCmd.Dir = path
		fetchCmd.Run() // 忽略錯誤

		// 重新取得 ahead/behind
		revCmd := exec.Command("git", "rev-list", "--left-right", "--count", "HEAD...@{upstream}")
		hideWindow(revCmd)
		revCmd.Dir = path
		revOutput, err := revCmd.Output()
		if err == nil {
			parts := strings.Fields(string(revOutput))
			if len(parts) >= 2 {
				status.Ahead, _ = strconv.Atoi(parts[0])
				status.Behind, _ = strconv.Atoi(parts[1])
			}
		}
	}

	return status
}

// getCurrentBranch 取得目前分支名稱
func getCurrentBranch(path string) string {
	cmd := exec.Command("git", "branch", "--show-current")
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.Output()
	if err != nil {
		return "unknown"
	}
	branch := strings.TrimSpace(string(output))
	if branch == "" {
		return "main"
	}
	return branch
}

// CommitAndPush 執行 add all、commit 和 push
func CommitAndPush(path, message string) error {
	logger.Infof("CommitAndPush 開始 [%s] 訊息: %s", path, message)
	
	// Stage all changes
	addCmd := exec.Command("git", "add", "-A")
	addCmd.Dir = path
	if output, err := addCmd.CombinedOutput(); err != nil {
		logger.Errorf("Stage 失敗 [%s]: %s", path, filterSensitiveInfo(string(output)))
		return fmt.Errorf("暫存失敗: %s", parseGitError(string(output)))
	}

	// Commit
	commitCmd := exec.Command("git", "commit", "-m", message)
	commitCmd.Dir = path
	if output, err := commitCmd.CombinedOutput(); err != nil {
		// 如果沒有變更，不算錯誤
		if strings.Contains(string(output), "nothing to commit") {
			return fmt.Errorf("沒有需要提交的變更")
		}
		logger.Errorf("Commit 失敗 [%s]: %s", path, filterSensitiveInfo(string(output)))
		return fmt.Errorf("提交失敗: %s", parseGitError(string(output)))
	}

	// Push
	branch := getCurrentBranch(path)
	pushCmd := exec.Command("git", "push", "-u", "origin", branch)
	hideWindow(pushCmd)
	pushCmd.Dir = path
	if output, err := pushCmd.CombinedOutput(); err != nil {
		errMsg := string(output)
		logger.Errorf("Push 失敗 [%s]: %s", path, filterSensitiveInfo(errMsg))
		return fmt.Errorf("%s", parseGitError(errMsg))
	}
	
	logger.Infof("CommitAndPush 成功 [%s]", path)
	return nil
}

// CommitAll 執行 add all 和 commit（不 push）
func CommitAll(path, message string) error {
	logger.Infof("CommitAll 開始 [%s] 訊息: %s", path, message)
	
	// Stage all changes
	addCmd := exec.Command("git", "add", "-A")
	hideWindow(addCmd)
	addCmd.Dir = path
	if output, err := addCmd.CombinedOutput(); err != nil {
		logger.Errorf("Stage 失敗 [%s]: %s", path, filterSensitiveInfo(string(output)))
		return fmt.Errorf("暫存失敗: %s", parseGitError(string(output)))
	}

	// Commit
	commitCmd := exec.Command("git", "commit", "-m", message)
	hideWindow(commitCmd)
	commitCmd.Dir = path
	if output, err := commitCmd.CombinedOutput(); err != nil {
		logger.Errorf("Commit 失敗 [%s]: %s", path, filterSensitiveInfo(string(output)))
		return fmt.Errorf("提交失敗: %s", parseGitError(string(output)))
	}
	
	logger.Infof("CommitAll 成功 [%s]", path)
	return nil
}

// Pull 從遠端拉取變更
func Pull(path string) error {
	logger.Infof("Pull 開始 [%s]", path)
	cmd := exec.Command("git", "pull", "--rebase")
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Errorf("Pull 失敗 [%s]: %s", path, filterSensitiveInfo(string(output)))
		return fmt.Errorf("拉取失敗: %s", parseGitError(string(output)))
	}
	logger.Infof("Pull 成功 [%s]", path)
	return nil
}

// Fetch 從遠端取得最新資訊
func Fetch(path string) error {
	cmd := exec.Command("git", "fetch", "--all")
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("fetch 失敗: %s", string(output))
	}
	return nil
}

// Push 推送到遠端
func Push(path string) error {
	branch := getCurrentBranch(path)
	cmd := exec.Command("git", "push", "-u", "origin", branch)
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.CombinedOutput()
	if err != nil {
		filteredOutput := filterSensitiveInfo(string(output))
		logger.Errorf("Push 失敗 [%s]: %s", path, filteredOutput)
		return fmt.Errorf("%s", parseGitError(string(output)))
	}
	logger.Infof("Push 成功 [%s] -> %s", path, branch)
	return nil
}

// ForcePush 強制推送到遠端（覆蓋遠端歷史）
func ForcePush(path string) error {
	branch := getCurrentBranch(path)
	logger.Infof("強制推送開始 [%s] -> %s (--force-with-lease)", path, branch)
	
	// 使用 --force-with-lease 比 --force 更安全
	// 如果遠端有你沒有的 commit，會拒絕推送
	cmd := exec.Command("git", "push", "--force-with-lease", "-u", "origin", branch)
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.CombinedOutput()
	if err != nil {
		filteredOutput := filterSensitiveInfo(string(output))
		logger.Errorf("強制推送失敗 [%s]: %s", path, filteredOutput)
		return fmt.Errorf("%s", parseGitError(string(output)))
	}
	logger.Infof("強制推送成功 [%s] -> %s", path, branch)
	return nil
}

// Clone 複製遠端 repository
func Clone(url, destPath string) error {
	cmd := exec.Command("git", "clone", url, destPath)
	hideWindow(cmd)
	return cmd.Run()
}

// ========== 分支管理 ==========

// GetCurrentBranch 取得目前分支名稱（公開版本）
func GetCurrentBranch(path string) string {
	return getCurrentBranch(path)
}

// ListBranches 列出所有本地分支
func ListBranches(path string) []string {
	cmd := exec.Command("git", "branch", "--format=%(refname:short)")
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.Output()
	if err != nil {
		return []string{}
	}
	
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	var branches []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			branches = append(branches, line)
		}
	}
	return branches
}

// CreateBranch 建立新分支
func CreateBranch(path, name string) error {
	cmd := exec.Command("git", "branch", name)
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("建立分支失敗: %s", strings.TrimSpace(string(output)))
	}
	return nil
}

// SwitchBranch 切換分支
func SwitchBranch(path, name string) error {
	cmd := exec.Command("git", "checkout", name)
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("切換分支失敗: %s", strings.TrimSpace(string(output)))
	}
	return nil
}

// DeleteBranch 刪除分支
func DeleteBranch(path, name string) error {
	cmd := exec.Command("git", "branch", "-d", name)
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.CombinedOutput()
	if err != nil {
		// 如果普通刪除失敗，嘗試強制刪除
		cmd2 := exec.Command("git", "branch", "-D", name)
		hideWindow(cmd2)
		cmd2.Dir = path
		output2, err2 := cmd2.CombinedOutput()
		if err2 != nil {
			return fmt.Errorf("刪除分支失敗: %s", strings.TrimSpace(string(output2)))
		}
	}
	_ = output
	return nil
}

// MergeBranch 合併分支到目前分支
func MergeBranch(path, name string) error {
	cmd := exec.Command("git", "merge", name, "--no-edit")
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("合併失敗: %s", strings.TrimSpace(string(output)))
	}
	return nil
}

// HasMergeConflict 檢查是否有合併衝突
func HasMergeConflict(path string) bool {
	cmd := exec.Command("git", "diff", "--name-only", "--diff-filter=U")
	hideWindow(cmd)
	cmd.Dir = path
	output, _ := cmd.Output()
	return len(strings.TrimSpace(string(output))) > 0
}

// ========== 歷史紀錄 ==========

// CommitInfo 代表一個 commit 的資訊
type CommitInfo struct {
	Hash      string
	ShortHash string
	Author    string
	Date      string
	Message   string
}

// GetCommitHistory 取得 commit 歷史
func GetCommitHistory(path string, limit int) []CommitInfo {
	format := "%H|%h|%an|%ad|%s"
	cmd := exec.Command("git", "log", fmt.Sprintf("-%d", limit), "--date=short", fmt.Sprintf("--format=%s", format))
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.Output()
	if err != nil {
		return []CommitInfo{}
	}

	var commits []CommitInfo
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 5)
		if len(parts) >= 5 {
			commits = append(commits, CommitInfo{
				Hash:      parts[0],
				ShortHash: parts[1],
				Author:    parts[2],
				Date:      parts[3],
				Message:   parts[4],
			})
		}
	}
	return commits
}

// GetCommitFiles 取得某個 commit 變更的檔案
func GetCommitFiles(path, hash string) []string {
	cmd := exec.Command("git", "diff-tree", "--no-commit-id", "--name-only", "-r", hash)
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.Output()
	if err != nil {
		return []string{}
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	var files []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			files = append(files, line)
		}
	}
	return files
}

// GetFileHistory 取得單一檔案的歷史
func GetFileHistory(path, filePath string, limit int) []CommitInfo {
	format := "%H|%h|%an|%ad|%s"
	cmd := exec.Command("git", "log", fmt.Sprintf("-%d", limit), "--date=short", fmt.Sprintf("--format=%s", format), "--", filePath)
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.Output()
	if err != nil {
		return []CommitInfo{}
	}

	var commits []CommitInfo
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 5)
		if len(parts) >= 5 {
			commits = append(commits, CommitInfo{
				Hash:      parts[0],
				ShortHash: parts[1],
				Author:    parts[2],
				Date:      parts[3],
				Message:   parts[4],
			})
		}
	}
	return commits
}

// GetTrackedFiles 取得所有被追蹤的檔案
func GetTrackedFiles(path string) []string {
	cmd := exec.Command("git", "ls-files")
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.Output()
	if err != nil {
		return []string{}
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	var files []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			files = append(files, line)
		}
	}
	return files
}

// RestoreFile 還原檔案到指定版本
func RestoreFile(path, filePath, hash string) error {
	cmd := exec.Command("git", "checkout", hash, "--", filePath)
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("還原失敗: %s", strings.TrimSpace(string(output)))
	}
	return nil
}

// RevertCommit 還原到指定 commit（建立新的 revert commit）
func RevertCommit(path, hash string) error {
	cmd := exec.Command("git", "revert", hash, "--no-edit")
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("還原失敗: %s", strings.TrimSpace(string(output)))
	}
	return nil
}

// FileChange 表示一個檔案變更
type FileChange struct {
	Status   string // 狀態碼: M=修改, A=新增, D=刪除, R=重命名, C=複製, ?=未追蹤, !=忽略
	Staged   bool   // 是否已暫存
	FilePath string // 檔案路徑
}

// GetChangedFilesDetailed 取得詳細的檔案變更列表
func GetChangedFilesDetailed(path string) ([]FileChange, error) {
	cmd := exec.Command("git", "status", "--porcelain", "-uall")
	hideWindow(cmd)
	cmd.Dir = path
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("無法取得狀態: %v", err)
	}

	var changes []FileChange
	lines := strings.Split(string(output), "\n")

	for _, line := range lines {
		if len(line) < 3 {
			continue
		}

		// git status --porcelain 格式:
		// XY filename
		// X = 暫存區狀態, Y = 工作區狀態
		indexStatus := string(line[0])  // 暫存區
		workStatus := string(line[1])   // 工作區
		filePath := strings.TrimSpace(line[3:])

		// 處理重命名的情況 (格式: R  old -> new)
		if strings.Contains(filePath, " -> ") {
			parts := strings.Split(filePath, " -> ")
			if len(parts) == 2 {
				filePath = parts[1]
			}
		}

		// 已暫存的變更
		if indexStatus != " " && indexStatus != "?" {
			changes = append(changes, FileChange{
				Status:   indexStatus,
				Staged:   true,
				FilePath: filePath,
			})
		}

		// 未暫存的變更（工作區）
		if workStatus != " " {
			changes = append(changes, FileChange{
				Status:   workStatus,
				Staged:   false,
				FilePath: filePath,
			})
		}

		// 未追蹤的檔案
		if indexStatus == "?" && workStatus == "?" {
			// 移除重複（上面已經加過了），只保留未追蹤
			// 找到最後一個並更新
			if len(changes) > 0 {
				changes = changes[:len(changes)-1] // 移除工作區的
			}
			changes = append(changes, FileChange{
				Status:   "?",
				Staged:   false,
				FilePath: filePath,
			})
		}
	}

	return changes, nil
}

// GetFileDiff 取得單一檔案的差異
func GetFileDiff(repoPath, filePath string, staged bool) (string, error) {
	var cmd *exec.Cmd
	if staged {
		cmd = exec.Command("git", "diff", "--cached", "--", filePath)
	} else {
		cmd = exec.Command("git", "diff", "--", filePath)
	}
	hideWindow(cmd)
	cmd.Dir = repoPath
	output, err := cmd.Output()
	if err != nil {
		// 對於未追蹤的檔案，顯示檔案內容
		content, readErr := os.ReadFile(filepath.Join(repoPath, filePath))
		if readErr != nil {
			return "", fmt.Errorf("無法取得差異: %v", err)
		}
		return fmt.Sprintf("(新檔案)\n\n%s", string(content)), nil
	}

	if len(output) == 0 {
		return "(無變更)", nil
	}

	return string(output), nil
}

// StageFile 暫存單一檔案
func StageFile(repoPath, filePath string) error {
	cmd := exec.Command("git", "add", "--", filePath)
	hideWindow(cmd)
	cmd.Dir = repoPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("暫存失敗: %s", strings.TrimSpace(string(output)))
	}
	return nil
}

// UnstageFile 取消暫存單一檔案
func UnstageFile(repoPath, filePath string) error {
	cmd := exec.Command("git", "reset", "HEAD", "--", filePath)
	hideWindow(cmd)
	cmd.Dir = repoPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("取消暫存失敗: %s", strings.TrimSpace(string(output)))
	}
	return nil
}

// DiscardFileChanges 捨棄檔案變更
func DiscardFileChanges(repoPath, filePath string) error {
	cmd := exec.Command("git", "checkout", "--", filePath)
	hideWindow(cmd)
	cmd.Dir = repoPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("捨棄變更失敗: %s", strings.TrimSpace(string(output)))
	}
	return nil
}

// StageAll 暫存所有檔案
func StageAll(repoPath string) error {
	cmd := exec.Command("git", "add", "-A")
	hideWindow(cmd)
	cmd.Dir = repoPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("暫存全部失敗: %s", strings.TrimSpace(string(output)))
	}
	return nil
}

