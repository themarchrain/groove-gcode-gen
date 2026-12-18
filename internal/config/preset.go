package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"groove-gcode-gen/internal/model"
)

const (
	configDirName  = "GrooveCode"
	presetFileName = "last_preset.json"
)

// DefaultParams 返回首次启动或重置时使用的默认参数。
func DefaultParams() model.GrooveParams {
	return model.GrooveParams{
		D:             "50",
		SmallD:        "30",
		L1:            "4",
		L2:            "48",
		N1:            "8",
		N2:            "42",
		W:             "4",
		LayerDepth:    "1",
		StepOver:      "3",
		Allowance:     "0.5",
		Feed:          "0.1",
		ZStart:        "3.0",
		AllowanceMode: model.AllowanceHorizontal,
		SafeRetract:   true,
	}
}

func configPath(fileName string) (string, error) {
	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("获取用户配置目录失败：%w", err)
	}
	return filepath.Join(userConfigDir, configDirName, fileName), nil
}

func presetPath() (string, error) {
	return configPath(presetFileName)
}

// LoadPreset 读取上次保存的参数，文件不存在时返回默认参数。
func LoadPreset() (model.GrooveParams, error) {
	path, err := presetPath()
	if err != nil {
		return model.GrooveParams{}, err
	}
	return loadPresetFrom(path)
}

// SavePreset 将当前参数写入用户配置目录。
func SavePreset(params model.GrooveParams) error {
	path, err := presetPath()
	if err != nil {
		return err
	}
	return savePresetTo(path, params)
}

func loadPresetFrom(path string) (model.GrooveParams, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DefaultParams(), nil
		}
		return model.GrooveParams{}, fmt.Errorf("读取本地预设失败：%w", err)
	}

	params := DefaultParams()
	if err := json.Unmarshal(data, &params); err != nil {
		return model.GrooveParams{}, fmt.Errorf("解析本地预设失败：%w", err)
	}
	return params, nil
}

func savePresetTo(path string, params model.GrooveParams) error {
	data, err := json.MarshalIndent(params, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化本地预设失败：%w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("创建预设目录失败：%w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("保存本地预设失败：%w", err)
	}
	return nil
}
