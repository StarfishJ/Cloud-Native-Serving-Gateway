package middleware

import (
	"strconv"
	"time"

	"cloud-native-serving-gateway/internal/metrics"

	"github.com/gin-gonic/gin"
)

// MetricsMiddleware Prometheus metrics middleware
// record HTTP request duration and total count
func MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// skip metrics endpoint itself
		if c.Request.URL.Path == "/metrics" {
			c.Next()
			return
		}

		// record start time
		start := time.Now()

		// process request
		c.Next()

		// calculate duration
		duration := time.Since(start).Seconds()

		// get endpoint, method, and status code
		endpoint := c.Request.URL.Path
		method := c.Request.Method
		statusCode := strconv.Itoa(c.Writer.Status())

		// record metrics
		metrics.HTTPRequestDuration.WithLabelValues(endpoint, method, statusCode).Observe(duration)
		metrics.HTTPRequestsTotal.WithLabelValues(endpoint, method, statusCode).Inc()
	}
}

