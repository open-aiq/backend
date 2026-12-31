package middleware

// Header names a physical device sends on every upload. The firmware sends
// the same names (device/src/device_api), so they're a contract:
// TestDeviceHeaderNames pins them.
const (
	HeaderDeviceID        = "X-Device-ID"
	HeaderDeviceKey       = "X-Device-Key"
	HeaderFirmwareVersion = "X-Firmware-Version"
	HeaderScreen          = "X-Screen"
)

// HeaderAuthorization carries the release publishing token
// (`Bearer <token>`).
const HeaderAuthorization = "Authorization"
