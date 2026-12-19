package update

import (
	"context"
	"io"
	"strconv"
	"strings"
)

type Release struct {
	TagName string  `json:"tag_name"`
	Name    string  `json:"name"`
	Body    string  `json:"body"`
	HTMLURL string  `json:"html_url"`
	Assets  []Asset `json:"assets"`
}

type Asset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type Info struct {
	Available      bool   `json:"available"`
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	ReleaseName    string `json:"releaseName"`
	ReleaseNotes   string `json:"releaseNotes"`
	ReleaseURL     string `json:"releaseUrl"`
	DownloadURL    string `json:"downloadUrl"`
}

type Provider string

const (
	ProviderGitee  Provider = "gitee"
	ProviderGitHub Provider = "github"

	// DefaultProvider 默认更新渠道开关（保留 GitHub 实现，默认走 Gitee）
	DefaultProvider Provider = ProviderGitee
)

func NewDefaultSource() Source {
	switch DefaultProvider {
	case ProviderGitHub:
		return NewGitHubSource(DefaultGitHubRepository)
	default:
		return NewGiteeSource(DefaultGiteeRepository)
	}
}

type Source interface {
	Latest(ctx context.Context) (Release, error)
	OpenAsset(ctx context.Context, url string) (io.ReadCloser, int64, error)
}

func Check(ctx context.Context, source Source, currentVersion string) (Info, error) {
	release, err := source.Latest(ctx)
	if err != nil {
		return Info{}, err
	}

	info := Info{
		CurrentVersion: cleanVersion(currentVersion),
		LatestVersion:  cleanVersion(release.TagName),
		ReleaseName:    strings.TrimSpace(release.Name),
		ReleaseNotes:   strings.TrimSpace(release.Body),
		ReleaseURL:     release.HTMLURL,
		DownloadURL:    installerAssetURL(release.Assets),
	}
	if newer, ok := isNewer(currentVersion, release.TagName); ok && newer {
		info.Available = true
	}
	return info, nil
}

func cleanVersion(version string) string {
	version = strings.TrimSpace(version)
	version = strings.TrimPrefix(version, "v")
	version = strings.TrimPrefix(version, "V")
	return version
}

func parseVersion(version string) ([3]int, bool) {
	version = cleanVersion(version)
	if index := strings.IndexAny(version, "-+"); index >= 0 {
		version = version[:index]
	}
	if version == "" {
		return [3]int{}, false
	}

	parts := strings.Split(version, ".")
	if len(parts) > 3 {
		return [3]int{}, false
	}

	var result [3]int
	for index, part := range parts {
		if part == "" {
			return [3]int{}, false
		}
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return [3]int{}, false
		}
		result[index] = number
	}
	return result, true
}

func isNewer(currentVersion, latestVersion string) (bool, bool) {
	current, currentOK := parseVersion(currentVersion)
	latest, latestOK := parseVersion(latestVersion)
	if !currentOK || !latestOK {
		return false, false
	}
	for index := range current {
		if latest[index] != current[index] {
			return latest[index] > current[index], true
		}
	}
	return false, true
}

func selectInstallerAsset(assets []Asset) (Asset, bool) {
	for _, asset := range assets {
		lowerName := strings.ToLower(asset.Name)
		if strings.HasSuffix(lowerName, ".exe") && strings.Contains(lowerName, "installer") && strings.Contains(lowerName, "amd64") {
			return asset, true
		}
	}
	for _, asset := range assets {
		lowerName := strings.ToLower(asset.Name)
		if strings.HasSuffix(lowerName, ".exe") && strings.Contains(lowerName, "installer") {
			return asset, true
		}
	}
	return Asset{}, false
}

func installerAssetURL(assets []Asset) string {
	asset, ok := selectInstallerAsset(assets)
	if !ok {
		return ""
	}
	return asset.BrowserDownloadURL
}
