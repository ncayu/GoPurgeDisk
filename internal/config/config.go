package config

import (
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"GoPurgeDisk/internal/model"
)

//go:embed rules.json
var embeddedRulesJSON []byte

// LoadRules 加载内置垃圾清理规则
func LoadRules() ([]model.CleanRule, error) {
	var rules []model.CleanRule
	if err := json.Unmarshal(embeddedRulesJSON, &rules); err != nil {
		return nil, err
	}
	return rules, nil
}

// ExpandEnvPath 展开 Windows 风格的 %VAR% 环境变量路径
func ExpandEnvPath(raw string) string {
	if raw == "" {
		return ""
	}
	res := raw
	for {
		start := strings.IndexByte(res, '%')
		if start == -1 {
			break
		}
		end := strings.IndexByte(res[start+1:], '%')
		if end == -1 {
			break
		}
		end += start + 1
		varName := res[start+1 : end]
		val := os.Getenv(varName)
		res = res[:start] + val + res[end+1:]
	}
	return filepath.Clean(res)
}

// GetAppDataDir 返回 %APPDATA%\GoPurgeDisk 目录并确保存在
func GetAppDataDir() (string, error) {
	base := os.Getenv("APPDATA")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, "AppData", "Roaming")
	}
	dir := filepath.Join(base, "GoPurgeDisk")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}
