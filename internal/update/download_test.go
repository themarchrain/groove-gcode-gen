package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testInstallerName = "GrooveCode-0.0.2-amd64-installer.exe"

func TestPrepareDownloadsVerifiesAndRenamesInstaller(t *testing.T) {
	payload := []byte("fake-installer-binary")
	sum := sha256.Sum256(payload)
	checksumLine := hex.EncodeToString(sum[:]) + "  " + testInstallerName + "\n"

	source := stubSource{
		release: Release{
			TagName: "v0.0.2",
			Assets: []Asset{
				{Name: testInstallerName, BrowserDownloadURL: "https://example.test/installer.exe"},
				{Name: "SHA256SUMS.txt", BrowserDownloadURL: "https://example.test/SHA256SUMS.txt"},
			},
		},
		assets: map[string][]byte{
			"https://example.test/installer.exe":  payload,
			"https://example.test/SHA256SUMS.txt": []byte(checksumLine),
		},
	}

	destDir := filepath.Join(t.TempDir(), "updates")
	var progresses []Progress
	prepared, err := Prepare(context.Background(), source, "0.0.1", destDir, func(progress Progress) {
		progresses = append(progresses, progress)
	})
	if err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}
	if prepared.Version != "0.0.2" {
		t.Fatalf("Version = %q, want 0.0.2", prepared.Version)
	}
	if filepath.Base(prepared.InstallerPath) != testInstallerName {
		t.Fatalf("InstallerPath = %q, want %q", prepared.InstallerPath, testInstallerName)
	}
	data, err := os.ReadFile(prepared.InstallerPath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(data) != string(payload) {
		t.Fatalf("downloaded content = %q, want %q", data, payload)
	}
	if _, err := os.Stat(prepared.InstallerPath + ".part"); !os.IsNotExist(err) {
		t.Fatalf("part file still exists: err=%v", err)
	}
	if len(progresses) == 0 {
		t.Fatal("progress callback was not called")
	}
	last := progresses[len(progresses)-1]
	if last.Percent != 100 || last.Downloaded != int64(len(payload)) {
		t.Fatalf("last progress = %#v", last)
	}
}

func TestPrepareRejectsChecksumMismatch(t *testing.T) {
	source := stubSource{
		release: Release{
			TagName: "v0.0.2",
			Assets: []Asset{
				{Name: testInstallerName, BrowserDownloadURL: "https://example.test/installer.exe"},
				{Name: "SHA256SUMS.txt", BrowserDownloadURL: "https://example.test/SHA256SUMS.txt"},
			},
		},
		assets: map[string][]byte{
			"https://example.test/installer.exe":  []byte("tampered-installer"),
			"https://example.test/SHA256SUMS.txt": []byte(strings.Repeat("0", 64) + "  " + testInstallerName + "\n"),
		},
	}

	destDir := filepath.Join(t.TempDir(), "updates")
	_, err := Prepare(context.Background(), source, "0.0.1", destDir, nil)
	if err == nil || !strings.Contains(err.Error(), "校验失败") {
		t.Fatalf("Prepare() error = %v, want checksum error", err)
	}
	assertNoUpdateFiles(t, destDir)
}

func TestPrepareRejectsMissingChecksumEntry(t *testing.T) {
	source := stubSource{
		release: Release{
			TagName: "v0.0.2",
			Assets: []Asset{
				{Name: testInstallerName, BrowserDownloadURL: "https://example.test/installer.exe"},
				{Name: "SHA256SUMS.txt", BrowserDownloadURL: "https://example.test/SHA256SUMS.txt"},
			},
		},
		assets: map[string][]byte{
			"https://example.test/installer.exe":  []byte("installer"),
			"https://example.test/SHA256SUMS.txt": []byte(strings.Repeat("a", 64) + "  Other.exe\n"),
		},
	}
	destDir := filepath.Join(t.TempDir(), "updates")
	if _, err := Prepare(context.Background(), source, "0.0.1", destDir, nil); err == nil {
		t.Fatal("Prepare() error = nil, want missing checksum entry error")
	}
	assertNoUpdateFiles(t, destDir)
}

