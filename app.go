package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"groove-gcode-gen/internal/cam"
	"groove-gcode-gen/internal/config"
	"groove-gcode-gen/internal/model"
	"groove-gcode-gen/internal/update"
)

type App struct {
	ctx context.Context
}

var (
	saveFileDialog   = wailsruntime.SaveFileDialog
	loadUIState      = config.LoadUIState
	saveUIState      = config.SaveUIState
	windowUnminimise = wailsruntime.WindowUnminimise
	windowShow       = wailsruntime.WindowShow
)

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) showMainWindow() {
	if a.ctx == nil {
		return
	}
	windowUnminimise(a.ctx)
	windowShow(a.ctx)
}

// Calculate 校验参数并生成刀路与 G 代码
func (a *App) Calculate(params model.GrooveParams) model.CalculateResult {
	return cam.Calculate(params)
}

// ExportGCode 调起原生保存对话框并写入 CRLF 纯文本 G 代码。
func (a *App) ExportGCode(gcodeText string, defaultName string) (string, error) {
	if strings.TrimSpace(gcodeText) == "" {
		return "", fmt.Errorf("没有可导出的 G 代码")
	}
	if strings.TrimSpace(defaultName) == "" {
		defaultName = "groove_gcode.nc"
	}
	if a.ctx == nil {
		return "", fmt.Errorf("应用上下文尚未初始化，无法打开保存对话框")
	}

	state, stateErr := loadUIState()
	options := wailsruntime.SaveDialogOptions{
		Title:                "导出 G 代码",
		DefaultFilename:      defaultName,
		Filters:              exportFileFilters(),
		CanCreateDirectories: true,
	}
	if stateErr == nil {
		options.DefaultDirectory = existingDirectory(state.LastExportDir)
	}

	path, err := saveFileDialog(a.ctx, options)
	if err != nil {
		return "", fmt.Errorf("打开保存对话框失败：%w", err)
	}
	if path == "" {
		return "", nil
	}
	if err := writeGCodeFile(path, gcodeText); err != nil {
		return "", err
	}
	if stateErr == nil {
		state.LastExportDir = filepath.Dir(path)
		_ = saveUIState(state)
	}
	return path, nil
}

func existingDirectory(path string) string {
	if path == "" {
		return ""
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return ""
	}
	return path
}

// LoadPreset 读取上次保存的参数；首次启动返回默认参数。
func (a *App) LoadPreset() (model.GrooveParams, error) {
	return config.LoadPreset()
}

// SavePreset 持久化当前表单参数。
func (a *App) SavePreset(params model.GrooveParams) error {
	return config.SavePreset(params)
}

func (a *App) ShouldShowWelcome() (bool, error) {
	state, err := config.LoadUIState()
	if err != nil {
		return true, err
	}
	return !state.WelcomeDismissed, nil
}

func (a *App) DismissWelcome() error {
	state, err := config.LoadUIState()
	if err != nil {
		return err
	}
	state.WelcomeDismissed = true
	return config.SaveUIState(state)
}

func (a *App) GetAppVersion() string {
	return appVersion
}

func (a *App) GetUpdateProvider() string {
	return string(update.DefaultProvider)
}

func (a *App) CheckForUpdates() (update.Info, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	return update.Check(ctx, update.NewDefaultSource(), appVersion)
}

func (a *App) GetSkippedUpdateVersion() (string, error) {
	state, err := config.LoadUIState()
	if err != nil {
		return "", err
	}
	return state.SkippedVersion, nil
}

func (a *App) SkipUpdateVersion(version string) error {
	state, err := config.LoadUIState()
	if err != nil {
		return err
	}
	state.SkippedVersion = version
	return config.SaveUIState(state)
}

func (a *App) DownloadAndInstallUpdate() error {
	if a.ctx == nil {
		return fmt.Errorf("应用上下文尚未初始化，无法执行更新")
	}
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取应用路径失败：%w", err)
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return fmt.Errorf("获取更新缓存目录失败：%w", err)
	}
	updatesDir := filepath.Join(cacheDir, "GrooveCode", "updates")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	prepared, err := update.Prepare(
		ctx,
		update.NewDefaultSource(),
		appVersion,
		updatesDir,
		func(progress update.Progress) {
			wailsruntime.EventsEmit(a.ctx, "update:download", progress)
		},
	)
	if err != nil {
		return err
	}
	return update.LaunchInstaller(update.InstallOptions{
		InstallerPath:     prepared.InstallerPath,
		CurrentExecutable: executable,
		CurrentPID:        os.Getpid(),
		LogPath:           filepath.Join(updatesDir, "update.log"),
	})
}

func exportFileFilters() []wailsruntime.FileFilter {
	return []wailsruntime.FileFilter{
		{DisplayName: "NC 数控程序 (*.nc)", Pattern: "*.nc"},
		{DisplayName: "文本文件 (*.txt)", Pattern: "*.txt"},
		{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
	}
}

func writeGCodeFile(path string, gcodeText string) error {
	content := normalizeCRLF(gcodeText)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("写入 G 代码文件失败：%w", err)
	}
	return nil
}

func normalizeCRLF(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.TrimRight(text, "\n")
	if text == "" {
		return ""
	}
	return strings.ReplaceAll(text, "\n", "\r\n") + "\r\n"
}
