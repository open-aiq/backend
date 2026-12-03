package devicelog

// Route paths, relative to /api/v1.
const (
	// PathDeviceLogs lists a device's logs for its owner.
	PathDeviceLogs = "/devices/:id/logs"
	// PathUpload is where a monitor uploads its logs (device auth).
	PathUpload = "/device/logs"
)
