package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// Auth 认证中间件
func Auth() gin.HandlerFunc {
	apiKey := os.Getenv("API_KEY")
	
	return func(c *gin.Context) {
		// 如果没有设置 API_KEY，跳过认证
		if apiKey == "" {
			c.Next()
			return
		}
		
		// 从 Header 获取 API Key
		clientKey := c.GetHeader("Authorization")
		if clientKey == "" {
			clientKey = c.Query("api_key")
		}
		
		// 移除 Bearer 前缀
		clientKey = strings.TrimPrefix(clientKey, "Bearer ")
		
		if clientKey != apiKey {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or missing API key",
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}
