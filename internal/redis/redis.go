package redis

import (
	"context"
	"fmt"
	"log"
	"time"

	"cloud-native-serving-gateway/internal/config"

	"github.com/redis/go-redis/v9"
)

var Client *redis.Client
var ctx = context.Background()

// Init initialize Redis connection
func Init(cfg *config.Config) error {
	// build Redis address
	addr := fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port)

	// create Redis client
	Client = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: cfg.Redis.Password,
		DB:       0, // 使用默认数据库
	})

	// test connection
	if err := Client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Println("Redis connected successfully")
	return nil
}

// Ping check if Redis connection is healthy
func Ping() error {
	if Client == nil {
		return fmt.Errorf("Redis not initialized")
	}

	if err := Client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("Redis ping failed: %w", err)
	}

	return nil
}

// Get get cache value
func Get(key string) (string, error) {
	if Client == nil {
		return "", fmt.Errorf("Redis not initialized")
	}

	val, err := Client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", fmt.Errorf("key not found")
	}
	if err != nil {
		return "", err
	}

	return val, nil
}

// Set set cache value, with TTL
func Set(key string, value string, ttl time.Duration) error {
	if Client == nil {
		return fmt.Errorf("Redis not initialized")
	}

	return Client.Set(ctx, key, value, ttl).Err()
}

// Delete delete cache
func Delete(key string) error {
	if Client == nil {
		return fmt.Errorf("Redis not initialized")
	}

	return Client.Del(ctx, key).Err()
}

