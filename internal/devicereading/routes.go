package devicereading

import "github.com/gin-gonic/gin"

// RegisterRoutes registers the reading upload route, behind deviceAuth
// (middleware.DeviceAuth).
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, deviceAuth gin.HandlerFunc) {
	rg.POST("/data", deviceAuth, h.Upload)
}
