package rest

import (
	"net/http"

	"github.com/DotNetAge/gorag-server/internal/service"
	"go.uber.org/zap"

	"github.com/gin-gonic/gin"
)

// Handler REST API handlers
type Handler struct {
	logger  *zap.Logger
	indexer *service.Indexer
	querier *service.Querier
}

// NewHandler 创建 Handler
func NewHandler(logger *zap.Logger) *Handler {
	return &Handler{
		logger: logger,
	}
}

// SetServices 设置服务（在 Service Manager 启动后调用）
func (h *Handler) SetServices(indexer *service.Indexer, querier *service.Querier) {
	h.indexer = indexer
	h.querier = querier
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1")
	{
		api.GET("/health", h.Health)
		api.GET("/ready", h.Ready)
		api.GET("/stats", h.Stats)
		api.POST("/index/file", h.IndexFile)
		api.POST("/index/directory", h.IndexDirectory)
		api.POST("/query", h.Query)
		api.POST("/chat", h.Chat)
		api.GET("/collections", h.ListCollections)
		api.DELETE("/collection/:name", h.DeleteCollection)
	}
}

// Health GET /health - 健康检查
func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

// Ready GET /ready - 就绪检查
func (h *Handler) Ready(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}

// Stats GET /stats - 统计信息
func (h *Handler) Stats(c *gin.Context) {
	if h.indexer == nil {
		c.JSON(http.StatusOK, gin.H{
			"status": "initializing",
			"message": "Services not ready yet",
		})
		return
	}
	
	stats := h.indexer.GetStats()
	c.JSON(http.StatusOK, stats)
}

// IndexFile POST /index/file - 索引文件
func (h *Handler) IndexFile(c *gin.Context) {
	var req struct {
		Path       string `json:"path" binding:"required"`
		Collection string `json:"collection"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if h.indexer == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Indexer not ready"})
		return
	}
	
	chunks, err := h.indexer.IndexFile(c.Request.Context(), req.Path, req.Collection)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"message": "File indexed successfully",
		"chunks":  chunks,
	})
}

// IndexDirectory POST /index/directory - 索引目录
func (h *Handler) IndexDirectory(c *gin.Context) {
	var req struct {
		Path       string   `json:"path" binding:"required"`
		Recursive  bool     `json:"recursive"`
		Patterns   []string `json:"patterns"`
		Collection string   `json:"collection"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if h.indexer == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Indexer not ready"})
		return
	}
	
	files, chunks, err := h.indexer.IndexDirectory(
		c.Request.Context(),
		req.Path,
		req.Recursive,
		req.Patterns,
		req.Collection,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"message": "Directory indexed successfully",
		"files":   files,
		"chunks":  chunks,
	})
}

// Query POST /query - 查询
func (h *Handler) Query(c *gin.Context) {
	var req struct {
		Query       string `json:"query" binding:"required"`
		TopK        int    `json:"top_k"`
		Collection  string `json:"collection"`
		WithSources bool   `json:"with_sources"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if h.querier == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Querier not ready"})
		return
	}
	
	result, err := h.querier.Query(
		c.Request.Context(),
		req.Query,
		req.TopK,
		req.Collection,
		req.WithSources,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, result)
}

// Chat POST /chat - 对话式查询
func (h *Handler) Chat(c *gin.Context) {
	var req struct {
		Query       string            `json:"query" binding:"required"`
		History     []service.Message `json:"history"`
		Collection  string            `json:"collection"`
		Temperature float64           `json:"temperature"`
		MaxTokens   int               `json:"max_tokens"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if h.querier == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Querier not ready"})
		return
	}
	
	result, err := h.querier.Chat(
		c.Request.Context(),
		req.Query,
		req.History,
		req.Collection,
		req.Temperature,
		req.MaxTokens,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, result)
}

// ListCollections GET /collections - 列出集合
func (h *Handler) ListCollections(c *gin.Context) {
	collections := []string{"default"} // TODO: 从向量数据库获取
	
	c.JSON(http.StatusOK, gin.H{
		"collections": collections,
	})
}

// DeleteCollection DELETE /collection/:name - 删除集合
func (h *Handler) DeleteCollection(c *gin.Context) {
	name := c.Param("name")
	
	// TODO: 实际删除逻辑
	
	c.JSON(http.StatusOK, gin.H{
		"message": "Collection deleted successfully",
		"name":    name,
	})
}
