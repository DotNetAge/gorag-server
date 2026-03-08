package plugins

import (
	"fmt"
	"sync"

	"go.uber.org/zap"
)

// ParserPlugin Parser插件接口
type ParserPlugin interface {
	Name() string
	Version() string
	Parse(data []byte) (string, error)
}

// Registry 插件注册表
type Registry struct {
	mu      sync.RWMutex
	plugins map[string]ParserPlugin
	logger  *zap.Logger
}

// NewRegistry 创建插件注册表
func NewRegistry(logger *zap.Logger) *Registry {
	return &Registry{
		plugins: make(map[string]ParserPlugin),
		logger:  logger,
	}
}

// Register 注册插件
func (r *Registry) Register(plugin ParserPlugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	name := plugin.Name()
	if _, exists := r.plugins[name]; exists {
		return fmt.Errorf("plugin %s already registered", name)
	}
	
	r.plugins[name] = plugin
	r.logger.Info("Plugin registered",
		zap.String("name", name),
		zap.String("version", plugin.Version()))
	
	return nil
}

// Unregister 注销插件
func (r *Registry) Unregister(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.plugins[name]; !exists {
		return fmt.Errorf("plugin %s not found", name)
	}
	
	delete(r.plugins, name)
	r.logger.Info("Plugin unregistered", zap.String("name", name))
	
	return nil
}

// Get 获取插件
func (r *Registry) Get(name string) (ParserPlugin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	plugin, exists := r.plugins[name]
	if !exists {
		return nil, fmt.Errorf("plugin %s not found", name)
	}
	
	return plugin, nil
}

// List 列出所有插件
func (r *Registry) List() []ParserPlugin {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	plugins := make([]ParserPlugin, 0, len(r.plugins))
	for _, plugin := range r.plugins {
		plugins = append(plugins, plugin)
	}
	
	return plugins
}

// Count 获取插件数量
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.plugins)
}
