package service

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/DotNetAge/gorag/core"
	"github.com/DotNetAge/gorag/rag"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

// startHTTPServer starts the HTTP server
func (m *Manager) startHTTPServer() (*http.Server, error) {
	router := m.setupHTTPRouter()
	addr := fmt.Sprintf(":%d", m.cfg.Server.HTTP.Port)

	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  time.Duration(m.cfg.Server.HTTP.Timeout) * time.Second,
		WriteTimeout: time.Duration(m.cfg.Server.HTTP.Timeout) * time.Second,
	}

	go func() {
		m.logger.Info("HTTP server starting", zap.String("addr", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			m.logger.Fatal("HTTP server failed", zap.Error(err))
		}
	}()

	return srv, nil
}

// setupHTTPRouter sets up the Gin router with all routes and middleware
func (m *Manager) setupHTTPRouter() *gin.Engine {
	if m.cfg.Logging.Level != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())

	// CORS middleware
	if m.cfg.Server.CORS.Enabled {
		router.Use(m.corsMiddleware())
	}

	// Rate limiting middleware
	if m.cfg.Server.RateLimit.Enabled {
		limiter := rate.NewLimiter(rate.Limit(m.cfg.Server.RateLimit.RPS), m.cfg.Server.RateLimit.Burst)
		router.Use(m.rateLimitMiddleware(limiter))
	}

	// API routes
	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", m.handleHealth)
		v1.POST("/index/file", m.handleIndexFile)
		v1.POST("/index/directory", m.handleIndexDirectory)
		v1.POST("/query", m.handleQuery)
		v1.POST("/chat", m.handleChat)
	}

	return router
}

// HTTP Handlers

func (m *Manager) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
	})
}

type IndexFileRequest struct {
	Path       string `json:"path" binding:"required"`
	Collection string `json:"collection"`
}

func (m *Manager) handleIndexFile(c *gin.Context) {
	var req IndexFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	source := core.Source{
		Type: "", // Auto-detect from extension
		Path: req.Path,
	}

	if err := m.service.Index(c.Request.Context(), source); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "File indexed successfully",
		"path":    req.Path,
	})
}

type IndexDirectoryRequest struct {
	Path       string   `json:"path" binding:"required"`
	Recursive  bool     `json:"recursive"`
	Patterns   []string `json:"patterns"`
	Collection string   `json:"collection"`
}

func (m *Manager) handleIndexDirectory(c *gin.Context) {
	var req IndexDirectoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := m.service.IndexDirectory(c.Request.Context(), req.Path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Directory indexed successfully",
		"path":    req.Path,
	})
}

type QueryRequest struct {
	Query       string `json:"query" binding:"required"`
	TopK        int    `json:"top_k"`
	Collection  string `json:"collection"`
	WithSources bool   `json:"with_sources"`
	Stream      bool   `json:"stream"`
}

func (m *Manager) handleQuery(c *gin.Context) {
	var req QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	topK := req.TopK
	if topK == 0 {
		topK = 5
	}

	opts := rag.QueryOptions{
		TopK:   topK,
		Stream: req.Stream,
	}

	if req.Stream {
		m.handleQueryStream(c, req.Query, opts)
		return
	}

	resp, err := m.service.Query(c.Request.Context(), req.Query, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	result := gin.H{
		"answer": resp.Answer,
	}

	if req.WithSources {
		sources := make([]gin.H, len(resp.Sources))
		for i, src := range resp.Sources {
			sources[i] = gin.H{
				"document": src.Chunk.ID,
				"score":    src.Score,
				"content":  src.Chunk.Content,
			}
		}
		result["sources"] = sources
	}

	c.JSON(http.StatusOK, result)
}

func (m *Manager) handleQueryStream(c *gin.Context, query string, opts rag.QueryOptions) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	respChan, err := m.service.QueryStream(c.Request.Context(), query, opts)
	if err != nil {
		c.SSEvent("error", err.Error())
		return
	}

	c.Stream(func(w io.Writer) bool {
		resp, ok := <-respChan
		if !ok {
			return false
		}
		if resp.Error != nil {
			c.SSEvent("error", resp.Error.Error())
			return false
		}
		if resp.Done {
			c.SSEvent("done", "")
			return false
		}
		c.SSEvent("chunk", resp.Chunk)
		return true
	})
}

type ChatRequest struct {
	Query          string `json:"query" binding:"required"`
	ConversationID string `json:"conversation_id"`
	MaxHistory     int    `json:"max_history"`
}

func (m *Manager) handleChat(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	maxHistory := req.MaxHistory
	if maxHistory == 0 {
		maxHistory = 5
	}

	resp, err := m.service.Chat(c.Request.Context(), req.Query, req.ConversationID, maxHistory)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	sources := make([]gin.H, len(resp.Sources))
	for i, src := range resp.Sources {
		sources[i] = gin.H{
			"document": src.Chunk.ID,
			"score":    src.Score,
			"content":  src.Chunk.Content,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"answer":  resp.Answer,
		"sources": sources,
	})
}

// Middleware

func (m *Manager) corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		cors := m.cfg.Server.CORS
		if len(cors.AllowOrigins) > 0 {
			origin := c.Request.Header.Get("Origin")
			for _, allowedOrigin := range cors.AllowOrigins {
				if allowedOrigin == "*" || allowedOrigin == origin {
					c.Header("Access-Control-Allow-Origin", allowedOrigin)
					break
				}
			}
		}
		if len(cors.AllowMethods) > 0 {
			c.Header("Access-Control-Allow-Methods", strings.Join(cors.AllowMethods, ", "))
		}
		if len(cors.AllowHeaders) > 0 {
			c.Header("Access-Control-Allow-Headers", strings.Join(cors.AllowHeaders, ", "))
		}
		if cors.AllowCredentials {
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func (m *Manager) rateLimitMiddleware(limiter *rate.Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			c.Abort()
			return
		}
		c.Next()
	}
}
