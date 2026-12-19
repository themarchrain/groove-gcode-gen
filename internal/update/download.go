package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var ErrNoUpdate = errors.New("当前已是最新版本")

type Progress struct {
	Downloaded int64 `json:"downloaded"`
	Total      int64 `json:"total"`
	Percent    int   `json:"percent"`
}

type PreparedUpdate struct {
	Version       string
	InstallerPath string
	InstallerName string
}

func Prepare(ctx context.Context, source Source, currentVersion, destDir string, onProgress func(Progress)) (PreparedUpdate, error) {
	release, err := source.Latest(ctx)
	if err != nil {
		return PreparedUpdate{}, err
	}
	newer, ok := isNewer(currentVersion, release.TagName)
	if !ok {
		return PreparedUpdate{}, fmt.Errorf("无法识别最新版本号：%s", release.TagName)
	}
	if !newer {
		return PreparedUpdate{}, ErrNoUpdate
	}
	installer, ok := selectInstallerAsset(release.Assets)
	if !ok {
		return PreparedUpdate{}, fmt.Errorf("未找到适用于当前系统的安装包")
	}

	installerName := filepath.Base(strings.ReplaceAll(installer.Name, "\\", "/"))
	if installerName == "" || installerName == "." || installerName == ".." {
		return PreparedUpdate{}, fmt.Errorf("安装包文件名无效")
	}

	checksumURL := checksumAssetURL(release.Assets)
	if checksumURL == "" {
		return PreparedUpdate{}, fmt.Errorf("更新发布缺少 SHA256SUMS.txt，无法校验安装包完整性")
	}
	expectedHash, err := fetchExpectedHash(ctx, source, checksumURL, installerName)
	if err != nil {
		return PreparedUpdate{}, err
	}

	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return PreparedUpdate{}, fmt.Errorf("创建更新目录失败：%w", err)
	}
	removeExistingFiles(destDir)

	targetPath := filepath.Join(destDir, installerName)
	partPath := targetPath + ".part"

	body, total, err := source.OpenAsset(ctx, installer.BrowserDownloadURL)
	if err != nil {
		return PreparedUpdate{}, err
	}
	defer body.Close()

	file, err := os.Create(partPath)
	if err != nil {
		return PreparedUpdate{}, fmt.Errorf("创建更新文件失败：%w", err)
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = file.Close()
			_ = os.Remove(partPath)
		}
	}()

	hasher := sha256.New()
	buffer := make([]byte, 32*1024)
	var downloaded int64
	lastPercent := -2
	for {
		n, readErr := body.Read(buffer)
		if n > 0 {
			if _, err := file.Write(buffer[:n]); err != nil {
				return PreparedUpdate{}, fmt.Errorf("写入更新文件失败：%w", err)
			}
			_, _ = hasher.Write(buffer[:n])
			downloaded += int64(n)
			if onProgress != nil {
				percent := -1
				if total > 0 {
					percent = int(downloaded * 100 / total)
					if percent > 100 {
						percent = 100
					}
				}
				if percent != lastPercent {
					lastPercent = percent
					onProgress(Progress{Downloaded: downloaded, Total: total, Percent: percent})
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return PreparedUpdate{}, fmt.Errorf("下载更新失败：%w", readErr)
		}
	}
	if err := file.Close(); err != nil {
		return PreparedUpdate{}, fmt.Errorf("保存更新文件失败：%w", err)
	}

	actualHash := hex.EncodeToString(hasher.Sum(nil))
	if !strings.EqualFold(actualHash, expectedHash) {
		return PreparedUpdate{}, fmt.Errorf("更新安装包校验失败")
	}
	if onProgress != nil && lastPercent != 100 {
		emitTotal := total
		if emitTotal <= 0 {
			emitTotal = downloaded
		}
		onProgress(Progress{Downloaded: downloaded, Total: emitTotal, Percent: 100})
	}

	if err := os.Remove(targetPath); err != nil && !os.IsNotExist(err) {
		return PreparedUpdate{}, fmt.Errorf("清理旧更新文件失败：%w", err)
	}
	if err := os.Rename(partPath, targetPath); err != nil {
		return PreparedUpdate{}, fmt.Errorf("保存更新文件失败：%w", err)
	}
	cleanup = false

	return PreparedUpdate{
		Version:       cleanVersion(release.TagName),
		InstallerPath: targetPath,
		InstallerName: installerName,
	}, nil
}

func checksumAssetURL(assets []Asset) string {
	for _, asset := range assets {
		if strings.EqualFold(asset.Name, "SHA256SUMS.txt") {
			return asset.BrowserDownloadURL
		}
	}
	return ""
}

func fetchExpectedHash(ctx context.Context, source Source, url, installerName string) (string, error) {
	body, _, err := source.OpenAsset(ctx, url)
	if err != nil {
		return "", fmt.Errorf("下载校验文件失败：%w", err)
	}
	defer body.Close()

	data, err := io.ReadAll(io.LimitReader(body, 64*1024))
	if err != nil {
		return "", fmt.Errorf("读取校验文件失败：%w", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		name := filepath.Base(strings.ReplaceAll(strings.TrimPrefix(fields[1], "*"), "\\", "/"))
		if name != installerName {
			continue
		}
		hash := strings.ToLower(fields[0])
		if len(hash) != 64 {
			return "", fmt.Errorf("校验文件格式无效")
		}
		if _, err := hex.DecodeString(hash); err != nil {
			return "", fmt.Errorf("校验文件格式无效")
		}
		return hash, nil
	}
	return "", fmt.Errorf("校验文件中缺少安装包校验值")
}

func removeExistingFiles(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		_ = os.Remove(filepath.Join(dir, entry.Name()))
	}
}
