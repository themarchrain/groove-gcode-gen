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
		D1:            "50",
		D2:            "30",
		L1:            "4",
		L2:            "48",
		L3:            "8",
		L4:            "42",
		R1:            "0",
		R2:            "0",
		W:             "4",
		LayerDepth:    "1",
		StepOver:      "3",
		Allowance:     "0.5",
		Feed:          "0.1",
		ZStart:        "3.0",
		AllowanceMode: model.AllowanceHorizontal,
		SafeRetract:   true,
		ProgramHeader: "T0101\nG99\nG00 Y0.25\nM03 S180\nM08",
		ProgramFooter: "M05\nM09\nM30",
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
	backfillLegacyKeys(data, &params)
	return params, nil
}

// backfillLegacyKeys 把旧版本预设的键名回填到改名后的字段：当前键存在时不动，旧键不是字符串时保持默认值。
func backfillLegacyKeys(data []byte, params *model.GrooveParams) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return
	}
	keys := []struct {
		current string
		legacy  string
		target  *string
	}{
		{"d1", "dMajor", &params.D1},
		{"d2", "dMinor", &params.D2},
		{"l3", "n1", &params.L3},
		{"l4", "n2", &params.L4},
	}
	for _, key := range keys {
		if _, exists := raw[key.current]; exists {
			continue
		}
		var legacy *string
		if json.Unmarshal(raw[key.legacy], &legacy) != nil || legacy == nil {
			continue
		}
		*key.target = *legacy
	}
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
