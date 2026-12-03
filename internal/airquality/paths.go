package airquality

// Route paths, relative to /api/v1. The :id param name matches the device
// domain's routes, so gin merges them without conflict.
const (
	// Owner, across all of the user's devices.
	PathCurrent    = "/air-quality/current"
	PathHistorical = "/air-quality/historical"
	PathCustom     = "/air-quality/custom"

	// Owner, one device.
	PathDeviceCurrent    = "/devices/:id/current"
	PathDeviceHistorical = "/devices/:id/historical"

	// Public, no sign-in.
	PathPublicDeviceCurrent    = "/public/devices/:id/current"
	PathPublicDeviceHistorical = "/public/devices/:id/historical"
	PathPublicMapDevices       = "/public/map/devices"
)
