package http

import (
	nethttp "net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"mysso/backend/internal/infra/runtimekv"
)

type inMemoryRateLimiter struct{}

func newInMemoryRateLimiter() *inMemoryRateLimiter {
	return &inMemoryRateLimiter{}
}

func (l *inMemoryRateLimiter) allow(key string, limit int, window time.Duration, _ time.Time) (bool, time.Duration) {
	return runtimekv.Default().AllowRateLimit("http", key, limit, window)
}

func (s *Server) allowRateLimited(c *gin.Context, key string, limit int, window time.Duration) bool {
	allowed, retryAfter := runtimekv.Default().AllowRateLimit("http", key, limit, window)
	if allowed {
		return true
	}
	retrySeconds := int(retryAfter.Seconds())
	if retrySeconds < 1 {
		retrySeconds = 1
	}
	c.Header("Retry-After", strconv.Itoa(retrySeconds))
	c.AbortWithStatusJSON(nethttp.StatusTooManyRequests, gin.H{
		"error":               "too many requests, please try again later",
		"retry_after_seconds": retrySeconds,
	})
	return false
}

func (s *Server) rateLimitIP(bucket string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !s.allowRateLimited(c, "ip:"+bucket+":"+c.ClientIP(), limit, window) {
			return
		}
		c.Next()
	}
}
