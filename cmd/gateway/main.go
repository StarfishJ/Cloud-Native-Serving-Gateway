package main

import (
	"cloud-native-serving-gateway/internal/config"
	"cloud-native-serving-gateway/internal/database"
	"cloud-native-serving-gateway/internal/handler"
	"cloud-native-serving-gateway/internal/kafka"
	"cloud-native-serving-gateway/internal/middleware"
	"cloud-native-serving-gateway/internal/redis"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// load configuration
	cfg := config.Load()

	// initialize database connection
	if err := database.Init(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// initialize Redis connection
	if err := redis.Init(cfg); err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}

	// initialize Kafka producer
	if err := kafka.Init(cfg); err != nil {
		log.Fatalf("Failed to initialize Kafka: %v", err)
	}
	defer kafka.Close()

	// set Gin mode
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// create Gin router
	router := gin.Default()

	// expose Prometheus metrics endpoint
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// apply metrics middleware (record HTTP requests)
	router.Use(middleware.MetricsMiddleware())

	// apply rate limiting middleware to all routes except /health
	router.Use(middleware.RateLimitMiddleware())

	// initialize handler
	h := handler.NewHandler(cfg)

	// register routes
	h.RegisterRoutes(router)

	// start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Gateway server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

