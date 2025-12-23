package handler

import (
	"cloud-native-serving-gateway/internal/config"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	config *config.Config
}

func NewHandler(cfg *config.Config) *Handler {
	return &Handler{
		config: cfg,
	}
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	// root endpoint - API information
	router.GET("/", h.Root)
	
	// health check endpoint (no rate limit)
	// support both HEAD and GET methods for health checks
	router.HEAD("/health", h.HealthCheck)
	router.GET("/health", h.HealthCheck)
	
	// API endpoints with rate limiting (applied via middleware)
	router.POST("/chat", h.Chat)
	router.POST("/index", h.Index)
	router.GET("/search", h.Search)
}

