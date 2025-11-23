package middleware

import (
	"gemini-api-backend/config"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/time/rate"
)

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type RateLimiterStore struct {
	visitors map[string]*visitor
	mu       sync.RWMutex
	limit    rate.Limit
	burst    int
}

func NewRateLimiterStore(requestsPerWindow int, windowSeconds int) *RateLimiterStore {
	store := &RateLimiterStore{
		visitors: make(map[string]*visitor),
		limit:    rate.Limit(float64(requestsPerWindow) / float64(windowSeconds)),
		burst:    requestsPerWindow,
	}

	go store.cleanupVisitors()

	return store
}

func (store *RateLimiterStore) getVisitor(ip string) *rate.Limiter {
	store.mu.Lock()
	defer store.mu.Unlock()

	v, exists := store.visitors[ip]
	if !exists {
		limiter := rate.NewLimiter(store.limit, store.burst)
		store.visitors[ip] = &visitor{
			limiter:  limiter,
			lastSeen: time.Now(),
		}
		return limiter
	}

	v.lastSeen = time.Now()
	return v.limiter
}

func (store *RateLimiterStore) cleanupVisitors() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		store.mu.Lock()
		for ip, v := range store.visitors {
			if time.Since(v.lastSeen) > 10*time.Minute {
				delete(store.visitors, ip)
			}
		}
		store.mu.Unlock()
	}
}

func RateLimiter(cfg *config.Config) fiber.Handler {
	store := NewRateLimiterStore(cfg.RateLimit, cfg.RateWindow)

	return func(c *fiber.Ctx) error {
		ip := c.IP()
		limiter := store.getVisitor(ip)

		if !limiter.Allow() {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Rate limit exceeded",
				"code":  429,
				"retry_after": cfg.RateWindow,
			})
		}

		return c.Next()
	}
}
