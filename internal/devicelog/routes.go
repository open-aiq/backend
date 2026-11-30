package devicelog

import "github.com/gin-gonic/gin"

// RegisterRoutes registers owner (Clerk-authenticated) log routes.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/devices/:id/logs", h.List)
}

// RegisterDeviceRoutes registers the device log upload route, behind
// deviceAuth (middleware.DeviceAuth).
func (h *Handler) RegisterDeviceRoutes(rg *gin.RouterGroup, deviceAuth gin.HandlerFunc) {
	rg.POST("/device/logs", deviceAuth, h.Upload)
}
