package service

import (
	"context"

	"github.com/DotNetAge/gorag-server/internal/config"
	"go.uber.org/zap"
)

// Manager 服务管理器
type Manager struct {
	config *config.Config
	logger *zap.Logger
	
	// Services (TODO: implement)
	// indexer   *Indexer
	// querier   *Querier
	// plugins   *PluginManager
}

// NewManager 创建服务管理器
func NewManager(cfg *config.Config, logger *zap.Logger) (*Manager, error) {
	return &Manager{
		config: cfg,
		logger: logger,
	}, nil
}

// Start 启动所有服务
func (m *Manager) Start(ctx context.Context) error {
	m.logger.Info("Starting services...")
	
	// TODO: 启动各个服务组件
	// if err := m.indexer.Start(ctx); err != nil {
	//     return err
	// }
	
	m.logger.Info("All services started")
	return nil
}

// Shutdown 优雅关闭所有服务
func (m *Manager) Shutdown(ctx context.Context) error {
	m.logger.Info("Shutting down services...")
	
	// TODO: 关闭各个服务
	// if err := m.indexer.Shutdown(ctx); err != nil {
	//     return err
	// }
	
	m.logger.Info("All services stopped")
	return nil
}
