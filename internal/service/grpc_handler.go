package service

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/DotNetAge/gorag/core"
	"github.com/DotNetAge/gorag/rag"
	pb "github.com/DotNetAge/gorag-server/proto"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// grpcServer implements the gRPC GoRAGService
type grpcServer struct {
	pb.UnimplementedGoRAGServiceServer
	service *Service
	logger  *zap.Logger
}

// startGRPCServer starts the gRPC server
func (m *Manager) startGRPCServer() (*grpc.Server, error) {
	addr := fmt.Sprintf(":%d", m.cfg.Server.GRPC.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("failed to listen: %w", err)
	}

	grpcSrv := grpc.NewServer(
		grpc.MaxRecvMsgSize(m.cfg.Server.GRPC.MaxRecvMsgSize),
	)

	server := &grpcServer{
		service: m.service,
		logger:  m.logger,
	}
	pb.RegisterGoRAGServiceServer(grpcSrv, server)

	go func() {
		m.logger.Info("gRPC server starting", zap.String("addr", addr))
		if err := grpcSrv.Serve(lis); err != nil {
			m.logger.Fatal("gRPC server failed", zap.Error(err))
		}
	}()

	return grpcSrv, nil
}

// Health returns the health status
func (s *grpcServer) Health(ctx context.Context, req *pb.HealthRequest) (*pb.HealthResponse, error) {
	return &pb.HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().Unix(),
	}, nil
}

// IndexFile indexes a single file
func (s *grpcServer) IndexFile(ctx context.Context, req *pb.IndexFileRequest) (*pb.IndexResponse, error) {
	source := core.Source{
		Type: "", // Auto-detect from extension
		Path: req.Path,
	}

	if err := s.service.Index(ctx, source); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to index file: %v", err)
	}

	return &pb.IndexResponse{
		Message: "File indexed successfully",
		Chunks:  0, // TODO: Return actual chunk count
	}, nil
}

// IndexDirectory indexes a directory
func (s *grpcServer) IndexDirectory(ctx context.Context, req *pb.IndexDirectoryRequest) (*pb.IndexDirectoryResponse, error) {
	if err := s.service.IndexDirectory(ctx, req.Path); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to index directory: %v", err)
	}

	return &pb.IndexDirectoryResponse{
		Message: "Directory indexed successfully",
		Files:   0, // TODO: Return actual file count
		Chunks:  0, // TODO: Return actual chunk count
	}, nil
}

// Query performs a RAG query
func (s *grpcServer) Query(ctx context.Context, req *pb.QueryRequest) (*pb.QueryResponse, error) {
	topK := int(req.TopK)
	if topK == 0 {
		topK = 5
	}

	opts := rag.QueryOptions{
		TopK: topK,
	}

	resp, err := s.service.Query(ctx, req.Query, opts)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "query failed: %v", err)
	}

	sources := make([]*pb.Source, len(resp.Sources))
	for i, src := range resp.Sources {
		sources[i] = &pb.Source{
			Document: src.Chunk.ID,
			Score:    float64(src.Score),
			Content:  src.Chunk.Content,
		}
	}

	return &pb.QueryResponse{
		Answer:  resp.Answer,
		Sources: sources,
	}, nil
}

// Chat performs a conversational RAG query
func (s *grpcServer) Chat(ctx context.Context, req *pb.ChatRequest) (*pb.ChatResponse, error) {
	// Use max_tokens field as max_history for now
	maxHistory := int(req.MaxTokens)
	if maxHistory == 0 {
		maxHistory = 5
	}

	resp, err := s.service.Chat(ctx, req.Query, req.Collection, maxHistory)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "chat failed: %v", err)
	}

	sources := make([]*pb.Source, len(resp.Sources))
	for i, src := range resp.Sources {
		sources[i] = &pb.Source{
			Document: src.Chunk.ID,
			Score:    float64(src.Score),
			Content:  src.Chunk.Content,
		}
	}

	return &pb.ChatResponse{
		Answer:  resp.Answer,
		Sources: sources,
	}, nil
}

// ListCollections lists all collections
func (s *grpcServer) ListCollections(ctx context.Context, req *pb.ListCollectionsRequest) (*pb.ListCollectionsResponse, error) {
	// For now, return a default collection
	// TODO: Implement actual collection management
	return &pb.ListCollectionsResponse{
		Collections: []string{"default"},
	}, nil
}

// DeleteCollection deletes a collection
func (s *grpcServer) DeleteCollection(ctx context.Context, req *pb.DeleteCollectionRequest) (*pb.DeleteCollectionResponse, error) {
	// TODO: Implement collection deletion
	return nil, status.Error(codes.Unimplemented, "collection management not yet implemented")
}
