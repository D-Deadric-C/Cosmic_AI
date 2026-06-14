package middleware

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

// RateLimit applies a fixed-window limiter keyed by user + route class, backed
// by Redis so limits hold across horizontally-scaled gateway replicas.
func RateLimit(rdb *redis.Client, class string, limit int, window time.Duration) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if rdb == nil {
			return c.Next()
		}
		subject := UserID(c).String()
		if subject == "" {
			subject = c.IP()
		}
		key := "rl:" + class + ":" + subject

		count, err := rdb.Incr(c.UserContext(), key).Result()
		if err != nil {
			return c.Next() // fail open on limiter outage
		}
		if count == 1 {
			rdb.Expire(c.UserContext(), key, window)
		}
		c.Set("X-RateLimit-Limit", strconv.Itoa(limit))
		remaining := limit - int(count)
		if remaining < 0 {
			remaining = 0
		}
		c.Set("X-RateLimit-Remaining", strconv.Itoa(remaining))

		if int(count) > limit {
			c.Set("Retry-After", strconv.Itoa(int(window.Seconds())))
			return fiber.NewError(fiber.StatusTooManyRequests, "rate limit exceeded")
		}
		return c.Next()
	}
}
