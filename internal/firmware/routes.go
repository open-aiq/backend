package firmware

import (
	"github.com/gin-gonic/gin"

	"go-aiq-backend/internal/platform/middleware"
)

// RegisterRoutes registers owner (Clerk-authenticated) OTA routes.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET(PathDeviceOta, h.DeviceOta)
	rg.POST(PathApprove, h.Approve)
	rg.POST(PathCancel, h.Cancel)
}

// RegisterPublishRoutes registers the release publishing route, authorized by a shared token.
func (h *Handler) RegisterPublishRoutes(rg *gin.RouterGroup, publishToken string) {
	rg.POST(PathReleases, middleware.StaticBearer(publishToken), h.Publish)
}

// RegisterDeviceRoutes registers routes called by physical devices, behind
// deviceAuth (middleware.DeviceAuth).
func (h *Handler) RegisterDeviceRoutes(rg *gin.RouterGroup, deviceAuth gin.HandlerFunc) {
	rg.GET(PathDeviceCheck, deviceAuth, h.DeviceCheck)
	rg.POST(PathDeviceReport, deviceAuth, h.DeviceReport)
}
