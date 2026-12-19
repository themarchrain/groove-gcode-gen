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

const DefaultGiteeRepository = "liyihan11/groove-gcode-gen"

type GiteeSource struct {
	Repository string
	BaseURL    string
	Client     *http.Client
}

type giteeRelease struct {
	ID      int64        `json:"id"`
	TagName string       `json:"tag_name"`
	Name    string       `json:"name"`
	Body    string       `json:"body"`
	HTMLURL string       `json:"html_url"`
	Assets  []giteeAsset `json:"assets"`
}

type giteeAsset struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

func NewGiteeSource(repository string) *GiteeSource {
	return &GiteeSource{
		Repository: repository,
		BaseURL:    "https://gitee.com",
		Client:     &http.Client{Timeout: 6 * time.Second},
	}
}

func (s *GiteeSource) baseURL() string {
	base := strings.TrimRight(s.BaseURL, "/")
	if base == "" {
		return "https://gitee.com"
	}
	return base
}

func (s *GiteeSource) httpClient() *http.Client {
	if s.Client != nil {
		return s.Client
	}
	return &http.Client{Timeout: 6 * time.Second}
}

func (s *GiteeSource) Latest(ctx context.Context) (Release, error) {
	base := s.baseURL()
	url := fmt.Sprintf("%s/api/v5/repos/%s/releases/latest", base, s.Repository)

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Release{}, fmt.Errorf("创建更新请求失败：%w", err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "GrooveCode-UpdateChecker")

	response, err := s.httpClient().Do(request)
	if err != nil {
		return Release{}, fmt.Errorf("请求更新信息失败：%w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("更新服务返回状态码 %d", response.StatusCode)
	}

	var raw giteeRelease
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&raw); err != nil {
		return Release{}, fmt.Errorf("解析更新信息失败：%w", err)
	}
	if strings.TrimSpace(raw.TagName) == "" {
		return Release{}, fmt.Errorf("更新信息缺少版本号")
	}

	assets := convertGiteeAssets(raw.Assets, base, s.Repository, raw.ID)
	if len(assets) == 0 && raw.ID > 0 {
		if fetched, err := s.fetchAttachFiles(ctx, base, raw.ID); err == nil {
			assets = fetched
		}
	}

	htmlURL := raw.HTMLURL
	if strings.TrimSpace(htmlURL) == "" {
		htmlURL = fmt.Sprintf("%s/%s/releases/tag/%s", base, s.Repository, raw.TagName)
	}

	return Release{
		TagName: raw.TagName,
		Name:    raw.Name,
		Body:    raw.Body,
		HTMLURL: htmlURL,
		Assets:  assets,
	}, nil
}

func (s *GiteeSource) fetchAttachFiles(ctx context.Context, base string, releaseID int64) ([]Asset, error) {
	url := fmt.Sprintf("%s/api/v5/repos/%s/releases/%d/attach_files", base, s.Repository, releaseID)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "GrooveCode-UpdateChecker")

	response, err := s.httpClient().Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取附件列表返回状态码 %d", response.StatusCode)
	}

	var raw []giteeAsset
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&raw); err != nil {
		return nil, err
	}
	return convertGiteeAssets(raw, base, s.Repository, releaseID), nil
}

func convertGiteeAssets(raw []giteeAsset, base, repo string, releaseID int64) []Asset {
	assets := make([]Asset, 0, len(raw))
	for _, item := range raw {
		if strings.TrimSpace(item.Name) == "" {
			continue
		}
		downloadURL := strings.TrimSpace(item.BrowserDownloadURL)
		if downloadURL == "" && releaseID > 0 && item.ID > 0 {
			downloadURL = fmt.Sprintf("%s/api/v5/repos/%s/releases/%d/attach_files/%d/download", base, repo, releaseID, item.ID)
		}
		if downloadURL == "" {
			continue
		}
		assets = append(assets, Asset{
			Name:               item.Name,
			BrowserDownloadURL: downloadURL,
		})
	}
	return assets
}

func (s *GiteeSource) OpenAsset(ctx context.Context, url string) (io.ReadCloser, int64, error) {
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
