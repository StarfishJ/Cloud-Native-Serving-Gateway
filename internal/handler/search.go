package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"cloud-native-serving-gateway/internal/database"
	"cloud-native-serving-gateway/internal/metrics"
	"cloud-native-serving-gateway/internal/models"
	"cloud-native-serving-gateway/internal/redis"

	"github.com/gin-gonic/gin"
)

type SearchResponse struct {
	Results []ChunkResult `json:"results"`
	Total   int64         `json:"total"`
	Page    int           `json:"page"`
	PageSize int          `json:"page_size"`
}

type ChunkResult struct {
	ID          uint   `json:"id"`
	DocumentID  uint   `json:"document_id"`
	Content     string `json:"content"`
	ChunkIndex  int    `json:"chunk_index"`
	CreatedAt   string `json:"created_at"`
}

// generateCacheKey generate cache key
func generateCacheKey(query string, page, pageSize int) string {
	key := fmt.Sprintf("search:%s:%d:%d", query, page, pageSize)
	hash := sha256.Sum256([]byte(key))
	return "search:" + hex.EncodeToString(hash[:])
}

// Search document search endpoint
// query chunks table, support keyword search, with pagination
// use Redis cache (Cache-Aside pattern) with TTL + Jitter
func (h *Handler) Search(c *gin.Context) {
	// get query parameters
	query := c.Query("query")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	// parameter validation
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// try to get from cache first (Cache-Aside pattern)
	cacheKey := generateCacheKey(query, page, pageSize)
	if cached, err := redis.Get(cacheKey); err == nil {
		var response SearchResponse
		if err := json.Unmarshal([]byte(cached), &response); err == nil {
			// cache hit
			metrics.CacheHitsTotal.WithLabelValues("search").Inc()
			c.JSON(http.StatusOK, response)
			return
		}
	}

	// cache miss
	metrics.CacheMissesTotal.WithLabelValues("search").Inc()

	// cache miss, query from database
	db := database.DB.Model(&models.Chunk{})

	// if there is a keyword, perform fuzzy search
	if query != "" {
		db = db.Where("content ILIKE ?", "%"+query+"%")
	}

	// calculate total
	var total int64
	if err := db.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to count results: " + err.Error(),
		})
		return
	}

	// paginated query
	var chunks []models.Chunk
	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&chunks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to search: " + err.Error(),
		})
		return
	}

	// convert to response format
	results := make([]ChunkResult, len(chunks))
	for i, chunk := range chunks {
		results[i] = ChunkResult{
			ID:         chunk.ID,
			DocumentID: chunk.DocumentID,
			Content:    chunk.Content,
			ChunkIndex: chunk.ChunkIndex,
			CreatedAt:  chunk.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	// build response
	response := SearchResponse{
		Results:  results,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}

	// save to cache with TTL + Jitter (5 minutes base + 0-60 seconds random)
	ttl := 5*time.Minute + time.Duration(rand.Intn(60))*time.Second
	if responseJSON, err := json.Marshal(response); err == nil {
		redis.Set(cacheKey, string(responseJSON), ttl)
	}

	// return results
	c.JSON(http.StatusOK, response)
}

