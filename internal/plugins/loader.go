package plugins

import (
	"fmt"
	"os"
	"path/filepath"
	"plugin"
	"strings"

	"go.uber.org/zap"
)

// Loader插件加载器
type Loader struct {
	registry *Registry
	logger   *zap.Logger
}

// NewLoader 创建插件加载器
func NewLoader(registry *Registry, logger *zap.Logger) *Loader {
	return &Loader{
		registry: registry,
		logger:   logger,
	}
}

// LoadFromDir 从目录加载所有插件
func (l *Loader) LoadFromDir(dirPath string) error {
	l.logger.Info("Loading plugins from directory", zap.String("path", dirPath))
	
	// 检查目录是否存在
	info, err := os.Stat(dirPath)
	if err != nil {
		if os.IsNotExist(err) {
			l.logger.Warn("Plugin directory does not exist", zap.String("path", dirPath))
			return nil
		}
		return fmt.Errorf("failed to access plugin directory: %w", err)
	}
	
	if !info.IsDir() {
		return fmt.Errorf("plugin path is not a directory: %s", dirPath)
	}
	
	// 遍历目录查找 .so 文件
	err = filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		if info.IsDir() {
			return nil
		}
		
		// 检查是否为 .so 文件
		if strings.HasSuffix(strings.ToLower(info.Name()), ".so") {
			if err := l.LoadPlugin(path); err != nil {
				l.logger.Warn("Failed to load plugin",
					zap.String("path", path),
					zap.Error(err))
				// 继续加载其他插件
			}
		}
		
		return nil
	})
	
	if err != nil {
		return fmt.Errorf("failed to walk plugin directory: %w", err)
	}
	
	l.logger.Info("Plugin loading completed",
		zap.Int("loaded", l.registry.Count()))
	
	return nil
}

// LoadPlugin 加载单个插件
func (l *Loader) LoadPlugin(path string) error {
	l.logger.Info("Loading plugin", zap.String("path", path))
	
	// 打开插件文件
	p, err := plugin.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open plugin: %w", err)
	}
	
	// 查找 NewParser 函数
	newParserSymbol, err := p.Lookup("NewParser")
	if err != nil {
		return fmt.Errorf("plugin missing NewParser symbol: %w", err)
	}
	
	// 调用 NewParser 创建实例
	newParserFunc, ok := newParserSymbol.(func() interface{})
	if !ok {
		return fmt.Errorf("NewParser has wrong type")
	}
	
	parserInstance := newParserFunc()
	
	// 转换为 ParserPlugin 接口
	parserPlugin, ok := parserInstance.(ParserPlugin)
	if !ok {
		return fmt.Errorf("plugin does not implement ParserPlugin interface")
	}
	
	// 注册插件
	if err := l.registry.Register(parserPlugin); err != nil {
		return fmt.Errorf("failed to register plugin: %w", err)
	}
	
	l.logger.Info("Plugin loaded successfully",
		zap.String("name", parserPlugin.Name()),
		zap.String("version", parserPlugin.Version()))
	
	return nil
}

// ReloadAll 重新加载所有插件
func (l *Loader) ReloadAll(dirPath string) error {
	l.logger.Info("Reloading all plugins...")
	
	// 清空注册表（可选，保留已注册的插件）
	// for _, plugin := range l.registry.List() {
	//     l.registry.Unregister(plugin.Name())
	// }
	
	// 重新加载
	return l.LoadFromDir(dirPath)
}
