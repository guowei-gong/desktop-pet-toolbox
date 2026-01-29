package app

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config 应用配置
type Config struct {
	Window WindowConfig `json:"window"`
	Pet    PetConfig    `json:"pet"`
	API    APIConfig    `json:"api"`
}

// WindowConfig 窗口配置
type WindowConfig struct {
	Width  int `json:"width"`
	Height int `json:"height"`
	Scale  int `json:"scale"`
}

// PetConfig 桌宠配置
type PetConfig struct {
	SpriteSize   int `json:"sprite_size"`
	AnimationFPS int `json:"animation_fps"`
}

// APIConfig API 配置
type APIConfig struct {
	BaseURL        string `json:"base_url"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Window: WindowConfig{
			Width:  100,
			Height: 200,
			Scale:  2,
		},
		Pet: PetConfig{
			SpriteSize:   40, // 最大宽度（逻辑像素），高度按比例
			AnimationFPS: 5,  // 降低帧率，动画更慢
		},
		API: APIConfig{
			BaseURL:        "http://localhost:8080/api/v1",
			TimeoutSeconds: 30,
		},
	}
}

// LoadConfig 从文件加载配置
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return DefaultConfig(), nil
	}

	cfg := DefaultConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// GetDataDir 获取应用数据目录
func GetDataDir() (string, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		appData = filepath.Join(home, ".config")
	}
	dir := filepath.Join(appData, "desktop-pet-toolbox")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}
