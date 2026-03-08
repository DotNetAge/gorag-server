package grpc

import (
	"context"
	"fmt"
	"net"

	"github.com/DotNetAge/gorag-server/internal/config"
	pb "github.com/DotNetAge/gorag-server/proto"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

// Server gRPC 服务器
type Server struct {
	config *config.ServerConfig
	logger *zap.Logger
	server *grpc.Server
}

// NewServer 创建 gRPC 服务器
func NewServer(cfg *config.ServerConfig, service *Service, logger *zap.Logger) (*Server, error) {
	srv := grpc.NewServer(
		grpc.MaxRecvMsgSize(cfg.GRPC.MaxRecvMsgSize),
		grpc.MaxSendMsgSize(cfg.GRPC.MaxSendMsgSize),
	)
	
	pb.RegisterGoRAGServiceServer(srv, service)
	
	return &Server{
		config: cfg,
		logger: logger,
		server: srv,
	}, nil
}

// Start 启动服务器
func (s *Server) Start(ctx context.Context) error {
	addr := fmt.Sprintf(":%d", s.config.GRPC.Port)
	
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}
	
	s.logger.Info("Starting gRPC server",
		zap.Int("port", s.config.GRPC.Port),
		zap.String("addr", addr))
	
	go func() {
		if err := s.server.Serve(lis); err != nil {
			s.logger.Fatal("Failed to start gRPC server", zap.Error(err))
		}
	}()
	
	return nil
}

// Shutdown 优雅关闭服务器
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("Shutting down gRPC server...")
	
	s.server.GracefulStop()
	
	s.logger.Info("gRPC server stopped")
	return nil
}
