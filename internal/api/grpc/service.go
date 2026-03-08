package grpc

import (
	"context"
	"time"

	"github.com/DotNetAge/gorag-server/internal/service"
	pb "github.com/DotNetAge/gorag-server/proto"
	"go.uber.org/zap"
)

// Service gRPC 服务实现
type Service struct {
	pb.UnimplementedGoRAGServiceServer
	logger  *zap.Logger
	indexer *service.Indexer
	querier *service.Querier
}

// NewService 创建 gRPC 服务
func NewService(logger *zap.Logger, indexer *service.Indexer, querier *service.Querier) *Service {
	return &Service{
		logger:  logger,
		indexer: indexer,
		querier: querier,
	}
}

// Health 健康检查
func (s *Service) Health(ctx context.Context, req *pb.HealthRequest) (*pb.HealthResponse, error) {
	return &pb.HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().Unix(),
	}, nil
}

// IndexFile 索引文件
func (s *Service) IndexFile(ctx context.Context, req *pb.IndexFileRequest) (*pb.IndexResponse, error) {
	s.logger.Info("gRPC IndexFile",
		zap.String("path", req.Path),
		zap.String("collection", req.Collection))
	
	chunks, err := s.indexer.IndexFile(ctx, req.Path, req.Collection)
	if err != nil {
		return nil, err
	}
	
	return &pb.IndexResponse{
		Message: "File indexed successfully",
		Chunks:  int32(chunks),
	}, nil
}

// IndexDirectory 索引目录
func (s *Service) IndexDirectory(ctx context.Context, req *pb.IndexDirectoryRequest) (*pb.IndexDirectoryResponse, error) {
	s.logger.Info("gRPC IndexDirectory",
		zap.String("path", req.Path),
		zap.Bool("recursive", req.Recursive),
		zap.Strings("patterns", req.Patterns))
	
	files, chunks, err := s.indexer.IndexDirectory(
		ctx,
		req.Path,
		req.Recursive,
		req.Patterns,
		req.Collection,
	)
	if err != nil {
		return nil, err
	}
	
	return &pb.IndexDirectoryResponse{
		Message: "Directory indexed successfully",
		Files:   int32(files),
		Chunks:  int32(chunks),
	}, nil
}

// Query 查询
func (s *Service) Query(ctx context.Context, req *pb.QueryRequest) (*pb.QueryResponse, error) {
	s.logger.Info("gRPC Query",
		zap.String("query", req.Query),
		zap.Int32("top_k", req.TopK))
	
	result, err := s.querier.Query(
		ctx,
		req.Query,
		int(req.TopK),
		req.Collection,
		req.WithSources,
	)
	if err != nil {
		return nil, err
	}
	
	sources := make([]*pb.Source, len(result.Sources))
	for i, src := range result.Sources {
		sources[i] = &pb.Source{
			Document: src.Document,
			Score:    src.Score,
			Content:  src.Content,
		}
	}
	
	return &pb.QueryResponse{
		Answer:  result.Answer,
		Sources: sources,
	}, nil
}

// Chat 对话式查询
func (s *Service) Chat(ctx context.Context, req *pb.ChatRequest) (*pb.ChatResponse, error) {
	s.logger.Info("gRPC Chat",
		zap.String("query", req.Query),
		zap.Int("history_len", len(req.History)))
	
	history := make([]service.Message, len(req.History))
	for i, msg := range req.History {
		history[i] = service.Message{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}
	
	result, err := s.querier.Chat(
		ctx,
		req.Query,
		history,
		req.Collection,
		req.Temperature,
		int(req.MaxTokens),
	)
	if err != nil {
		return nil, err
	}
	
	sources := make([]*pb.Source, len(result.Sources))
	for i, src := range result.Sources {
		sources[i] = &pb.Source{
			Document: src.Document,
			Score:    src.Score,
			Content:  src.Content,
		}
	}
	
	return &pb.ChatResponse{
		Answer:  result.Answer,
		Sources: sources,
	}, nil
}

// ListCollections 列出集合
func (s *Service) ListCollections(ctx context.Context, req *pb.ListCollectionsRequest) (*pb.ListCollectionsResponse, error) {
	collections := []string{"default"} // TODO: 从向量数据库获取
	
	return &pb.ListCollectionsResponse{
		Collections: collections,
	}, nil
}

// DeleteCollection 删除集合
func (s *Service) DeleteCollection(ctx context.Context, req *pb.DeleteCollectionRequest) (*pb.DeleteCollectionResponse, error) {
	s.logger.Info("gRPC DeleteCollection", zap.String("name", req.Name))
	
	// TODO: 实际删除逻辑
	
	return &pb.DeleteCollectionResponse{
		Message: "Collection deleted successfully",
		Name:    req.Name,
	}, nil
}
