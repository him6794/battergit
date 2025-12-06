# BatterGit

> 🚀 Git 新手的智慧上手工具 — 讓你從安裝到 Push 只需按幾個按鈕

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## ✨ 特色

- 🎯 **新手友善** — 互動式導覽，一步步帶你完成設定
- ⚡ **一鍵操作** — 告別複雜的 Git 指令
- 🔧 **自動設定** — 偵測並設定 Git 使用者資訊
- 📝 **智能 .gitignore** — 依專案類型自動生成
- 🔗 **GitHub 整合** — 一鍵建立遠端 repository
- 📊 **同步建議** — 顯示 ahead/behind 狀態並給予建議

## 📦 安裝

### 從原始碼編譯

```bash
# Clone 專案
git clone https://github.com/user/battergit.git
cd battergit

# 安裝依賴
go mod tidy

# 編譯
go build -o battergit.exe .

# (可選) 安裝到 GOPATH
go install .
```

### 下載執行檔

前往 [Releases](https://github.com/user/battergit/releases) 下載適合你系統的執行檔。

## 🚀 快速開始

### 圖形化介面（推薦新手）

```bash
battergit gui
```

啟動桌面 GUI，透過點擊按鈕完成所有操作。

### 互動式 CLI 導覽

```bash
battergit
```

執行後會引導你完成：
1. ✅ 設定 Git 使用者資訊
2. ✅ 選擇專案資料夾
3. ✅ 初始化 Git
4. ✅ 生成 .gitignore
5. ✅ 連結 GitHub
6. ✅ 推送第一個 commit

### 指令模式

```bash
# 設定使用者資訊
battergit setup --name "Your Name" --email "you@example.com"

# 初始化專案（含 .gitignore）
battergit init --path ./my-project --type python

# 連結 GitHub（建立新 repo）
battergit remote --token YOUR_TOKEN --repo my-project --private

# 連結 GitHub（現有 repo）
battergit remote --url https://github.com/user/repo.git

# 一鍵 Commit + Push
battergit push --message "feat: 新增功能"

# 檢查狀態與同步建議
battergit status

# 同步遠端變更
battergit sync
```

## 📖 指令說明

| 指令 | 說明 |
|------|------|
| `battergit gui` | 啟動圖形化介面 |
| `battergit` | 啟動互動式 CLI 導覽 |
| `battergit setup` | 設定 Git 使用者資訊 |
| `battergit init` | 初始化 Git 專案 |
| `battergit remote` | 設定或建立 GitHub 遠端 |
| `battergit push` | 一鍵 Commit + Push |
| `battergit status` | 檢查專案狀態與同步建議 |
| `battergit sync` | 同步遠端變更 |

## 🔧 設定

### GitHub Personal Access Token

1. 前往 [GitHub Settings > Developer settings > Personal access tokens](https://github.com/settings/tokens)
2. 點擊 "Generate new token (classic)"
3. 勾選 `repo` 權限
4. 複製產生的 token

```bash
# 使用 token 建立 repo
battergit remote --token ghp_xxxxxxxxxxxx --repo my-project
```

## 📁 專案結構

```
battergit/
├── main.go              # 程式入口
├── go.mod               # Go modules
├── cmd/                 # CLI 指令
│   ├── root.go          # 根指令
│   ├── wizard.go        # 互動式導覽
│   ├── gui.go           # GUI 啟動指令
│   ├── setup.go         # setup 指令
│   ├── init.go          # init 指令
│   ├── remote.go        # remote 指令
│   ├── push.go          # push 指令
│   ├── status.go        # status 指令
│   └── sync.go          # sync 指令
├── gui/                 # 圖形化介面
│   ├── app.go           # 主應用程式
│   ├── home.go          # 首頁
│   ├── setup.go         # Git 設定畫面
│   ├── project.go       # 專案管理畫面
│   ├── github.go        # GitHub 連結畫面
│   ├── push.go          # 推送畫面
│   └── status.go        # 狀態檢查畫面
├── pkg/                 # 核心套件
│   ├── config/          # Git 設定操作
│   ├── gitops/          # Git 操作封裝
│   ├── github/          # GitHub API
│   └── ignore/          # .gitignore 模板
└── docs/                # 文件
    └── PROJECT_PLAN.md  # 產品計畫書
```

## 🛠 技術棧

- **語言**: Go 1.21+
- **CLI 框架**: [Cobra](https://github.com/spf13/cobra)
- **GUI 框架**: [Fyne](https://fyne.io/) v2.4
- **GitHub API**: [go-github](https://github.com/google/go-github)
- **OAuth2**: [golang.org/x/oauth2](https://pkg.go.dev/golang.org/x/oauth2)

## 🖼 截圖

啟動 GUI 後，你會看到：

- **首頁** — 功能總覽與快速開始
- **Git 設定** — 偵測並設定 user.name / email
- **專案管理** — 選擇資料夾、初始化、生成 .gitignore
- **GitHub 連結** — 建立或連結遠端 Repository
- **推送變更** — 一鍵 Commit + Push
- **狀態檢查** — 檢視同步狀態與建議

## 🗺 Roadmap

- [x] 互動式 CLI 導覽
- [x] Git 設定偵測與設定
- [x] 專案初始化
- [x] .gitignore 生成器
- [x] GitHub 遠端連結
- [x] 一鍵 Commit + Push
- [x] 同步狀態檢測
- [x] GUI 介面 (Fyne)
- [ ] 衝突可視化編輯器
- [ ] 分支圖視覺化
- [ ] 多語言支援
- [ ] 自動更新功能

## 📄 License

MIT License - 詳見 [LICENSE](LICENSE)

## 🤝 Contributing

歡迎提交 Issue 和 Pull Request！

```bash
# Fork 後 clone
git clone https://github.com/YOUR_USERNAME/battergit.git

# 建立功能分支
git checkout -b feature/amazing-feature

# 提交變更
git commit -m 'feat: add amazing feature'

# 推送
git push origin feature/amazing-feature

# 開 Pull Request
```
