package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"douyin-mcp/configs"
	"douyin-mcp/douyin"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// AppServer wraps the MCP server and HTTP server
type AppServer struct {
	service      *DouyinService
	mcpServer    *mcp.Server
	mcpHandler   http.Handler
	httpServer   *http.Server
	router       *gin.Engine
	port         int
}

// NewAppServer creates a new AppServer
func NewAppServer(service *DouyinService) *AppServer {
	// Initialize MCP server
	mcpServer := InitMCPServer(service)

	// Create MCP handler using StreamableHTTP transport
	mcpHandler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return mcpServer
	}, nil)

	app := &AppServer{
		service:    service,
		mcpServer:  mcpServer,
		mcpHandler: mcpHandler,
		port:       configs.GetPort(),
	}

	// Setup routes
	app.router = SetupRoutes(app)

	// Create HTTP server
	app.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", app.port),
		Handler:      app.router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return app
}

// Start starts the server
func (s *AppServer) Start() error {
	logrus.Infof("Starting Douyin MCP server on port %d", s.port)
	logrus.Infof("MCP endpoint: http://localhost:%d/mcp", s.port)
	logrus.Infof("Health check: http://localhost:%d/health", s.port)

	// Start server in goroutine
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		logrus.Errorf("Server shutdown error: %v", err)
		return err
	}

	// Close service
	if err := s.service.Close(); err != nil {
		logrus.Errorf("Service close error: %v", err)
	}

	logrus.Info("Server stopped")
	return nil
}

// Stop stops the server
func (s *AppServer) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return err
	}

	return s.service.Close()
}

// HandleLoginStatusAPI handles REST API login status
func (s *AppServer) HandleLoginStatusAPI(c *gin.Context) {
	result := s.service.HandleCheckLoginStatus(c.Request.Context())

	c.JSON(200, gin.H{
		"phase":    result.Phase,
		"success":  result.Success,
		"message":  result.Message,
		"need_sms": result.NeedSMS,
	})
}

// HandleLoginQRCodeAPI handles REST API QR code request
func (s *AppServer) HandleLoginQRCodeAPI(c *gin.Context) {
	result := s.service.HandleGetLoginQRCode(c.Request.Context())

	if result.QRImage != "" {
		c.JSON(200, gin.H{
			"phase":    result.Phase,
			"qr_image": result.QRImage,
			"message":  result.Message,
		})
		return
	}

	c.JSON(500, gin.H{
		"error":  "Failed to get QR code",
		"message": result.Message,
	})
}

// HandleDeleteCookiesAPI handles REST API delete cookies
func (s *AppServer) HandleDeleteCookiesAPI(c *gin.Context) {
	message := s.service.HandleDeleteCookies(c.Request.Context())

	c.JSON(200, gin.H{
		"message": message,
	})
}

// HandlePublishVideoAPI handles REST API video publish
func (s *AppServer) HandlePublishVideoAPI(c *gin.Context) {
	var req douyin.PublishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	result := s.service.HandlePublishVideo(c.Request.Context(), &req)

	c.JSON(200, gin.H{
		"success":   result.Success,
		"aweme_id":  result.AwemeID,
		"message":   result.Message,
		"publish_at": result.PublishAt,
	})
}

// HandlePublishImageTextAPI handles REST API image-text publish
func (s *AppServer) HandlePublishImageTextAPI(c *gin.Context) {
	var req douyin.PublishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	result := s.service.HandlePublishImageText(c.Request.Context(), &req)

	c.JSON(200, gin.H{
		"success":   result.Success,
		"message":   result.Message,
		"publish_at": result.PublishAt,
	})
}