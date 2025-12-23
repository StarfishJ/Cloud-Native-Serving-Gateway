package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ChatRequest struct {
	Message string `json:"message" binding:"required"`
}

type ChatResponse struct {
	Response string `json:"response"`
}

// Chat chat interface (Mock implementation)
// initially mock return, can be replaced with OpenAI/Claude etc.
func (h *Handler) Chat(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Mock response
	response := ChatResponse{
		Response: "This is a mock response. You said: " + req.Message,
	}

	c.JSON(http.StatusOK, response)
}

