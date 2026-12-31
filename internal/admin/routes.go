package admin

import "github.com/gin-gonic/gin"

// RegisterRoutes registers the admin routes on the given router group, which
// must already require a signed-in admin.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET(PathMe, h.Me)

	rg.GET(PathUsers, h.ListUsers)
	rg.GET(PathUser, h.GetUser)
	rg.PATCH(PathUser, h.UpdateUser)
	rg.DELETE(PathUser, h.DeleteUser)
	rg.POST(PathUserSuspend, h.SuspendUser)
	rg.POST(PathUserUnsuspend, h.UnsuspendUser)
	rg.POST(PathUserTestNotification, h.TestNotification)

	rg.GET(PathUserDevices, h.ListDevices)
	rg.PATCH(PathUserDevice, h.UpdateDevice)
	rg.DELETE(PathUserDevice, h.DeleteDevice)
	rg.GET(PathUserDeviceCurrent, h.DeviceCurrent)
	rg.GET(PathUserDeviceHistorical, h.DeviceHistorical)
	rg.GET(PathUserDeviceLogs, h.DeviceLogs)
	rg.GET(PathUserDeviceLogFilters, h.DeviceLogFilters)
	rg.GET(PathUserDeviceLocations, h.DeviceLocations)

	rg.GET(PathDevices, h.ListAllDevices)

	rg.GET(PathAdmins, h.ListAdmins)
	rg.POST(PathAdmins, h.InviteAdmin)
	rg.DELETE(PathAdmin, h.RemoveAdmin)
}
