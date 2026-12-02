package devicereading

import (
	"time"

	"github.com/gin-gonic/gin"

	"go-aiq-backend/internal/platform/middleware"
)

// Devices upload once every 10 minutes. The limit is generous so retries and
// reboots never trip it, while a runaway device can't flood the table.
const (
	uploadsPerWindow = 30
	uploadWindow     = time.Minute
)

// RegisterRoutes registers the reading upload route, behind deviceAuth
// (middleware.DeviceAuth). The limiter runs after it because it's keyed by the
// authenticated device: keying on the unauthenticated X-Device-ID header would
// let anyone lock a device out, so requests with bad credentials aren't
// limited here and still reach the credential lookup. It's in memory: per
// server instance, reset on restart.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, deviceAuth gin.HandlerFunc) {
	limit := middleware.RateLimit(middleware.NewRateLimiter(uploadsPerWindow, uploadWindow), middleware.DeviceKey)
	rg.POST(PathUpload, deviceAuth, limit, h.Upload)
}
