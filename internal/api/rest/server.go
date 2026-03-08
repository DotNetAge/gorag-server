package rest

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/DotNetAge/gorag-server/internal/config"
	"go.uber.org/zap"
)

// Server HTTP 服务器
type Server struct {
	config *config.ServerConfig
	logger *zap.Logger
	server *http.Server
}

// NewServer 创建 HTTP 服务器
func NewServer(cfg *config.ServerConfig, handler *Handler, logger *zap.Logger) (*Server, error) {
	router := SetupRouter(cfg, handler, logger)
	
	addr := fmt.Sprintf(":%d", cfg.HTTP.Port)
	
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.HTTP.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.HTTP.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.HTTP.IdleTimeout) * time.Second,
	}
	
	return &Server{
		config: cfg,
		logger: logger,
		server: srv,
	}, nil
}

// Start 启动服务器
func (s *Server) Start(ctx context.Context) error {
	s.logger.Info("Starting HTTP server",
		zap.Int("port", s.config.HTTP.Port),
		zap.String("addr", s.server.Addr))
	
	go func() {
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Fatal("Failed to start HTTP server", zap.Error(err))
		}
	}()
	
	return nil
}

// Shutdown 优雅关闭服务器
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("Shutting down HTTP server...")
	
	if err := s.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("HTTP server shutdown error: %w", err)
	}
	
	s.logger.Info("HTTP server stopped")
	return nil
}
