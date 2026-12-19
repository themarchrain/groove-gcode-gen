package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadUIStateMissingFileReturnsDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "GrooveCode", "ui_state.json")

	got, err := loadUIStateFrom(path)
	if err != nil {
		t.Fatalf("loadUIStateFrom() error = %v", err)
	}
	if got.WelcomeDismissed {
		t.Fatal("WelcomeDismissed = true, want false")
	}
}

func TestSaveAndLoadUIStateRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "GrooveCode", "ui_state.json")
	want := UIState{
		WelcomeDismissed: true,
		SkippedVersion:   "0.0.2",
		LastExportDir:    `D:\cnc\exports`,
	}

	if err := saveUIStateTo(path, want); err != nil {
		t.Fatalf("saveUIStateTo() error = %v", err)
	}

	got, err := loadUIStateFrom(path)
	if err != nil {
		t.Fatalf("loadUIStateFrom() error = %v", err)
	}
	if got != want {
		t.Fatalf("loadUIStateFrom() = %#v, want %#v", got, want)
	}
}

func TestLoadUIStateWithoutOptionalFieldsKeepsZeroValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ui_state.json")
	if err := os.WriteFile(path, []byte(`{"welcomeDismissed":true}`), 0o644); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	got, err := loadUIStateFrom(path)
	if err != nil {
		t.Fatalf("loadUIStateFrom() error = %v", err)
	}
	if !got.WelcomeDismissed || got.SkippedVersion != "" || got.LastExportDir != "" {
		t.Fatalf("loadUIStateFrom() = %#v, want dismissed with empty optional fields", got)
	}
}

func TestLoadUIStateWithoutLastExportDirKeepsZeroValue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ui_state.json")
	if err := os.WriteFile(path, []byte(`{"welcomeDismissed":true,"skippedVersion":"0.0.2"}`), 0o644); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	got, err := loadUIStateFrom(path)
	if err != nil {
		t.Fatalf("loadUIStateFrom() error = %v", err)
	}
	if !got.WelcomeDismissed || got.SkippedVersion != "0.0.2" || got.LastExportDir != "" {
		t.Fatalf("loadUIStateFrom() = %#v, want dismissed with skipped version and empty last export dir", got)
	}
}

func TestLoadUIStateRejectsCorruptJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ui_state.json")
	if err := os.WriteFile(path, []byte("{corrupt"), 0o644); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	if _, err := loadUIStateFrom(path); err == nil {
		t.Fatal("loadUIStateFrom() error = nil, want error for corrupt JSON")
	}
}
