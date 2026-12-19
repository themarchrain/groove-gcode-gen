package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"groove-gcode-gen/internal/config"
	"groove-gcode-gen/internal/update"
)

func withExportStubs(
	t *testing.T,
	load func() (config.UIState, error),
	save func(config.UIState) error,
	dialog func(context.Context, wailsruntime.SaveDialogOptions) (string, error),
) {
	t.Helper()
	originalLoad := loadUIState
	originalSave := saveUIState
	originalDialog := saveFileDialog
	loadUIState = load
	saveUIState = save
	saveFileDialog = dialog
	t.Cleanup(func() {
		loadUIState = originalLoad
		saveUIState = originalSave
		saveFileDialog = originalDialog
	})
}

func TestExportGCodeRequiresInitializedContext(t *testing.T) {
	app := NewApp()
	path, err := app.ExportGCode("G00 X52.500 Z3.000", "test.nc")
	if err == nil {
		t.Fatal("ExportGCode() error = nil, want error when context is not initialized")
	}
	if !strings.Contains(err.Error(), "尚未初始化") {
		t.Fatalf("ExportGCode() error = %q, want initialized-context message", err)
	}
	if path != "" {
		t.Fatalf("ExportGCode() path = %q, want empty", path)
	}
}

func TestExportFileFiltersOrder(t *testing.T) {
	filters := exportFileFilters()
	want := []struct {
		displayName string
		pattern     string
	}{
		{"NC 数控程序 (*.nc)", "*.nc"},
		{"文本文件 (*.txt)", "*.txt"},
		{"所有文件 (*.*)", "*.*"},
	}
	if len(filters) != len(want) {
		t.Fatalf("len(filters) = %d, want %d", len(filters), len(want))
	}
	for i, w := range want {
		if filters[i].DisplayName != w.displayName || filters[i].Pattern != w.pattern {
			t.Fatalf("filters[%d] = %#v, want {%q %q}", i, filters[i], w.displayName, w.pattern)
		}
	}
}

func TestWriteGCodeFileUsesCRLFWithoutBOM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "groove.nc")
	input := "G00 X52.500 Z3.000\nG01 X49.500 F0.1\r\nG00 Z100.000"
	want := "G00 X52.500 Z3.000\r\nG01 X49.500 F0.1\r\nG00 Z100.000\r\n"

	if err := writeGCodeFile(path, input); err != nil {
		t.Fatalf("writeGCodeFile() error = %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}
	if bytes.HasPrefix(got, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatal("exported file must not contain UTF-8 BOM")
	}
	if string(got) != want {
		t.Fatalf("file content = %q, want %q", got, want)
	}
	withoutCRLF := strings.ReplaceAll(string(got), "\r\n", "")
	if strings.ContainsAny(withoutCRLF, "\r\n") {
		t.Fatalf("file contains bare line ending: %q", got)
	}
}

func TestWriteGCodeFileEmptyInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.nc")
	if err := writeGCodeFile(path, "\n\n"); err != nil {
		t.Fatalf("writeGCodeFile() error = %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("empty input file content = %q, want empty", got)
	}
}

func TestGetUpdateProviderReturnsDefaultProvider(t *testing.T) {
	got := NewApp().GetUpdateProvider()
	if got != string(update.DefaultProvider) {
		t.Fatalf("GetUpdateProvider() = %q, want %q", got, string(update.DefaultProvider))
	}
	if got == "" {
		t.Fatal("GetUpdateProvider() = empty, want provider name")
	}
}

func TestShowMainWindowSkipsWhenContextUninitialized(t *testing.T) {
	calls := 0
	originalUnminimise := windowUnminimise
	originalShow := windowShow
	windowUnminimise = func(context.Context) { calls++ }
	windowShow = func(context.Context) { calls++ }
	t.Cleanup(func() {
		windowUnminimise = originalUnminimise
		windowShow = originalShow
	})

	NewApp().showMainWindow()
	if calls != 0 {
		t.Fatalf("window runtime calls = %d, want 0 without context", calls)
	}
}

func TestShowMainWindowUnminimisesThenShows(t *testing.T) {
	originalUnminimise := windowUnminimise
	originalShow := windowShow
	var sequence []string
	ctx := context.WithValue(context.Background(), struct{}{}, "app")
	windowUnminimise = func(got context.Context) {
		if got != ctx {
			t.Fatalf("WindowUnminimise ctx mismatch")
		}
		sequence = append(sequence, "unminimise")
	}
	windowShow = func(got context.Context) {
		if got != ctx {
			t.Fatalf("WindowShow ctx mismatch")
		}
		sequence = append(sequence, "show")
	}
	t.Cleanup(func() {
		windowUnminimise = originalUnminimise
		windowShow = originalShow
	})

	app := NewApp()
	app.ctx = ctx
	app.showMainWindow()
	if len(sequence) != 2 || sequence[0] != "unminimise" || sequence[1] != "show" {
		t.Fatalf("window runtime sequence = %v, want [unminimise show]", sequence)
	}
}

func TestExportGCodeUsesLastExportDirAndRecordsNewDirectory(t *testing.T) {
	app := NewApp()
	app.ctx = context.Background()
	lastDir := t.TempDir()
	newDir := t.TempDir()
	targetPath := filepath.Join(newDir, "groove.nc")

	var (
		dialogOptions wailsruntime.SaveDialogOptions
		storedState   config.UIState
		saveCalls     int
	)
	withExportStubs(t,
		func() (config.UIState, error) {
			return config.UIState{
				WelcomeDismissed: true,
				SkippedVersion:   "0.0.2",
				LastExportDir:    lastDir,
			}, nil
		},
		func(next config.UIState) error {
			saveCalls++
			storedState = next
			return nil
		},
		func(_ context.Context, options wailsruntime.SaveDialogOptions) (string, error) {
			dialogOptions = options
			return targetPath, nil
		},
	)

	path, err := app.ExportGCode("G00 X52.500 Z3.000", "groove.nc")
	if err != nil {
		t.Fatalf("ExportGCode() error = %v", err)
	}
	if path != targetPath {
		t.Fatalf("ExportGCode() path = %q, want %q", path, targetPath)
	}
	if dialogOptions.DefaultDirectory != lastDir {
		t.Fatalf("DefaultDirectory = %q, want %q", dialogOptions.DefaultDirectory, lastDir)
	}
	if dialogOptions.DefaultFilename != "groove.nc" {
		t.Fatalf("DefaultFilename = %q, want groove.nc", dialogOptions.DefaultFilename)
	}
	if saveCalls != 1 {
		t.Fatalf("saveUIState calls = %d, want 1", saveCalls)
	}
	if storedState.LastExportDir != newDir {
		t.Fatalf("stored LastExportDir = %q, want %q", storedState.LastExportDir, newDir)
	}
	if !storedState.WelcomeDismissed || storedState.SkippedVersion != "0.0.2" {
		t.Fatalf("stored state = %#v, want other fields preserved", storedState)
	}
	data, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}
	if string(data) != "G00 X52.500 Z3.000\r\n" {
		t.Fatalf("exported content = %q", data)
	}
}

