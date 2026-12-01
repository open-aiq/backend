package devicelog

import (
	"github.com/gin-gonic/gin"

	"go-aiq-backend/internal/platform/middleware"
)

// RegisterRoutes registers owner (Clerk-authenticated) log routes.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/devices/:id/logs", h.List)
}

// RegisterDeviceRoutes registers the device log upload route, behind
// deviceAuth (middleware.DeviceAuth). The upload limit runs after it because
// it's keyed by the authenticated device, so requests with bad credentials
// aren't counted here. It's in memory: per server instance, reset on restart.
func (h *Handler) RegisterDeviceRoutes(rg *gin.RouterGroup, deviceAuth gin.HandlerFunc) {
	limit := middleware.RateLimit(middleware.NewRateLimiter(UploadsPerWindow, RateWindow), middleware.DeviceKey)
	rg.POST("/device/logs", deviceAuth, limit, h.Upload)
}
