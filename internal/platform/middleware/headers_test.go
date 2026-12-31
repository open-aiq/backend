package middleware

import "testing"

// The firmware sends these exact names; changing one breaks every monitor.
func TestDeviceHeaderNames(t *testing.T) {
	for _, h := range []struct{ got, want string }{
		{HeaderDeviceID, "X-Device-ID"},
		{HeaderDeviceKey, "X-Device-Key"},
		{HeaderFirmwareVersion, "X-Firmware-Version"},
		{HeaderScreen, "X-Screen"},
	} {
		if h.got != h.want {
			t.Errorf("header = %q, want %q", h.got, h.want)
		}
	}
}
