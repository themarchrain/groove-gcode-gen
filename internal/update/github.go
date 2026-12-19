package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const DefaultGitHubRepository = "themarchrain/groove-gcode-gen"

type GitHubSource struct {
	Repository string
	BaseURL    string
	Client     *http.Client
}

func NewGitHubSource(repository string) *GitHubSource {
	return &GitHubSource{
		Repository: repository,
		BaseURL:    "https://api.github.com",
		Client:     &http.Client{Timeout: 6 * time.Second},
	}
}

func (s *GitHubSource) Latest(ctx context.Context) (Release, error) {
	baseURL := strings.TrimRight(s.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.github.com"
	}
	url := fmt.Sprintf("%s/repos/%s/releases/latest", baseURL, s.Repository)

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Release{}, fmt.Errorf("创建更新请求失败：%w", err)
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "GrooveCode-UpdateChecker")

	client := s.Client
	if client == nil {
		client = &http.Client{Timeout: 6 * time.Second}
	}
	response, err := client.Do(request)
	if err != nil {
		return Release{}, fmt.Errorf("请求更新信息失败：%w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("更新服务返回状态码 %d", response.StatusCode)
	}

	var release Release
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&release); err != nil {
		return Release{}, fmt.Errorf("解析更新信息失败：%w", err)
	}
	if strings.TrimSpace(release.TagName) == "" {
		return Release{}, fmt.Errorf("更新信息缺少版本号")
	}
	return release, nil
}

func (s *GitHubSource) OpenAsset(ctx context.Context, url string) (io.ReadCloser, int64, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("创建下载请求失败：%w", err)
	}
	request.Header.Set("User-Agent", "GrooveCode-UpdateChecker")
	request.Header.Set("Accept", "application/octet-stream")

	client := &http.Client{Timeout: 15 * time.Minute}
	response, err := client.Do(request)
	if err != nil {
		return nil, 0, fmt.Errorf("下载更新文件失败：%w", err)
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, 0, fmt.Errorf("下载更新文件失败，状态码 %d", response.StatusCode)
	}
	return response.Body, response.ContentLength, nil
}