func TestPrepareReturnsNoUpdateError(t *testing.T) {
	source := stubSource{release: Release{TagName: "v0.0.1"}}
	_, err := Prepare(context.Background(), source, "0.0.1", filepath.Join(t.TempDir(), "updates"), nil)
	if !errors.Is(err, ErrNoUpdate) {
		t.Fatalf("Prepare() error = %v, want ErrNoUpdate", err)
	}
}

func TestPrepareRejectsMissingChecksumAsset(t *testing.T) {
	source := stubSource{
		release: Release{
			TagName: "v0.0.2",
			Assets: []Asset{
				{Name: testInstallerName, BrowserDownloadURL: "https://example.test/installer.exe"},
			},
		},
		assets: map[string][]byte{
			"https://example.test/installer.exe": []byte("installer-without-checksum"),
		},
	}

	destDir := filepath.Join(t.TempDir(), "updates")
	_, err := Prepare(context.Background(), source, "0.0.1", destDir, nil)
	if err == nil || !strings.Contains(err.Error(), "SHA256SUMS.txt") {
		t.Fatalf("Prepare() error = %v, want missing SHA256SUMS.txt error", err)
	}
	assertNoUpdateFiles(t, destDir)
}

func TestPrepareRejectsMalformedChecksumValue(t *testing.T) {
	source := stubSource{
		release: Release{
			TagName: "v0.0.2",
			Assets: []Asset{
				{Name: testInstallerName, BrowserDownloadURL: "https://example.test/installer.exe"},
				{Name: "SHA256SUMS.txt", BrowserDownloadURL: "https://example.test/SHA256SUMS.txt"},
			},
		},
		assets: map[string][]byte{
			"https://example.test/installer.exe":  []byte("installer"),
			"https://example.test/SHA256SUMS.txt": []byte("not-a-sha256  " + testInstallerName + "\n"),
		},
	}

	destDir := filepath.Join(t.TempDir(), "updates")
	_, err := Prepare(context.Background(), source, "0.0.1", destDir, nil)
	if err == nil || !strings.Contains(err.Error(), "校验文件格式无效") {
		t.Fatalf("Prepare() error = %v, want malformed checksum error", err)
	}
	assertNoUpdateFiles(t, destDir)
}

func assertNoUpdateFiles(t *testing.T, destDir string) {
	t.Helper()
	entries, err := os.ReadDir(destDir)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("destDir entries = %v, want no leftover files", entries)
	}
}

func TestGitHubSourceOpenAsset(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/download/installer.exe" {
			http.NotFound(writer, request)
			return
		}
		_, _ = writer.Write([]byte("asset-body"))
	}))
	defer server.Close()

	source := &GitHubSource{Repository: DefaultGitHubRepository, BaseURL: server.URL, Client: server.Client()}
	body, total, err := source.OpenAsset(context.Background(), server.URL+"/download/installer.exe")
	if err != nil {
		t.Fatalf("OpenAsset() error = %v", err)
	}
	defer body.Close()
	data, err := io.ReadAll(body)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	if string(data) != "asset-body" || total != int64(len("asset-body")) {
		t.Fatalf("OpenAsset() = %q, total %d", data, total)
	}
}

func TestGitHubSourceOpenAssetRejectsNonOKStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		http.NotFound(writer, request)
	}))
	defer server.Close()

	source := &GitHubSource{Repository: DefaultGitHubRepository, BaseURL: server.URL, Client: server.Client()}
	if _, _, err := source.OpenAsset(context.Background(), server.URL+"/download/missing.exe"); err == nil {
		t.Fatal("OpenAsset() error = nil, want status error")
	}
}
