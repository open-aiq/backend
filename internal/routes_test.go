package internal_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"go-aiq-backend/internal/account"
	"go-aiq-backend/internal/airquality"
	"go-aiq-backend/internal/device"
	"go-aiq-backend/internal/devicelog"
	"go-aiq-backend/internal/devicereading"
	"go-aiq-backend/internal/firmware"
	"go-aiq-backend/internal/version"
)

// The API's routes, as clients see them. Devices, the app and the dashboard
// call these paths, so a change here is a contract change: update the
// clients and the docs with it.
var wantRoutes = []string{
	"DELETE /api/v1/account",
	"DELETE /api/v1/devices/:id",
	"GET /api/v1/air-quality/current",
	"GET /api/v1/air-quality/custom",
	"GET /api/v1/air-quality/historical",
	"GET /api/v1/device/ota",
	"GET /api/v1/devices",
	"GET /api/v1/devices/:id/current",
	"GET /api/v1/devices/:id/historical",
	"GET /api/v1/devices/:id/logs",
	"GET /api/v1/devices/:id/ota",
	"GET /api/v1/public/devices",
	"GET /api/v1/public/devices/:id",
	"GET /api/v1/public/devices/:id/current",
	"GET /api/v1/public/devices/:id/historical",
	"GET /api/v1/public/map/devices",
	"GET /api/v1/version",
	"PATCH /api/v1/devices/:id",
	"POST /api/v1/data",
	"POST /api/v1/device/logs",
	"POST /api/v1/device/ota/status",
	"POST /api/v1/devices",
	"POST /api/v1/devices/:id/ota/approve",
	"POST /api/v1/devices/:id/ota/cancel",
	"POST /api/v1/devices/:id/rotate-key",
	"POST /api/v1/firmware/releases",
}

// TestRoutes registers every domain the way cmd/server does and checks the
// resulting method and path list.
func TestRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api/v1")
	noAuth := func(c *gin.Context) { c.Next() }

	version.NewHandler("test").RegisterRoutes(api)
	(&airquality.Handler{}).RegisterRoutes(api)
	(&device.Handler{}).RegisterRoutes(api)
	(&firmware.Handler{}).RegisterRoutes(api)
	(&devicelog.Handler{}).RegisterRoutes(api)
	(&account.Handler{}).RegisterRoutes(api)
	(&device.Handler{}).RegisterPublicRoutes(api)
	(&airquality.Handler{}).RegisterPublicRoutes(api)
	(&devicereading.Handler{}).RegisterRoutes(api, noAuth)
	(&firmware.Handler{}).RegisterDeviceRoutes(api, noAuth)
	(&firmware.Handler{}).RegisterPublishRoutes(api, "token")
	(&devicelog.Handler{}).RegisterDeviceRoutes(api, noAuth)

	var got []string
	for _, route := range r.Routes() {
		got = append(got, fmt.Sprintf("%s %s", route.Method, route.Path))
	}
	sort.Strings(got)
	if strings.Join(got, "\n") != strings.Join(wantRoutes, "\n") {
		t.Fatalf("routes changed.\ngot:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(wantRoutes, "\n"))
	}
}
