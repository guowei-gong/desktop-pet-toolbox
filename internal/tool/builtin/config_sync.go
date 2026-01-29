package builtin

import (
	"context"
	"fmt"
	"image/color"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ConfigSyncTool 配置同步工具
type ConfigSyncTool struct {
	serverID   string
	configType string
	icon       *ebiten.Image

	// 回调函数
	onSuccess func(message string)
	onError   func(message string)
}

// ConfigSyncConfig 配置同步工具配置
type ConfigSyncConfig struct {
	ServerID   string `json:"server_id"`
	ConfigType string `json:"config_type"`
}

// NewConfigSyncTool 创建配置同步工具
func NewConfigSyncTool(onSuccess, onError func(string)) *ConfigSyncTool {
	t := &ConfigSyncTool{
		serverID:   "test-server-01",
		configType: "game_balance",
		onSuccess:  onSuccess,
		onError:    onError,
	}
	t.icon = t.createIcon()
	return t
}

// createIcon 创建工具图标
func (t *ConfigSyncTool) createIcon() *ebiten.Image {
	size := 24
	img := ebiten.NewImage(size, size)

	// 绿色背景（同步/刷新的感觉）
	img.Fill(color.RGBA{80, 180, 80, 255})

	// 边框
	borderColor := color.RGBA{40, 100, 40, 255}
	for i := 0; i < size; i++ {
		img.Set(i, 0, borderColor)
		img.Set(i, size-1, borderColor)
		img.Set(0, i, borderColor)
		img.Set(size-1, i, borderColor)
	}

	// 简单的刷新箭头图案
	arrowColor := color.RGBA{255, 255, 255, 255}
	// 上半圆弧（简化为几个点）
	for i := 8; i < 16; i++ {
		img.Set(i, 8, arrowColor)
	}
	for i := 8; i < 12; i++ {
		img.Set(16, i, arrowColor)
	}
	// 下半圆弧
	for i := 8; i < 16; i++ {
		img.Set(i, 16, arrowColor)
	}
	for i := 12; i < 17; i++ {
		img.Set(8, i, arrowColor)
	}

	return img
}

// ID 返回工具ID
func (t *ConfigSyncTool) ID() string {
	return "config-sync"
}

// Name 返回工具名称
func (t *ConfigSyncTool) Name() string {
	return "配置同步"
}

// Description 返回工具描述
func (t *ConfigSyncTool) Description() string {
	return "同步游戏测试服配置"
}

// Icon 返回工具图标
func (t *ConfigSyncTool) Icon() *ebiten.Image {
	return t.icon
}

// Execute 执行配置同步
func (t *ConfigSyncTool) Execute(ctx context.Context) error {
	// MVP 阶段：模拟 API 调用
	// 后续替换为真实 API 调用

	// 模拟网络延迟
	select {
	case <-time.After(500 * time.Millisecond):
		// 模拟成功
		if t.onSuccess != nil {
			t.onSuccess(fmt.Sprintf("配置已同步: %s", t.serverID))
		}
		return nil
	case <-ctx.Done():
		if t.onError != nil {
			t.onError("操作已取消")
		}
		return ctx.Err()
	}
}

// Config 获取配置
func (t *ConfigSyncTool) Config() any {
	return &ConfigSyncConfig{
		ServerID:   t.serverID,
		ConfigType: t.configType,
	}
}

// SetConfig 设置配置
func (t *ConfigSyncTool) SetConfig(cfg any) error {
	c, ok := cfg.(*ConfigSyncConfig)
	if !ok {
		return fmt.Errorf("无效的配置类型")
	}
	t.serverID = c.ServerID
	t.configType = c.ConfigType
	return nil
}
