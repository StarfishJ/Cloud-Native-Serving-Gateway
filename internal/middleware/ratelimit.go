package middleware

import (
	"net/http"
	"strconv"

	"cloud-native-serving-gateway/internal/ratelimit"

	"github.com/gin-gonic/gin"
)

// RateLimitMiddleware rate limiting middleware
// get API Key from request header, check rate limit
func RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// skip health check endpoint
		if c.Request.URL.Path == "/health" {
			c.Next()
			return
		}

		// get API Key from request header (use default if not provided)
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			apiKey = "default" // default key
		}

		// get rate limit configuration for this API Key
		config := ratelimit.GetConfigByAPIKey(apiKey)

		// check rate limit
		allowed, remaining, retryAfter, err := ratelimit.CheckRateLimit(apiKey, config)
		if err != nil {
			// Redis error, fallback strategy: allow through, but log error
			c.Next()
			return
		}

		// set response headers
		c.Header("X-RateLimit-Limit", strconv.Itoa(config.Limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-Window", config.Window.String())

		if !allowed {
			// rate limit exceeded, return 429
			c.Header("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":       "Rate limit exceeded",
				"retry_after": int(retryAfter.Seconds()),
				"limit":       config.Limit,
				"window":      config.Window.String(),
			})
			c.Abort()
			return
		}

		// passed rate limit check, continue processing request
		c.Next()
	}
}

