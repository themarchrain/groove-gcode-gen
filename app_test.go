package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
