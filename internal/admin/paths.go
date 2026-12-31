package admin

// Route paths, relative to /api/v1. Every one needs admin access.
const (
	PathMe = "/admin/me"

	PathUsers         = "/admin/users"
	PathUser          = "/admin/users/:userId"
	PathUserSuspend   = "/admin/users/:userId/suspend"
	PathUserUnsuspend = "/admin/users/:userId/unsuspend"

	PathUserTestNotification = "/admin/users/:userId/test-notification"

	PathUserDevices          = "/admin/users/:userId/devices"
	PathUserDevice           = "/admin/users/:userId/devices/:id"
	PathUserDeviceCurrent    = "/admin/users/:userId/devices/:id/current"
	PathUserDeviceHistorical = "/admin/users/:userId/devices/:id/historical"
	PathUserDeviceLogs       = "/admin/users/:userId/devices/:id/logs"
	PathUserDeviceLogFilters = "/admin/users/:userId/devices/:id/log-filters"
	PathUserDeviceLocations  = "/admin/users/:userId/devices/:id/locations"

	PathDevices = "/admin/devices"

	PathAdmins = "/admin/admins"
	PathAdmin  = "/admin/admins/:id"
)
