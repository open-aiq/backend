package airquality

import "github.com/gin-gonic/gin"

// RegisterRoutes registers air quality routes on the given router group.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET(PathCurrent, h.GetCurrent)
	rg.GET(PathHistorical, h.GetHistorical)
	rg.GET(PathCustom, h.GetCustomRange)
	rg.GET(PathDeviceCurrent, h.GetDeviceCurrent)
	rg.GET(PathDeviceHistorical, h.GetDeviceHistorical)
}

// RegisterPublicRoutes registers the routes that need no sign-in.
func (h *Handler) RegisterPublicRoutes(rg *gin.RouterGroup) {
	rg.GET(PathPublicDeviceCurrent, h.GetPublicDeviceCurrent)
	rg.GET(PathPublicDeviceHistorical, h.GetPublicDeviceHistorical)
	rg.GET(PathPublicMapDevices, h.GetPublicMapDevices)
}
