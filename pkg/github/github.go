package github

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/go-github/v57/github"
	"golang.org/x/oauth2"
)

// CreateRepo 在 GitHub 上建立新的 repository
func CreateRepo(token, repoName string, private bool) (string, error) {
	ctx := context.Background()

	// 建立 OAuth2 client
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	tc := oauth2.NewClient(ctx, ts)

	// 建立 GitHub client
	client := github.NewClient(tc)

	// 建立 repository
	repo := &github.Repository{
		Name:    github.String(repoName),
		Private: github.Bool(private),
	}

	createdRepo, _, err := client.Repositories.Create(ctx, "", repo)
	if err != nil {
		errStr := err.Error()
		// 檢查是否是名稱已存在
		if strings.Contains(errStr, "422") && strings.Contains(errStr, "name") {
			return "", fmt.Errorf("Repository 名稱「%s」已存在，請換一個名稱", repoName)
		}
		// 檢查是否是 token 無效
		if strings.Contains(errStr, "401") {
			return "", fmt.Errorf("Token 無效或已過期，請重新建立 Token")
		}
		// 檢查是否是權限不足
		if strings.Contains(errStr, "403") {
			return "", fmt.Errorf("Token 權限不足，請確保有勾選 repo 權限")
		}
		return "", fmt.Errorf("建立失敗：%v", err)
	}

	return createdRepo.GetCloneURL(), nil
}

// GetRepoURL 取得現有 repo 的 URL（如果存在）
func GetRepoURL(token, repoName string) (string, error) {
	ctx := context.Background()

	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	tc := oauth2.NewClient(ctx, ts)

	client := github.NewClient(tc)

	// 先取得使用者名稱
	user, _, err := client.Users.Get(ctx, "")
	if err != nil {
		return "", err
	}

	// 嘗試取得 repo
	repo, _, err := client.Repositories.Get(ctx, user.GetLogin(), repoName)
	if err != nil {
		return "", err
	}

	return repo.GetCloneURL(), nil
}

// GetUser 取得目前登入的使用者資訊
func GetUser(token string) (string, error) {
	ctx := context.Background()

	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	tc := oauth2.NewClient(ctx, ts)

	client := github.NewClient(tc)

	user, _, err := client.Users.Get(ctx, "")
	if err != nil {
		return "", fmt.Errorf("無法取得使用者資訊: %w", err)
	}

	return user.GetLogin(), nil
}

// ListRepos 列出使用者的所有 repository
func ListRepos(token string) ([]string, error) {
	ctx := context.Background()

	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	tc := oauth2.NewClient(ctx, ts)

	client := github.NewClient(tc)

	repos, _, err := client.Repositories.List(ctx, "", &github.RepositoryListOptions{
		Sort: "updated",
	})
	if err != nil {
		return nil, fmt.Errorf("無法列出 repositories: %w", err)
	}

	var names []string
	for _, repo := range repos {
		names = append(names, repo.GetFullName())
	}

	return names, nil
}

// ValidateToken 驗證 token 是否有效
func ValidateToken(token string) bool {
	_, err := GetUser(token)
	return err == nil
}
