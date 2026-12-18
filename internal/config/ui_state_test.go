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
	want := UIState{WelcomeDismissed: true}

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

func TestLoadUIStateRejectsCorruptJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ui_state.json")
	if err := os.WriteFile(path, []byte("{corrupt"), 0o644); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	if _, err := loadUIStateFrom(path); err == nil {
		t.Fatal("loadUIStateFrom() error = nil, want error for corrupt JSON")
	}
}
