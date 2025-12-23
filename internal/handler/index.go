package handler

import (
	"context"
	"net/http"

	"cloud-native-serving-gateway/internal/database"
	"cloud-native-serving-gateway/internal/kafka"
	"cloud-native-serving-gateway/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type IndexRequest struct {
	Content string `json:"content" binding:"required"`
}

type IndexResponse struct {
	ID      uint   `json:"id"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

// Index asynchronous indexing document endpoint
// receive document, write into documents table (status QUEUED)
// use Redis for queuing and status tracking
// use Kafka for asynchronous processing
// after processing, update documents table status to READY
// if failed, update documents table status to FAILED
// if failed after N retries, send message to DLQ topic
// return document id and status
func (h *Handler) Index(c *gin.Context) {
	var req IndexRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// create document record, status is QUEUED
	doc := models.Document{
		Status:  models.StatusQueued,
		Content: req.Content,
	}

	// save to database
	if err := database.DB.Create(&doc).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to save document: " + err.Error(),
		})
		return
	}

	// generate event ID for idempotency
	eventID := uuid.New().String()

	// send message to Kafka for asynchronous processing
	ctx := context.Background()
	if err := kafka.SendIndexMessage(ctx, eventID, doc.ID, req.Content); err != nil {
		// if Kafka send fails, log error but don't fail the request
		// document is already saved with QUEUED status
		// worker can process it later or we can implement retry mechanism
		c.JSON(http.StatusAccepted, IndexResponse{
			ID:      doc.ID,
			Status:  string(doc.Status),
			Message: "Document queued, but Kafka message send failed: " + err.Error(),
		})
		return
	}

	// return success response
	c.JSON(http.StatusOK, IndexResponse{
		ID:      doc.ID,
		Status:  string(doc.Status),
		Message: "Document queued successfully",
	})
}

