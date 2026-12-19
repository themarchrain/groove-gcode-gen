package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const uiStateFileName = "ui_state.json"

type UIState struct {
	WelcomeDismissed bool   `json:"welcomeDismissed"`
	SkippedVersion   string `json:"skippedVersion,omitempty"`
	LastExportDir    string `json:"lastExportDir,omitempty"`
}

func LoadUIState() (UIState, error) {
	path, err := configPath(uiStateFileName)
	if err != nil {
		return UIState{}, err
	}
	return loadUIStateFrom(path)
}

func SaveUIState(state UIState) error {
	path, err := configPath(uiStateFileName)
	if err != nil {
		return err
	}
	return saveUIStateTo(path, state)
}

func loadUIStateFrom(path string) (UIState, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return UIState{}, nil
		}
		return UIState{}, fmt.Errorf("读取界面状态失败：%w", err)
	}

	var state UIState
	if err := json.Unmarshal(data, &state); err != nil {
		return UIState{}, fmt.Errorf("解析界面状态失败：%w", err)
	}
	return state, nil
}

func saveUIStateTo(path string, state UIState) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化界面状态失败：%w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("创建界面状态目录失败：%w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("保存界面状态失败：%w", err)
	}
	return nil
}
