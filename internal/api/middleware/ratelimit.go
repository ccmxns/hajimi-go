package middleware

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"hajimi-go/internal/config"
	"hajimi-go/internal/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type RateLimiter struct {
	limiters map[string]*rate.Limiter
	mutex    sync.RWMutex
	rate     rate.Limit
	burst    int
}

func NewRateLimiter(requestsPerMinute int) *RateLimiter {
	return &RateLimiter{
		limiters: make(map[string]*rate.Limiter),
		rate:     rate.Limit(requestsPerMinute) / 60, // 每秒允许的请求数
		burst:    requestsPerMinute,                  // 突发请求数
	}
}

func (rl *RateLimiter) getLimiter(key string) *rate.Limiter {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	limiter, exists := rl.limiters[key]
	if !exists {
		limiter = rate.NewLimiter(rl.rate, rl.burst)
		rl.limiters[key] = limiter
	}

	return limiter
}

// 清理过期的限制器
func (rl *RateLimiter) cleanup() {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	// 简单清理策略：清空所有限制器
	// 在生产环境中，可以使用更智能的清理策略
	rl.limiters = make(map[string]*rate.Limiter)
}

func RateLimitMiddleware(cfg *config.Config) gin.HandlerFunc {
	rateLimiter := NewRateLimiter(cfg.MaxRequestsPerMinute)

	// 定期清理限制器
	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				rateLimiter.cleanup()
			}
		}
	}()

	return func(c *gin.Context) {
		// 每分钟请求限制
		path := c.Request.URL.Path
		minuteKey := fmt.Sprintf("%s:%d", path, time.Now().Unix()/60)

		minuteLimiter := rateLimiter.getLimiter(minuteKey)
		if !minuteLimiter.Allow() {
			c.JSON(http.StatusTooManyRequests, models.ErrorResponse{
				Error: models.ErrorDetail{
					Message: fmt.Sprintf("Too many requests per minute. Limit: %d", cfg.MaxRequestsPerMinute),
					Type:    "rate_limit_exceeded",
				},
			})
			c.Abort()
			return
		}

		// 每天每IP请求限制
		clientIP := c.ClientIP()
		dayKey := fmt.Sprintf("%s:%d", clientIP, time.Now().Unix()/(60*60*24))

		// 创建每日限制器（这里简化处理，实际应该用专门的存储）
		dailyLimiter := rate.NewLimiter(rate.Limit(cfg.MaxRequestsPerDayPerIP)/(24*60*60), cfg.MaxRequestsPerDayPerIP)
		if !dailyLimiter.Allow() {
			c.JSON(http.StatusTooManyRequests, models.ErrorResponse{
				Error: models.ErrorDetail{
					Message: fmt.Sprintf("Too many requests per day from this IP. Limit: %d", cfg.MaxRequestsPerDayPerIP),
					Type:    "rate_limit_exceeded",
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
