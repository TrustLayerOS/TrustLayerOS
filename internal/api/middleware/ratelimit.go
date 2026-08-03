package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RateLimit enforces per-API-key rate limiting using a Redis sliding window counter.
// limit: max requests per window; window: duration of the window.
func RateLimit(rdb *redis.Client, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Identify the caller by org ID (or fallback to IP)
		orgID, exists := c.Get(ContextOrgID)
		var key string
		if exists {
			key = fmt.Sprintf("ratelimit:%s", orgID)
		} else {
			key = fmt.Sprintf("ratelimit:ip:%s", c.ClientIP())
		}

		ctx := context.Background()

		// Increment counter and set TTL if new
		count, err := rdb.Incr(ctx, key).Result()
		if err != nil {
			// On Redis failure, allow request through (fail open for availability)
			c.Next()
			return
		}

		if count == 1 {
			// Set TTL on first request in window
			rdb.Expire(ctx, key, window)
		}

		if count > int64(limit) {
			ttl, _ := rdb.TTL(ctx, key).Result()
			c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(ttl).Unix()))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":   "rate_limit_exceeded",
				"message": fmt.Sprintf("Rate limit of %d requests per %s exceeded", limit, window),
				"retry_after_seconds": ttl.Seconds(),
			})
			return
		}

		remaining := int64(limit) - count
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

		c.Next()
	}
}
