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
	if got.ProgramHeader != "T0101\nG99\nG00 Y0.25\nM03 S180\nM08" {
		t.Fatalf("ProgramHeader = %q, want the default five-line header", got.ProgramHeader)
	}
	if got.ProgramFooter != "M05\nM09\nM30" {
		t.Fatalf("ProgramFooter = %q, want the default three-line footer", got.ProgramFooter)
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
	wantHead := []string{"T0101", "G99", "G00 Y0.25", "M03 S180", "M08"}
	wantTail := []string{"M05", "M09", "M30"}
	lines := result.GCodeLines
	if len(lines) < len(wantHead)+len(wantTail) {
		t.Fatalf("default output has only %d lines", len(lines))
	}
	if !reflect.DeepEqual(lines[:len(wantHead)], wantHead) {
		t.Fatalf("default output head = %q, want %q", lines[:len(wantHead)], wantHead)
	}
	if !reflect.DeepEqual(lines[len(lines)-len(wantTail):], wantTail) {
		t.Fatalf("default output tail = %q, want %q", lines[len(lines)-len(wantTail):], wantTail)
	}
}

func TestSaveAndLoadPresetRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "groove-gcode-gen", "last_preset.json")
	want := model.GrooveParams{
		D1:            "52.3",
		D2:            "28.1",
		L1:            "3.1",
		L2:            "71.4",
		L3:            "7.2",
		L4:            "67.6",
		W:             "3.5",
		LayerDepth:    "0.8",
		StepOver:      "2.2",
		Allowance:     "0.6",
		Feed:          "0.12",
		ZStart:        "4.0",
		AllowanceMode: model.AllowanceNormal,
		SafeRetract:   false,
		ProgramHeader: "T0101\nG99",
		ProgramFooter: "M30",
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
	for _, key := range []string{`"d1"`, `"d2"`, `"l1"`, `"l2"`, `"l3"`, `"l4"`, `"programHeader"`, `"programFooter"`} {
		if !strings.Contains(string(data), key) {
			t.Fatalf("saved preset missing key %s: %s", key, data)
		}
	}
	for _, key := range []string{`"dMajor"`, `"dMinor"`, `"n1"`, `"n2"`} {
		if strings.Contains(string(data), key) {
			t.Fatalf("saved preset must not write legacy key %s: %s", key, data)
		}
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
	if err := os.WriteFile(path, []byte(`{"d1":"51.2","feed":"0.2","safeRetract":false}`), 0o644); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	got, err := loadPresetFrom(path)
	if err != nil {
		t.Fatalf("loadPresetFrom() error = %v", err)
	}
	want := DefaultParams()
	want.D1 = "51.2"
	want.Feed = "0.2"
	want.SafeRetract = false
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("loadPresetFrom() = %#v, want %#v", got, want)
	}
}

func writePreset(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "last_preset.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	return path
}

func assertPresetLoad(t *testing.T, body string, want model.GrooveParams) {
	t.Helper()
	got, err := loadPresetFrom(writePreset(t, body))
	if err != nil {
		t.Fatalf("loadPresetFrom() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("loadPresetFrom(%s) = %#v, want %#v", body, got, want)
	}
}

func TestLoadPresetMigratesLegacyKeys(t *testing.T) {
	want := DefaultParams()
	want.D1 = "52.3"
	want.D2 = "28.1"
	want.L3 = "7.2"
	want.L4 = "67.6"
	assertPresetLoad(t, `{"dMajor":"52.3","dMinor":"28.1","n1":"7.2","n2":"67.6"}`, want)
}

func TestLoadPresetMigratesLegacyKeysAlongsideUnchangedKeys(t *testing.T) {
	want := DefaultParams()
	want.D1 = "52.3"
	want.D2 = "28.1"
	want.L1 = "3.1"
	want.L2 = "71.4"
	want.L3 = "7.2"
	want.L4 = "67.6"
	want.Feed = "0.12"
	want.SafeRetract = false
	assertPresetLoad(t, `{"dMajor":"52.3","dMinor":"28.1","l1":"3.1","l2":"71.4","n1":"7.2","n2":"67.6","feed":"0.12","safeRetract":false}`, want)
}

func TestLoadPresetLeavesMissingLegacyKeysAtDefaults(t *testing.T) {
	want := DefaultParams()
	want.D1 = "52.3"
	want.L4 = "67.6"
	assertPresetLoad(t, `{"dMajor":"52.3","n2":"67.6"}`, want)
}

func TestLoadPresetPrefersCurrentKeysOverLegacyKeys(t *testing.T) {
	want := DefaultParams()
	want.D1 = "51"
	want.D2 = "29"
	want.L3 = "9"
	want.L4 = "41"
	assertPresetLoad(t, `{"d1":"51","d2":"29","l3":"9","l4":"41","dMajor":"52.3","dMinor":"28.1","n1":"7.2","n2":"67.6"}`, want)
}

func TestLoadPresetMigratesEachLegacyKeyIndependently(t *testing.T) {
	want := DefaultParams()
	want.D1 = "51"
	want.D2 = "28.1"
	want.L4 = "67.6"
	assertPresetLoad(t, `{"d1":"51","dMinor":"28.1","n2":"67.6"}`, want)
}

func TestLoadPresetTreatsAnEmptyCurrentKeyAsPresent(t *testing.T) {
	want := DefaultParams()
	want.D1 = ""
	assertPresetLoad(t, `{"d1":"","dMajor":"52.3"}`, want)
}

func TestLoadPresetIgnoresUnparsableLegacyValues(t *testing.T) {
	want := DefaultParams()
	want.D2 = "28.1"
	assertPresetLoad(t, `{"dMajor":52.3,"dMinor":"28.1"}`, want)
}

func TestLoadPresetIgnoresNullLegacyValues(t *testing.T) {
	want := DefaultParams()
	want.D2 = "28.1"
	assertPresetLoad(t, `{"dMajor":null,"dMinor":"28.1"}`, want)
}

func TestLoadPresetKeepsDefaultProgramBlocksWhenMissing(t *testing.T) {
	want := DefaultParams()
	want.D1 = "52.3"
	assertPresetLoad(t, `{"dMajor":"52.3"}`, want)

	want.D1 = "51.2"
	want.Feed = "0.2"
	assertPresetLoad(t, `{"d1":"51.2","feed":"0.2"}`, want)
}

func TestLoadPresetKeepsClearedProgramBlocks(t *testing.T) {
	want := DefaultParams()
	want.ProgramHeader = ""
	want.ProgramFooter = ""
	assertPresetLoad(t, `{"programHeader":"","programFooter":""}`, want)
}

func TestLoadPresetFillsMissingFilletsWithZeroRadius(t *testing.T) {
	want := DefaultParams()
	want.D1 = "52.3"
	assertPresetLoad(t, `{"dMajor":"52.3"}`, want)

	want = DefaultParams()
	want.R1 = "3.5"
	assertPresetLoad(t, `{"r1":"3.5"}`, want)

	want.R2 = "2"
	assertPresetLoad(t, `{"r1":"3.5","r2":"2"}`, want)
}

func TestPresetPathUsesUserConfigDir(t *testing.T) {
	path, err := presetPath()
	if err != nil {
		t.Fatalf("presetPath() error = %v", err)
	}
	if !strings.HasSuffix(filepath.ToSlash(path), "GrooveCode/last_preset.json") {
		t.Fatalf("presetPath() = %q, want suffix GrooveCode/last_preset.json", path)
	}
}
