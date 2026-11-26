package middleware

import (
	"sync"
	"time"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/gofiber/fiber/v3"
)

// RateLimiter almacena contadores en memoria por clave.
type RateLimiter struct {
	mu       sync.RWMutex
	visitors map[string]*visitor
	window   time.Duration
	max      int
}

type visitor struct {
	count     int
	expiresAt time.Time
}

// NewRateLimiter crea un rate limiter con ventana deslizante simple por clave.
func NewRateLimiter(window time.Duration, max int) *RateLimiter {
	rl := &RateLimiter{
		visitors: make(map[string]*visitor),
		window:   window,
		max:      max,
	}
	go rl.cleanup()
	return rl
}

func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		rl.mu.Lock()
		for k, v := range rl.visitors {
			if now.After(v.expiresAt) {
				delete(rl.visitors, k)
			}
		}
		rl.mu.Unlock()
	}
}

func (rl *RateLimiter) allow(key string) bool {
	now := time.Now()
	rl.mu.Lock()
	defer rl.mu.Unlock()

	v, exists := rl.visitors[key]
	if !exists || now.After(v.expiresAt) {
		rl.visitors[key] = &visitor{
			count:     1,
			expiresAt: now.Add(rl.window),
		}
		return true
	}

	if v.count >= rl.max {
		return false
	}

	v.count++
	return true
}

// GlobalRateLimit aplica rate limiting global por IP.
func GlobalRateLimit(requestsPerMinute int) fiber.Handler {
	rl := NewRateLimiter(time.Minute, requestsPerMinute)
	return func(c fiber.Ctx) error {
		key := c.IP()
		if key == "" {
			key = "unknown"
		}
		if !rl.allow(key) {
			return c.Status(fiber.StatusTooManyRequests).JSON(dto.ErrorResponse{
				Error:   "rate limit exceeded",
				Message: "too many requests, try again later",
			})
		}
		return c.Next()
	}
}

// RouteRateLimit aplica rate limiting por ruta e IP.
func RouteRateLimit(requestsPerMinute int) fiber.Handler {
	rl := NewRateLimiter(time.Minute, requestsPerMinute)
	return func(c fiber.Ctx) error {
		key := c.IP() + ":" + c.Path()
		if c.IP() == "" {
			key = "unknown:" + c.Path()
		}
		if !rl.allow(key) {
			return c.Status(fiber.StatusTooManyRequests).JSON(dto.ErrorResponse{
				Error:   "rate limit exceeded",
				Message: "too many requests, try again later",
			})
		}
		return c.Next()
	}
}
