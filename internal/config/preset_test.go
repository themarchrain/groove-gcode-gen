package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"groove-gcode-gen/internal/cam"
	"groove-gcode-gen/internal/model"
)

func TestLoadPresetMissingFileReturnsDefaultParams(t *testing.T) {
	path := filepath.Join(t.TempDir(), "groove-gcode-gen", "last_preset.json")

	got, err := loadPresetFrom(path)
	if err != nil {
		t.Fatalf("loadPresetFrom() error = %v", err)
	}

	want := DefaultParams()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("loadPresetFrom() = %#v, want %#v", got, want)
	}
	if got.ZStart != "3.0" {
		t.Fatalf("ZStart = %q, want 3.0", got.ZStart)
	}
	if got.AllowanceMode != model.AllowanceHorizontal {
		t.Fatalf("AllowanceMode = %q, want horizontal", got.AllowanceMode)
	}
	if !got.SafeRetract {
		t.Fatal("SafeRetract = false, want true")
	}
}

func TestDefaultParamsAreCalculable(t *testing.T) {
	result := cam.Calculate(DefaultParams())
	if !result.Valid {
		t.Fatalf("default params invalid: %#v", result.Issues)
	}
	if result.TotalCuts == 0 || result.LayerCount == 0 {
		t.Fatalf("default params produced empty result: layers=%d cuts=%d", result.LayerCount, result.TotalCuts)
	}
	for _, issue := range result.Issues {
		if issue.Level == model.LevelError {
			t.Fatalf("default params contain error issue: %#v", issue)
		}
	}
}

func TestSaveAndLoadPresetRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "groove-gcode-gen", "last_preset.json")
	want := model.GrooveParams{
		D:             "52.3",
		SmallD:        "28.1",
		L1:            "3.1",
		L2:            "71.4",
		N1:            "7.2",
		N2:            "67.6",
		W:             "3.5",
		LayerDepth:    "0.8",
		StepOver:      "2.2",
		Allowance:     "0.6",
		Feed:          "0.12",
		ZStart:        "4.0",
		AllowanceMode: model.AllowanceNormal,
		SafeRetract:   false,
	}

	if err := savePresetTo(path, want); err != nil {
		t.Fatalf("savePresetTo() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}
	if !json.Valid(data) {
		t.Fatalf("saved preset is not valid JSON: %s", data)
	}
	if !strings.HasSuffix(string(data), "\n") {
		t.Fatalf("saved preset should end with newline: %q", data)
	}

	got, err := loadPresetFrom(path)
	if err != nil {
		t.Fatalf("loadPresetFrom() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip = %#v, want %#v", got, want)
	}
}

func TestLoadPresetRejectsCorruptJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "last_preset.json")
	if err := os.WriteFile(path, []byte("{corrupt"), 0o644); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	if _, err := loadPresetFrom(path); err == nil {
		t.Fatal("loadPresetFrom() error = nil, want error for corrupt JSON")
	}
}

func TestLoadPresetFillsMissingKeysWithDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "last_preset.json")
	if err := os.WriteFile(path, []byte(`{"dMajor":"51.2","feed":"0.2","safeRetract":false}`), 0o644); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	got, err := loadPresetFrom(path)
	if err != nil {
		t.Fatalf("loadPresetFrom() error = %v", err)
	}
	want := DefaultParams()
	want.D = "51.2"
	want.Feed = "0.2"
	want.SafeRetract = false
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("loadPresetFrom() = %#v, want %#v", got, want)
	}
}

func TestPresetPathUsesUserConfigDir(t *testing.T) {
	path, err := presetPath()
	if err != nil {
		t.Fatalf("presetPath() error = %v", err)
	}
	if !strings.HasSuffix(filepath.ToSlash(path), "groove-gcode-gen/last_preset.json") {
		t.Fatalf("presetPath() = %q, want suffix groove-gcode-gen/last_preset.json", path)
	}
}
