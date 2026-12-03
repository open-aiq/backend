package firmware

// Route paths, relative to /api/v1.
const (
	// Owner.
	PathDeviceOta = "/devices/:id/ota"
	PathApprove   = "/devices/:id/ota/approve"
	PathCancel    = "/devices/:id/ota/cancel"

	// Release publishing (shared bearer token).
	PathReleases = "/firmware/releases"

	// Monitor (device auth).
	PathDeviceCheck  = "/device/ota"
	PathDeviceReport = "/device/ota/status"
)
