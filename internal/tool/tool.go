package tool

import (
	"context"

	"github.com/hajimehoshi/ebiten/v2"
)

// Tool 工具接口
type Tool interface {
	// ID 返回工具唯一标识
	ID() string
	// Name 返回工具显示名称
	Name() string
	// Description 返回工具描述
	Description() string
	// Icon 返回工具图标
	Icon() *ebiten.Image
	// Execute 执行工具
	Execute(ctx context.Context) error
}

// ConfigurableTool 可配置工具接口
type ConfigurableTool interface {
	Tool
	// Config 获取当前配置
	Config() any
	// SetConfig 设置配置
	SetConfig(cfg any) error
}

// Result 工具执行结果
type Result struct {
	Success bool
	Message string
	Data    any
}
