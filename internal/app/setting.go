package app

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"

	"fishlauncher/internal/files"
)

// storedSettings 是用户配置中与文件索引过滤相关的部分。
type storedSettings struct {
	FileFilter files.FilterOptions `json:"fileFilter"`
}

func settingsFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "FishLauncher", "settings.json")
}

// loadFileFilterOptions 读取用户选择的可选目录排除规则；文件不存在或损坏时
// 使用默认值（两个可选规则都不启用）。
func loadFileFilterOptions() files.FilterOptions {
	data, err := os.ReadFile(settingsFile())
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Print("read settings: ", err)
		}
		return files.FilterOptions{}
	}
	var stored storedSettings
	if err := json.Unmarshal(data, &stored); err != nil {
		log.Print("parse settings: ", err)
		return files.FilterOptions{}
	}
	return stored.FileFilter
}

// saveFileFilterOptions 保存用户选择的可选目录排除规则。
func saveFileFilterOptions(options files.FilterOptions) {
	data, err := json.MarshalIndent(storedSettings{FileFilter: options}, "", "\t")
	if err != nil {
		log.Print("encode settings: ", err)
		return
	}
	path := settingsFile()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Print("create settings directory: ", err)
		return
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		log.Print("write settings: ", err)
	}
}
