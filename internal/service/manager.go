package service

import (
	"context"
	"fmt"
	"net/http"

	"github.com/DotNetAge/gorag-server/internal/config"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

// Manager manages all services (HTTP, gRPC, and the core RAG engine)
type Manager struct {
	service    *Service
	httpServer *http.Server
	grpcServer *grpc.Server
	cfg        *config.Config
	logger     *zap.Logger
}

// NewManager creates a new service manager
func NewManager(cfg *config.Config, logger *zap.Logger) (*Manager, error) {
	// Create the core service (wraps gorag Engine)
	svc, err := New(cfg, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create service: %w", err)
	}

	return &Manager{
		service: svc,
		cfg:     cfg,
		logger:  logger,
	}, nil
}

// Start starts all services (HTTP and gRPC servers)
func (m *Manager) Start(ctx context.Context) error {
	m.logger.Info("Starting services...")

	// Start HTTP server
	httpSrv, err := m.startHTTPServer()
	if err != nil {
		return fmt.Errorf("failed to start HTTP server: %w", err)
	}
	m.httpServer = httpSrv

	// Start gRPC server
	grpcSrv, err := m.startGRPCServer()
	if err != nil {
		return fmt.Errorf("failed to start gRPC server: %w", err)
	}
	m.grpcServer = grpcSrv

	m.logger.Info("All services started successfully")
	return nil
}

// Shutdown gracefully shuts down all services
func (m *Manager) Shutdown(ctx context.Context) error {
	m.logger.Info("Shutting down services...")

	// Shutdown HTTP server
	if m.httpServer != nil {
		if err := m.httpServer.Shutdown(ctx); err != nil {
			m.logger.Error("HTTP server shutdown error", zap.Error(err))
		}
	}

	// Shutdown gRPC server
	if m.grpcServer != nil {
		m.grpcServer.GracefulStop()
	}

	// Close the core service
	if m.service != nil {
		if err := m.service.Close(); err != nil {
			m.logger.Error("Service close error", zap.Error(err))
		}
	}

	m.logger.Info("All services shut down")
	return nil
}

// GetService returns the underlying service for CLI access
func (m *Manager) GetService() *Service {
	return m.service
}
