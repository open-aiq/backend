package devicelocation

// Route paths, relative to /api/v1.
const (
	// PathLocations lists and adds to a device's location log, for its owner.
	PathLocations = "/devices/:id/locations"
	// PathUpload is where a monitor sends a new location, once (device auth).
	PathUpload = "/device/location"
)
