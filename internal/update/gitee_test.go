package update

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(req *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestDefaultProviderIsGitee(t *testing.T) {
	if DefaultProvider != ProviderGitee {
		t.Fatalf("DefaultProvider = %q, want %q", DefaultProvider, ProviderGitee)
	}
	source, ok := NewDefaultSource().(*GiteeSource)
	if !ok {
		t.Fatalf("NewDefaultSource() type = %T, want *GiteeSource", NewDefaultSource())
	}
	if source.Repository != DefaultGiteeRepository {
		t.Fatalf("Repository = %q, want %q", source.Repository, DefaultGiteeRepository)
	}
}

func TestGiteeSourceLatestWithInlineAssets(t *testing.T) {
	var requestedURL string
	source := &GiteeSource{
		Repository: "liyihan11/groove-gcode-gen",
		BaseURL:    "https://gitee.test",
		Client: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				requestedURL = req.URL.String()
				return jsonResponse(http.StatusOK, `{
					"id": 42,
					"tag_name": "v0.0.2",
					"name": "GrooveCode v0.0.2",
					"body": "修复若干问题",
					"assets": [
						{"name": "GrooveCode-0.0.2-amd64-installer.exe", "browser_download_url": "https://gitee.test/download/installer.exe"}
					]
				}`), nil
			}),
		},
	}

	release, err := source.Latest(context.Background())
	if err != nil {
		t.Fatalf("Latest() error = %v", err)
	}
	wantURL := "https://gitee.test/api/v5/repos/liyihan11/groove-gcode-gen/releases/latest"
	if requestedURL != wantURL {
		t.Fatalf("requested URL = %q, want %q", requestedURL, wantURL)
	}
	if release.TagName != "v0.0.2" {
		t.Fatalf("TagName = %q, want v0.0.2", release.TagName)
	}
	if release.HTMLURL != "https://gitee.test/liyihan11/groove-gcode-gen/releases/tag/v0.0.2" {
		t.Fatalf("HTMLURL = %q", release.HTMLURL)
	}
	if len(release.Assets) != 1 || release.Assets[0].BrowserDownloadURL != "https://gitee.test/download/installer.exe" {
		t.Fatalf("Assets = %#v", release.Assets)
	}
}

func TestGiteeSourceLatestFallsBackToAttachFiles(t *testing.T) {
	var urls []string
	source := &GiteeSource{
		Repository: "liyihan11/groove-gcode-gen",
		BaseURL:    "https://gitee.test",
		Client: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				urls = append(urls, req.URL.String())
				if strings.HasSuffix(req.URL.Path, "/releases/latest") {
					return jsonResponse(http.StatusOK, `{
						"id": 99,
						"tag_name": "v0.0.3",
						"name": "v0.0.3"
					}`), nil
				}
				return jsonResponse(http.StatusOK, `[
					{"id": 7, "name": "GrooveCode-0.0.3-amd64-installer.exe"},
					{"id": 8, "name": "SHA256SUMS.txt", "browser_download_url": "https://gitee.test/custom/SHA256SUMS.txt"}
				]`), nil
			}),
		},
	}

	release, err := source.Latest(context.Background())
	if err != nil {
		t.Fatalf("Latest() error = %v", err)
	}
	if len(urls) != 2 || urls[1] != "https://gitee.test/api/v5/repos/liyihan11/groove-gcode-gen/releases/99/attach_files" {
		t.Fatalf("unexpected request urls: %#v", urls)
	}
	if len(release.Assets) != 2 {
		t.Fatalf("len(Assets) = %d, want 2", len(release.Assets))
	}
	wantInstallerURL := "https://gitee.test/api/v5/repos/liyihan11/groove-gcode-gen/releases/99/attach_files/7/download"
	if release.Assets[0].BrowserDownloadURL != wantInstallerURL {
		t.Fatalf("installer URL = %q, want %q", release.Assets[0].BrowserDownloadURL, wantInstallerURL)
	}
	if release.Assets[1].BrowserDownloadURL != "https://gitee.test/custom/SHA256SUMS.txt" {
		t.Fatalf("checksum URL = %q", release.Assets[1].BrowserDownloadURL)
	}
}

func TestGiteeSourceLatestRejectsNonOKStatus(t *testing.T) {
	source := &GiteeSource{
		Repository: "liyihan11/groove-gcode-gen",
		BaseURL:    "https://gitee.test",
		Client: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				return jsonResponse(http.StatusNotFound, `{}`), nil
			}),
		},
	}

	_, err := source.Latest(context.Background())
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("Latest() error = %v, want status code 404", err)
	}
}
