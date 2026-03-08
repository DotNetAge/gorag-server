package service

import (
	"context"
	"fmt"

	"github.com/DotNetAge/gorag-server/internal/api/grpc"
	"github.com/DotNetAge/gorag-server/internal/api/rest"
	"github.com/DotNetAge/gorag-server/internal/config"
	"github.com/DotNetAge/gorag-server/internal/plugins"
	"github.com/DotNetAge/gorag-server/internal/watcher"
	"go.uber.org/zap"
)

// Manager 服务管理器
type Manager struct {
	config *config.Config
	logger *zap.Logger
	
	// Core services
	indexer   *Indexer
	querier   *Querier
	watcher   *watcher.FSWatcher
	
	// Plugin system
	registry *plugins.Registry
	loader   *plugins.Loader
	
	// Servers
	httpServer  *rest.Server
	grpcServer  *grpc.Server
}

// NewManager 创建服务管理器
func NewManager(cfg *config.Config, logger *zap.Logger) (*Manager, error) {
	// 创建索引服务
	indexer, err := NewIndexer(&cfg.Indexing, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create indexer: %w", err)
	}
	
	// 创建查询服务
	querier, err := NewQuerier(cfg, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create querier: %w", err)
	}
	
	// 创建文件监控器（如果配置了监控目录）
	var fileWatcher *watcher.FSWatcher
	if len(cfg.Indexing.WatchDirs) > 0 {
		fileWatcher, err = watcher.NewFSWatcher(cfg.Indexing.WatchDirs, logger)
		if err != nil {
			return nil, fmt.Errorf("failed to create file watcher: %w", err)
		}
	}
	
	// 创建插件注册表
	registry := plugins.NewRegistry(logger)
	
	// 创建插件加载器
	loader := plugins.NewLoader(registry, logger)
	
	// 加载插件（如果配置了插件目录）
	if cfg.Parsers.PluginDir != "" {
		if err := loader.LoadFromDir(cfg.Parsers.PluginDir); err != nil {
			logger.Warn("Failed to load plugins", zap.Error(err))
		}
	}
	
	// 创建 REST handler
	handler := rest.NewHandler(logger)
	handler.SetServices(indexer, querier)
	
	// 创建 HTTP 服务器
	httpServer, err := rest.NewServer(&cfg.Server, handler, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP server: %w", err)
	}
	
	// 创建 gRPC 服务
	grpcService := grpc.NewService(logger, indexer, querier)
	
	// 创建 gRPC 服务器
	grpcServer, err := grpc.NewServer(&cfg.Server, grpcService, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create gRPC server: %w", err)
	}
	
	return &Manager{
		config:     cfg,
		logger:     logger,
		indexer:    indexer,
		querier:    querier,
		watcher:    fileWatcher,
		registry:   registry,
		loader:     loader,
		httpServer: httpServer,
		grpcServer: grpcServer,
	}, nil
}

// Start 启动所有服务
func (m *Manager) Start(ctx context.Context) error {
	m.logger.Info("Starting all services...")
	
	// 启动索引服务
	if err := m.indexer.Start(ctx); err != nil {
		return fmt.Errorf("failed to start indexer: %w", err)
	}
	
	// 启动查询服务
	if err := m.querier.Start(ctx); err != nil {
		return fmt.Errorf("failed to start querier: %w", err)
	}
	
	// 启动文件监控器
	if m.watcher != nil {
		if err := m.watcher.Start(ctx); err != nil {
			return fmt.Errorf("failed to start file watcher: %w", err)
		}
	}
	
	// 启动 HTTP 服务器
	if err := m.httpServer.Start(ctx); err != nil {
		return fmt.Errorf("failed to start HTTP server: %w", err)
	}
	
	// 启动 gRPC 服务器
	if err := m.grpcServer.Start(ctx); err != nil {
		return fmt.Errorf("failed to start gRPC server: %w", err)
	}
	
	m.logger.Info("All services started successfully",
		zap.Int("plugins_loaded", m.registry.Count()))
	return nil
}

// Shutdown 优雅关闭所有服务
func (m *Manager) Shutdown(ctx context.Context) error {
	m.logger.Info("Shutting down all services...")
	
	var shutdownErr error
	
	// 关闭顺序：HTTP Server -> gRPC Server -> Watcher -> Querier -> Indexer
	
	// 1. 关闭 HTTP 服务器
	if err := m.httpServer.Shutdown(ctx); err != nil {
		shutdownErr = fmt.Errorf("HTTP server shutdown failed: %w", err)
	}
	
	// 2. 关闭 gRPC 服务器
	if err := m.grpcServer.Shutdown(ctx); err != nil {
		shutdownErr = fmt.Errorf("gRPC server shutdown failed: %w", err)
	}
	
	// 3. 关闭文件监控器
	if m.watcher != nil {
		if err := m.watcher.Stop(ctx); err != nil {
			shutdownErr = fmt.Errorf("file watcher shutdown failed: %w", err)
		}
	}
	
	// 4. 关闭查询服务
	if err := m.querier.Shutdown(ctx); err != nil {
		shutdownErr = fmt.Errorf("querier shutdown failed: %w", err)
	}
	
	// 5. 关闭索引服务
	if err := m.indexer.Shutdown(ctx); err != nil {
		shutdownErr = fmt.Errorf("indexer shutdown failed: %w", err)
	}
	
	if shutdownErr != nil {
		return shutdownErr
	}
	
	m.logger.Info("All services stopped successfully")
	return nil
}

// GetIndexer 获取索引服务
func (m *Manager) GetIndexer() *Indexer {
	return m.indexer
}

// GetQuerier 获取查询服务
func (m *Manager) GetQuerier() *Querier {
	return m.querier
}

// GetRegistry 获取插件注册表
func (m *Manager) GetRegistry() *plugins.Registry {
	return m.registry
}

// ReloadPlugins 重新加载插件
func (m *Manager) ReloadPlugins() error {
	if m.config.Parsers.PluginDir == "" {
		return fmt.Errorf("plugin directory not configured")
	}
	
	return m.loader.ReloadAll(m.config.Parsers.PluginDir)
}
