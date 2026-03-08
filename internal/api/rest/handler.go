package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler HTTP API handler
type Handler struct {
	logger *zap.Logger
}

// NewHandler 创建新的 handler
func NewHandler(logger *zap.Logger) *Handler {
	return &Handler{
		logger: logger,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1")
	{
		api.GET("/health", h.Health)
		api.GET("/stats", h.Stats)
		api.POST("/index/file", h.IndexFile)
		api.POST("/index/directory", h.IndexDirectory)
		api.POST("/query", h.Query)
		api.POST("/chat", h.Chat)
		api.GET("/collections", h.ListCollections)
		api.DELETE("/collection/:name", h.DeleteCollection)
	}
}

// Health 健康检查
func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

// Stats 统计信息
func (h *Handler) Stats(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"total_documents": 0,
		"total_chunks":    0,
		"collections":     []string{},
	})
}

// IndexFile 索引单个文件
func (h *Handler) IndexFile(c *gin.Context) {
	var req IndexFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.logger.Info("Indexing file", zap.String("path", req.Path))
	c.JSON(http.StatusOK, gin.H{"message": "File indexed", "chunks": 0})
}

// IndexDirectory 索引目录
func (h *Handler) IndexDirectory(c *gin.Context) {
	var req IndexDirectoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.logger.Info("Indexing directory", zap.String("path", req.Path))
	c.JSON(http.StatusOK, gin.H{"message": "Directory indexed", "files": 0, "chunks": 0})
}

// Query 查询
func (h *Handler) Query(c *gin.Context) {
	var req QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.logger.Info("Query", zap.String("query", req.Query))
	c.JSON(http.StatusOK, gin.H{"answer": "Placeholder response", "sources": []Source{}})
}

// Chat 对话式查询
func (h *Handler) Chat(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.logger.Info("Chat", zap.String("query", req.Query))
	c.JSON(http.StatusOK, gin.H{"answer": "Placeholder chat response"})
}

// ListCollections 列出集合
func (h *Handler) ListCollections(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"collections": []string{"default"}})
}

// DeleteCollection 删除集合
func (h *Handler) DeleteCollection(c *gin.Context) {
	name := c.Param("name")
	h.logger.Info("Deleting collection", zap.String("name", name))
	c.JSON(http.StatusOK, gin.H{"message": "Collection deleted"})
}

// 请求/响应结构
type IndexFileRequest struct {
	Path       string            `json:"path"`
	Collection string            `json:"collection,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

type IndexDirectoryRequest struct {
	Path       string   `json:"path"`
	Recursive  bool     `json:"recursive,omitempty"`
	Patterns   []string `json:"patterns,omitempty"`
	Collection string   `json:"collection,omitempty"`
}

type QueryRequest struct {
	Query       string `json:"query"`
	TopK        int    `json:"top_k,omitempty"`
	Collection  string `json:"collection,omitempty"`
	WithSources bool   `json:"with_sources,omitempty"`
}

type ChatRequest struct {
	Query       string    `json:"query"`
	History     []Message `json:"history,omitempty"`
	Collection  string    `json:"collection,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Source struct {
	Document string  `json:"document"`
	Score    float64 `json:"score"`
	Content  string  `json:"content"`
}
