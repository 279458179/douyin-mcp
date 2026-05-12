package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all HTTP routes
func SetupRoutes(appServer *AppServer) *gin.Engine {
	router := gin.Default()

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "douyin-mcp",
			"version": "1.0.0",
		})
	})

	// MCP endpoint - StreamableHTTP handler
	router.Any("/mcp", wrapMCPHandler(appServer.mcpHandler))
	router.Any("/mcp/*path", wrapMCPHandler(appServer.mcpHandler))

	// Optional REST API endpoints
	api := router.Group("/api/v1")
	{
		api.GET("/login/status", appServer.HandleLoginStatusAPI)
		api.POST("/login/qrcode", appServer.HandleLoginQRCodeAPI)
		api.DELETE("/cookies", appServer.HandleDeleteCookiesAPI)
		api.POST("/publish/video", appServer.HandlePublishVideoAPI)
		api.POST("/publish/image-text", appServer.HandlePublishImageTextAPI)
	}

	return router
}

// wrapMCPHandler wraps MCP handler for Gin
func wrapMCPHandler(handler http.Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		handler.ServeHTTP(c.Writer, c.Request)
	}
}