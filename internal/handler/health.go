package handler

import (
	"net/http"

	"cloud-native-serving-gateway/internal/database"
	"cloud-native-serving-gateway/internal/redis"

	"github.com/gin-gonic/gin"
)

// HealthCheck health check endpoint
// used for Kubernetes readiness/liveness probes
func (h *Handler) HealthCheck(c *gin.Context) {
	// check database connection
	dbStatus := "healthy"
	if err := database.Ping(); err != nil {
		dbStatus = "unhealthy: " + err.Error()
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":   "unhealthy",
			"service":  "gateway",
			"database": dbStatus,
		})
		return
	}

	// check Redis connection
	redisStatus := "healthy"
	if err := redis.Ping(); err != nil {
		redisStatus = "unhealthy: " + err.Error()
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "healthy",
		"service":  "gateway",
		"database": dbStatus,
		"redis":    redisStatus,
	})
}
