package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	redisclient "github.com/pranjalg1331/event-management/services/redis"
)

// RateLimitMiddleware limits requests per IP or user.
// limit: number of requests allowed per duration
// ttl: duration window (e.g., 1 minute)
func RateLimitMiddleware(limit int, ttl time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		// You can change this to user ID if logged in
		key := fmt.Sprintf("rate:%s", c.ClientIP())

		// Increment counter in Redis
		count, err := redisclient.RDB().Incr(redisclient.Ctx(), key).Result()
		if err != nil {
			// Fail open: allow request if Redis is unavailable
			c.Next()
			return
		}

		// Set TTL on first request
		if count == 1 {
			redisclient.RDB().Expire(redisclient.Ctx(), key, ttl)
		}

		if int(count) > limit {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": fmt.Sprintf("Rate limit exceeded. Max %d requests per %s", limit, ttl),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
