package service

import (
	"context"
	"fmt"
	"time"

	"github.com/DotNetAge/gorag/core"
	"github.com/DotNetAge/gorag/embedding"
	embeddingOllama "github.com/DotNetAge/gorag/embedding/ollama"
	embeddingOpenAI "github.com/DotNetAge/gorag/embedding/openai"
	"github.com/DotNetAge/gorag/llm"
	llmAnthropic "github.com/DotNetAge/gorag/llm/anthropic"
	llmOllama "github.com/DotNetAge/gorag/llm/ollama"
	llmOpenAI "github.com/DotNetAge/gorag/llm/openai"
	"github.com/DotNetAge/gorag/rag"
	"github.com/DotNetAge/gorag/rag/retrieval"
	"github.com/DotNetAge/gorag/vectorstore"
	"github.com/DotNetAge/gorag/vectorstore/memory"
	"github.com/DotNetAge/gorag/vectorstore/qdrant"
	"github.com/DotNetAge/gorag-server/internal/config"
	"go.uber.org/zap"
)

// Service wraps the gorag Engine and provides high-level operations
type Service struct {
	engine *rag.Engine
	cache  rag.Cache
	logger *zap.Logger
}

// New creates a new Service
func New(cfg *config.Config, logger *zap.Logger) (*Service, error) {
	// Build embedder
	embedder, err := buildEmbedder(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to build embedder: %w", err)
	}

	// Build LLM client
	llmClient, err := buildLLM(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to build LLM: %w", err)
	}

	// Build vector store
	store, err := buildVectorStore(cfg, embedder)
	if err != nil {
		return nil, fmt.Errorf("failed to build vector store: %w", err)
	}

	// Build engine options
	opts := []rag.Option{
		rag.WithVectorStore(store),
		rag.WithEmbedder(embedder),
		rag.WithLLM(llmClient),
		rag.WithConversationManager(rag.NewConversationManager()),
	}

	// Query cache
	cache := rag.NewMemoryCache(1 * time.Hour)
	opts = append(opts, rag.WithCache(cache))

	// Reranker
	reranker := retrieval.NewReranker(llmClient, 5)
	opts = append(opts, rag.WithReranker(reranker))

	// HyDE
	hyde := rag.NewHyDE(llmClient)
	opts = append(opts, rag.WithHyDE(hyde))

	// Context compressor
	compressor := rag.NewContextCompressor(llmClient)
	opts = append(opts, rag.WithContextCompressor(compressor))

	// Multi-hop RAG
	multiHop := retrieval.NewMultiHopRAG(llmClient, embedder, store)
	opts = append(opts, rag.WithMultiHopRAG(multiHop))

	// Create engine
	engine, err := rag.New(opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create engine: %w", err)
	}

	return &Service{
		engine: engine,
		cache:  cache,
		logger: logger,
	}, nil
}

// Index indexes a single source
func (s *Service) Index(ctx context.Context, source core.Source) error {
	return s.engine.Index(ctx, source)
}

// IndexDirectory indexes all files in a directory
func (s *Service) IndexDirectory(ctx context.Context, path string) error {
	return s.engine.IndexDirectory(ctx, path)
}

// Query performs a RAG query
func (s *Service) Query(ctx context.Context, question string, opts rag.QueryOptions) (*rag.Response, error) {
	return s.engine.Query(ctx, question, opts)
}

// QueryStream performs a streaming RAG query
func (s *Service) QueryStream(ctx context.Context, question string, opts rag.QueryOptions) (<-chan rag.StreamResponse, error) {
	return s.engine.QueryStream(ctx, question, opts)
}

// Chat performs a conversational RAG query
func (s *Service) Chat(ctx context.Context, question string, conversationID string, maxHistory int) (*rag.Response, error) {
	opts := rag.ConversationOptions{
		ConversationID: conversationID,
		MaxHistory:     maxHistory,
	}
	return s.engine.QueryWithConversation(ctx, question, opts)
}

// Close closes the service and releases resources
func (s *Service) Close() error {
	if s.cache != nil {
		s.cache.Close()
	}
	return nil
}

// --- Builder helpers ---

func buildEmbedder(cfg *config.Config) (embedding.Provider, error) {
	switch cfg.Embedding.Provider {
	case "openai":
		return embeddingOpenAI.New(embeddingOpenAI.Config{
			APIKey:  cfg.Embedding.APIKey,
			Model:   cfg.Embedding.Model,
			BaseURL: cfg.Embedding.BaseURL,
		})
	case "ollama":
		return embeddingOllama.New(embeddingOllama.Config{
			Model:     cfg.Embedding.Model,
			BaseURL:   cfg.Embedding.BaseURL,
			Dimension: cfg.Embedding.Dimension,
		})
	default:
		return nil, fmt.Errorf("unsupported embedding provider: %s", cfg.Embedding.Provider)
	}
}

func buildLLM(cfg *config.Config) (llm.Client, error) {
	switch cfg.LLM.Provider {
	case "openai":
		return llmOpenAI.New(llmOpenAI.Config{
			APIKey:      cfg.LLM.APIKey,
			Model:       cfg.LLM.Model,
			BaseURL:     cfg.LLM.BaseURL,
			Temperature: cfg.LLM.Temperature,
			MaxTokens:   cfg.LLM.MaxTokens,
		})
	case "anthropic":
		return llmAnthropic.New(llmAnthropic.Config{
			APIKey:      cfg.LLM.APIKey,
			Model:       cfg.LLM.Model,
			BaseURL:     cfg.LLM.BaseURL,
			Temperature: cfg.LLM.Temperature,
			MaxTokens:   cfg.LLM.MaxTokens,
		})
	case "ollama":
		return llmOllama.New(llmOllama.Config{
			Model:       cfg.LLM.Model,
			BaseURL:     cfg.LLM.BaseURL,
			Temperature: cfg.LLM.Temperature,
			MaxTokens:   cfg.LLM.MaxTokens,
		})
	default:
		return nil, fmt.Errorf("unsupported LLM provider: %s", cfg.LLM.Provider)
	}
}

func buildVectorStore(cfg *config.Config, embedder embedding.Provider) (vectorstore.Store, error) {
	switch cfg.VectorStore.Type {
	case "memory":
		return memory.NewStore(), nil
	case "qdrant":
		q := cfg.VectorStore.Qdrant
		return qdrant.NewStore(
			context.Background(),
			fmt.Sprintf("%s:%d", q.Host, q.Port),
			qdrant.WithCollection(q.Collection),
			qdrant.WithDimension(embedder.Dimension()),
		)
	default:
		return nil, fmt.Errorf("unsupported vector store: %s", cfg.VectorStore.Type)
	}
}