func TestExportGCodeIgnoresInvalidLastExportDir(t *testing.T) {
	root := t.TempDir()
	notePath := filepath.Join(root, "notes.txt")
	if err := os.WriteFile(notePath, []byte("notes"), 0o644); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	cases := []struct {
		name    string
		lastDir string
	}{
		{name: "missing", lastDir: filepath.Join(root, "removed")},
		{name: "file", lastDir: notePath},
		{name: "empty", lastDir: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := NewApp()
			app.ctx = context.Background()
			var dialogOptions wailsruntime.SaveDialogOptions
			withExportStubs(t,
				func() (config.UIState, error) {
					return config.UIState{LastExportDir: tc.lastDir}, nil
				},
				func(config.UIState) error { return nil },
				func(_ context.Context, options wailsruntime.SaveDialogOptions) (string, error) {
					dialogOptions = options
					return filepath.Join(root, tc.name+".nc"), nil
				},
			)

			if _, err := app.ExportGCode("G00 X0.000", "out.nc"); err != nil {
				t.Fatalf("ExportGCode() error = %v", err)
			}
			if dialogOptions.DefaultDirectory != "" {
				t.Fatalf("DefaultDirectory = %q, want empty for %q", dialogOptions.DefaultDirectory, tc.lastDir)
			}
		})
	}
}

func TestExportGCodeIgnoresLastExportDirWriteFailure(t *testing.T) {
	dir := t.TempDir()
	targetPath := filepath.Join(dir, "groove.nc")
	app := NewApp()
	app.ctx = context.Background()

	var storedState config.UIState
	withExportStubs(t,
		func() (config.UIState, error) {
			return config.UIState{WelcomeDismissed: true}, nil
		},
		func(next config.UIState) error {
			storedState = next
			return errors.New("write failed")
		},
		func(context.Context, wailsruntime.SaveDialogOptions) (string, error) {
			return targetPath, nil
		},
	)

	path, err := app.ExportGCode("G00 X0.000", "groove.nc")
	if err != nil {
		t.Fatalf("ExportGCode() error = %v, want nil despite state write failure", err)
	}
	if path != targetPath {
		t.Fatalf("ExportGCode() path = %q, want %q", path, targetPath)
	}
	if storedState.LastExportDir != dir {
		t.Fatalf("stored LastExportDir = %q, want %q", storedState.LastExportDir, dir)
	}
	data, readErr := os.ReadFile(targetPath)
	if readErr != nil {
		t.Fatalf("os.ReadFile() error = %v", readErr)
	}
	if string(data) != "G00 X0.000\r\n" {
		t.Fatalf("exported content = %q", data)
	}
}

func TestExportGCodeSkipsRecordingWhenDialogCancelled(t *testing.T) {
	app := NewApp()
	app.ctx = context.Background()
	saveCalled := false
	withExportStubs(t,
		func() (config.UIState, error) { return config.UIState{}, nil },
		func(config.UIState) error {
			saveCalled = true
			return nil
		},
		func(context.Context, wailsruntime.SaveDialogOptions) (string, error) {
			return "", nil
		},
	)

	path, err := app.ExportGCode("G00 X0.000", "out.nc")
	if err != nil {
		t.Fatalf("ExportGCode() error = %v", err)
	}
	if path != "" || saveCalled {
		t.Fatalf("path = %q, saveCalled = %v, want empty result and no state write", path, saveCalled)
	}
}
