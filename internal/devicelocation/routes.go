package devicelocation

import (
	"github.com/gin-gonic/gin"

	"go-aiq-backend/internal/platform/middleware"
)

// RegisterRoutes registers owner (Clerk-authenticated) location routes.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET(PathLocations, h.List)
	rg.POST(PathLocations, h.Add)
}

// RegisterDeviceRoutes registers the monitor's location route, behind
// deviceAuth (middleware.DeviceAuth). The limit runs after it because it's
// keyed by the authenticated device. It's in memory: per server instance,
// reset on restart.
func (h *Handler) RegisterDeviceRoutes(rg *gin.RouterGroup, deviceAuth gin.HandlerFunc) {
	limit := middleware.RateLimit(middleware.NewRateLimiter(UploadsPerWindow, RateWindow), middleware.DeviceKey)
	rg.POST(PathUpload, deviceAuth, limit, h.Upload)
}
