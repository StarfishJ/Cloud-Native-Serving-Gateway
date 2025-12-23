package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Root API information endpoint
func (h *Handler) Root(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"service": "Cloud-Native Serving Gateway",
		"version": "1.0.0",
		"endpoints": gin.H{
			"GET  /health": "Health check",
			"POST /chat":   "Chat interface",
			"POST /index":  "Document indexing",
			"GET  /search": "Document search",
			"GET  /metrics": "Prometheus metrics",
		},
	})
}

