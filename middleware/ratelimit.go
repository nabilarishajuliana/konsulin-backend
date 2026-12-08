package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)
// RateLimiter membatasi 60 request per menit per IP. Dipakai untuk mencegah
// penyalahgunaan endpoint publik seperti login dan register.
func RateLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        60,
		Expiration: time.Minute,
	})
}
