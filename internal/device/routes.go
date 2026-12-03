package device

import (
	"github.com/gin-gonic/gin"
	"go-aiq-backend/internal/platform/middleware"
)

// RegisterRoutes registers device routes on the given router group.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	// Registering a device and rotating its key hand out a secret that only
	// the mobile app can deliver to the monitor over BLE.
	rg.POST(PathDevices, middleware.RequireNativeClient(), h.Create)
	rg.GET(PathDevices, h.List)
	rg.PATCH(PathDevice, h.Update)
	rg.POST(PathRotateKey, middleware.RequireNativeClient(), h.RotateKey)
	rg.DELETE(PathDevice, h.Delete)
}

// RegisterPublicRoutes registers the routes that need no sign-in.
func (h *Handler) RegisterPublicRoutes(rg *gin.RouterGroup) {
	rg.GET(PathPublicDevices, h.ListPublic)
	rg.GET(PathPublicDevice, h.GetPublic)
}
