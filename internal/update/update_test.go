package update

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type stubSource struct {
	release Release
	err     error
	assets  map[string][]byte
}

func (s stubSource) Latest(context.Context) (Release, error) {
	return s.release, s.err
}

func (s stubSource) OpenAsset(_ context.Context, url string) (io.ReadCloser, int64, error) {
	data, ok := s.assets[url]
	if !ok {
		return nil, 0, errors.New("asset not found")
	}
	return io.NopCloser(bytes.NewReader(data)), int64(len(data)), nil
}

func TestCheckReportsNewerReleaseAndInstallerAsset(t *testing.T) {
	source := stubSource{
		release: Release{
			TagName: "v0.0.2",
			Name:    "GrooveCode 0.0.2",
			Body:    "修复若干问题\n优化交互",
			HTMLURL: "https://github.com/themarchrain/groove-gcode-gen/releases/tag/v0.0.2",
			Assets: []Asset{
				{Name: "GrooveCode-0.0.2-amd64-installer.exe", BrowserDownloadURL: "https://example.com/installer.exe"},
				{Name: "GrooveCode-0.0.2-arm64-installer.exe", BrowserDownloadURL: "https://example.com/arm64.exe"},
			},
		},
	}

	info, err := Check(context.Background(), source, "0.0.1")
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if !info.Available {
		t.Fatal("Available = false, want true")
	}
	if info.CurrentVersion != "0.0.1" || info.LatestVersion != "0.0.2" {
		t.Fatalf("versions = %q -> %q, want 0.0.1 -> 0.0.2", info.CurrentVersion, info.LatestVersion)
	}
	if info.DownloadURL != "https://example.com/installer.exe" {
		t.Fatalf("DownloadURL = %q, want amd64 installer asset", info.DownloadURL)
	}
	if info.ReleaseNotes != "修复若干问题\n优化交互" {
		t.Fatalf("ReleaseNotes = %q", info.ReleaseNotes)
	}
}

func TestCheckDoesNotReportSameOrOlderVersion(t *testing.T) {
	cases := []struct {
		name    string
		current string
		latest  string
	}{
		{name: "same", current: "0.0.1", latest: "v0.0.1"},
		{name: "older", current: "0.2.0", latest: "0.1.9"},
		{name: "invalid latest", current: "0.0.1", latest: "nightly"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			info, err := Check(context.Background(), stubSource{release: Release{TagName: tc.latest}}, tc.current)
			if err != nil {
				t.Fatalf("Check() error = %v", err)
			}
			if info.Available {
				t.Fatalf("Available = true for %q vs %q", tc.current, tc.latest)
			}
		})
	}
}

func TestCheckFallsBackToReleasePageWhenNoInstallerAsset(t *testing.T) {
	source := stubSource{
		release: Release{
			TagName: "0.0.2",
			HTMLURL: "https://example.com/release",
		},
	}
	info, err := Check(context.Background(), source, "0.0.1")
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if info.DownloadURL != "" {
		t.Fatalf("DownloadURL = %q, want empty", info.DownloadURL)
	}
	if info.ReleaseURL != "https://example.com/release" {
		t.Fatalf("ReleaseURL = %q", info.ReleaseURL)
	}
}

func TestCheckPropagatesSourceError(t *testing.T) {
	if _, err := Check(context.Background(), stubSource{err: http.ErrHandlerTimeout}, "0.0.1"); err == nil {
		t.Fatal("Check() error = nil, want source error")
	}
}

func TestGitHubSourceFetchesLatestRelease(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/repos/themarchrain/groove-gcode-gen/releases/latest" {
			t.Fatalf("request path = %q", request.URL.Path)
		}
		if request.Header.Get("User-Agent") == "" {
			t.Fatal("missing User-Agent header")
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"tag_name":"v0.0.2","name":"Release","body":"Notes","html_url":"https://example.com/r","assets":[]}`))
	}))
	defer server.Close()

	source := &GitHubSource{
		Repository: DefaultGitHubRepository,
		BaseURL:    server.URL,
		Client:     server.Client(),
	}
	release, err := source.Latest(context.Background())
	if err != nil {
		t.Fatalf("Latest() error = %v", err)
	}
	if release.TagName != "v0.0.2" || release.Name != "Release" || release.Body != "Notes" {
		t.Fatalf("Latest() = %#v", release)
	}
}

func TestGitHubSourceRejectsNonOKStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		http.NotFound(writer, request)
	}))
	defer server.Close()

	source := &GitHubSource{Repository: DefaultGitHubRepository, BaseURL: server.URL, Client: server.Client()}
	_, err := source.Latest(context.Background())
	if err == nil {
		t.Fatal("Latest() error = nil, want status error")
	}
	if !strings.Contains(err.Error(), "404") {
		t.Fatalf("error = %q, want status code 404", err.Error())
	}
}
