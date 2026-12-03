package device

// Route paths, relative to /api/v1.
const (
	// Owner.
	PathDevices   = "/devices"
	PathDevice    = "/devices/:id"
	PathRotateKey = "/devices/:id/rotate-key"

	// Public, no sign-in.
	PathPublicDevices = "/public/devices"
	PathPublicDevice  = "/public/devices/:id"
)
