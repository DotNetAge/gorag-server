package rest

import (
	"github.com/DotNetAge/gorag-server/internal/api/middleware"
	"github.com/DotNetAge/gorag-server/internal/config"
	"go.uber.org/zap"

	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由
func SetupRouter(cfg *config.ServerConfig, handler *Handler, logger *zap.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	
	router := gin.New()
	
	// 全局中间件
	router.Use(middleware.Recovery(logger))
	router.Use(middleware.Logging(logger))
	
	// CORS
	if cfg.CORS.Enabled {
		corsConfig := &middleware.CORSConfig{
			AllowOrigins:     cfg.CORS.AllowOrigins,
			AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
			AllowCredentials: cfg.CORS.AllowCredentials,
		}
		router.Use(middleware.CORS(corsConfig))
	}
	
	// Rate Limiting
	if cfg.RateLimit.Enabled {
		router.Use(middleware.RateLimit(cfg.RateLimit.RPS, cfg.RateLimit.Burst))
	}
	
	// 健康检查（不需要认证）
	router.GET("/health", handler.Health)
	router.GET("/ready", handler.Ready)
	
	// API v1 路由组
	api := router.Group("/api/v1")
	{
		// 应用认证中间件（如果配置了 API_KEY）
		api.Use(middleware.Auth())
		
		// Stats
		api.GET("/stats", handler.Stats)
		
		// Indexing
		api.POST("/index/file", handler.IndexFile)
		api.POST("/index/directory", handler.IndexDirectory)
		
		// Query
		api.POST("/query", handler.Query)
		api.POST("/chat", handler.Chat)
		
		// Collections
		api.GET("/collections", handler.ListCollections)
		api.DELETE("/collection/:name", handler.DeleteCollection)
	}
	
	return router
}
