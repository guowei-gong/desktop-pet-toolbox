package tool

import (
	"context"
	"fmt"
	"sync"
)

// Registry 工具注册中心
type Registry struct {
	mu    sync.RWMutex
	tools map[string]Tool
}

// NewRegistry 创建工具注册中心
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

// Register 注册工具
func (r *Registry) Register(tool Tool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	id := tool.ID()
	if _, exists := r.tools[id]; exists {
		return fmt.Errorf("工具已存在: %s", id)
	}

	r.tools[id] = tool
	return nil
}

// Unregister 注销工具
func (r *Registry) Unregister(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.tools, id)
}

// Get 获取工具
func (r *Registry) Get(id string) (Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tool, ok := r.tools[id]
	return tool, ok
}

// List 列出所有工具
func (r *Registry) List() []Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tools := make([]Tool, 0, len(r.tools))
	for _, t := range r.tools {
		tools = append(tools, t)
	}
	return tools
}

// Execute 执行指定工具
func (r *Registry) Execute(ctx context.Context, id string) error {
	tool, ok := r.Get(id)
	if !ok {
		return fmt.Errorf("工具不存在: %s", id)
	}
	return tool.Execute(ctx)
}

// Count 返回已注册工具数量
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.tools)
}
