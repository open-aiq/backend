// Package server mounts every domain's routes under /api/v1 behind the right
// guard. cmd/server builds the handlers and guards; the route test calls
// RegisterAPI with sentinel guards, so the wiring it checks is the wiring
// that runs.
package server

import (
	"github.com/gin-gonic/gin"

	"go-aiq-backend/internal/account"
	"go-aiq-backend/internal/airquality"
	"go-aiq-backend/internal/device"
	"go-aiq-backend/internal/devicelocation"
	"go-aiq-backend/internal/devicelog"
	"go-aiq-backend/internal/devicereading"
	"go-aiq-backend/internal/firmware"
	"go-aiq-backend/internal/version"
)

// BasePath is the prefix of every API route.
const BasePath = "/api/v1"

// Handlers are the domain handlers the API serves.
type Handlers struct {
	Version    *version.Handler
	AirQuality *airquality.Handler
	Device     *device.Handler
	Firmware   *firmware.Handler
	Logs       *devicelog.Handler
	Locations  *devicelocation.Handler
	Readings   *devicereading.Handler
	Account    *account.Handler
}

// Guards decide who may call each group of routes.
type Guards struct {
	// SignedIn checks the Clerk session on the owner routes.
	SignedIn gin.HandlerFunc
	// Public is the per-IP budget shared by the /public routes.
	Public gin.HandlerFunc
	// Device checks a physical device's id and key.
	Device gin.HandlerFunc
	// FirmwarePublishToken authorizes POST /firmware/releases.
	FirmwarePublishToken string
}

// RegisterAPI mounts every API route on r under BasePath.
func RegisterAPI(r gin.IRouter, h Handlers, g Guards) {
	api := r.Group(BasePath)

	// No sign-in.
	h.Version.RegisterRoutes(api)

	// Owner routes: a signed-in Clerk user.
	signedIn := api.Group("", g.SignedIn)
	h.AirQuality.RegisterRoutes(signedIn)
	h.Device.RegisterRoutes(signedIn)
	h.Firmware.RegisterRoutes(signedIn)
	h.Logs.RegisterRoutes(signedIn)
	h.Locations.RegisterRoutes(signedIn)
	h.Account.RegisterRoutes(signedIn)

	// Public routes: no sign-in, one shared per-IP budget.
	public := api.Group("", g.Public)
	h.Device.RegisterPublicRoutes(public)
	h.AirQuality.RegisterPublicRoutes(public)

	// Device routes: each one is registered behind the device guard.
	h.Readings.RegisterRoutes(api, g.Device)
	h.Firmware.RegisterDeviceRoutes(api, g.Device)
	h.Logs.RegisterDeviceRoutes(api, g.Device)
	h.Locations.RegisterDeviceRoutes(api, g.Device)

	// Release publishing: a shared bearer token.
	h.Firmware.RegisterPublishRoutes(api, g.FirmwarePublishToken)
}
