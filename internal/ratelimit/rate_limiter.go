package ratelimit

import (
	"context"
	"fmt"
	"time"

	"cloud-native-serving-gateway/internal/redis"
)

var ctx = context.Background()

// RateLimitConfig rate limit configuration
type RateLimitConfig struct {
	Limit     int           // limit number (e.g. 100)
	Window    time.Duration // time window (e.g. 1 minute)
	BurstSize int           // burst size (token bucket capacity)
}

// CheckRateLimit check if exceeds rate limit (Token Bucket algorithm)
// return: whether allowed, remaining tokens, time to wait
func CheckRateLimit(apiKey string, config RateLimitConfig) (allowed bool, remaining int, retryAfter time.Duration, err error) {
	if redis.Client == nil {
		// Redis not initialized, fallback strategy: allow through
		return true, config.BurstSize, 0, nil
	}

	// Token Bucket key
	key := fmt.Sprintf("ratelimit:token:%s", apiKey)
	
	// calculate the number of tokens to be added per time window
	// e.g. 100 requests/minute, burst=100, then 100/60 ≈ 1.67 tokens per second
	tokensPerSecond := float64(config.Limit) / config.Window.Seconds()
	
	// use Lua script to implement atomic operation
	luaScript := `
		local key = KEYS[1]
		local burst = tonumber(ARGV[1])
		local tokensPerSecond = tonumber(ARGV[2])
		local now = tonumber(ARGV[3])
		
		-- get current token number and last update time
		local bucket = redis.call('HMGET', key, 'tokens', 'lastUpdate')
		local tokens = tonumber(bucket[1]) or burst
		local lastUpdate = tonumber(bucket[2]) or now
		
		-- calculate the elapsed time, supplement tokens
		local elapsed = now - lastUpdate
		local newTokens = math.min(burst, tokens + elapsed * tokensPerSecond)
		
		-- try to consume 1 token
		if newTokens >= 1 then
			newTokens = newTokens - 1
			redis.call('HMSET', key, 'tokens', newTokens, 'lastUpdate', now)
			redis.call('EXPIRE', key, ARGV[4])
			return {1, math.floor(newTokens)}
		else
			-- calculate the time to wait
			local waitTime = (1 - newTokens) / tokensPerSecond
			return {0, math.floor(newTokens), math.ceil(waitTime)}
		end
	`

	// execute Lua script
	now := time.Now().Unix()
	expireSeconds := int(config.Window.Seconds()) + 60 // keep 1 minute extra to prevent key expiration
	
	result, err := redis.Client.Eval(ctx, luaScript, []string{key}, 
		config.BurstSize,           // ARGV[1]
		tokensPerSecond,            // ARGV[2]
		now,                        // ARGV[3]
		expireSeconds,              // ARGV[4]
	).Result()
	
	if err != nil {
		// Redis error, fallback strategy: allow through
		return true, config.BurstSize, 0, err
	}

	// parse results
	results := result.([]interface{})
	allowed = results[0].(int64) == 1
	remaining = int(results[1].(int64))
	
	if !allowed && len(results) > 2 {
		retryAfter = time.Duration(results[2].(int64)) * time.Second
	}

	return allowed, remaining, retryAfter, nil
}

// GetDefaultConfig get default rate limit configuration
func GetDefaultConfig() RateLimitConfig {
	return RateLimitConfig{
		Limit:     100,              // 100 requests/minute
		Window:    1 * time.Minute,  // 1 minute window
		BurstSize: 100,              // allow burst 100 requests
	}
}

// GetConfigByAPIKey get rate limit configuration by API key (different keys have different limits)
func GetConfigByAPIKey(apiKey string) RateLimitConfig {
	// here can return different configurations by apiKey
	// e.g. VIP user has higher limit
	// currently return default configuration
	return GetDefaultConfig()
}

