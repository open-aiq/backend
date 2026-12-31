package server_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"go-aiq-backend/internal/account"
	"go-aiq-backend/internal/admin"
	"go-aiq-backend/internal/airquality"
	"go-aiq-backend/internal/device"
	"go-aiq-backend/internal/devicelocation"
	"go-aiq-backend/internal/devicelog"
	"go-aiq-backend/internal/devicereading"
	"go-aiq-backend/internal/firmware"
	"go-aiq-backend/internal/push"
	"go-aiq-backend/internal/server"
	"go-aiq-backend/internal/version"
)

// Who may call a route.
const (
	open     = "open"      // anyone
	signedIn = "signed-in" // a Clerk session
	admins   = "admin"     // a Clerk session of an admin
	public   = "public"    // anyone, inside the per-IP budget
	devices  = "device"    // a device id and key
	token    = "token"     // the firmware publish token
)

// The API's routes, as clients see them, and the guard in front of each.
// Devices, the app and the dashboard call these paths, so a change here is a
// contract change: update the clients and the docs with it.
var wantRoutes = map[string]string{
	"DELETE /api/v1/account":                                  signedIn,
	"DELETE /api/v1/admin/admins/:id":                         admins,
	"DELETE /api/v1/admin/users/:userId":                      admins,
	"DELETE /api/v1/admin/users/:userId/devices/:id":          admins,
	"DELETE /api/v1/devices/:id":                              signedIn,
	"DELETE /api/v1/push-tokens":                              signedIn,
	"GET /api/v1/admin/admins":                                admins,
	"GET /api/v1/admin/devices":                               admins,
	"GET /api/v1/admin/me":                                    admins,
	"GET /api/v1/admin/users":                                 admins,
	"GET /api/v1/admin/users/:userId":                         admins,
	"GET /api/v1/admin/users/:userId/devices":                 admins,
	"GET /api/v1/admin/users/:userId/devices/:id/current":     admins,
	"GET /api/v1/admin/users/:userId/devices/:id/historical":  admins,
	"GET /api/v1/admin/users/:userId/devices/:id/locations":   admins,
	"GET /api/v1/admin/users/:userId/devices/:id/log-filters": admins,
	"GET /api/v1/admin/users/:userId/devices/:id/logs":        admins,
	"PATCH /api/v1/admin/users/:userId":                       admins,
	"PATCH /api/v1/admin/users/:userId/devices/:id":           admins,
	"POST /api/v1/admin/admins":                               admins,
	"POST /api/v1/admin/users/:userId/suspend":                admins,
	"POST /api/v1/admin/users/:userId/test-notification":      admins,
	"POST /api/v1/admin/users/:userId/unsuspend":              admins,
	"PUT /api/v1/push-tokens":                                 signedIn,
	"GET /api/v1/air-quality/current":                         signedIn,
	"GET /api/v1/air-quality/custom":                          signedIn,
	"GET /api/v1/air-quality/historical":                      signedIn,
	"GET /api/v1/device/ota":                                  devices,
	"GET /api/v1/devices":                                     signedIn,
	"GET /api/v1/devices/:id/current":                         signedIn,
	"GET /api/v1/devices/:id/historical":                      signedIn,
	"GET /api/v1/devices/:id/locations":                       signedIn,
	"POST /api/v1/devices/:id/locations":                      signedIn,
	"POST /api/v1/device/location":                            devices,
	"GET /api/v1/devices/:id/logs":                            signedIn,
	"GET /api/v1/devices/:id/ota":                             signedIn,
	"GET /api/v1/public/devices":                              public,
	"GET /api/v1/public/devices/:id":                          public,
	"GET /api/v1/public/devices/:id/current":                  public,
	"GET /api/v1/public/devices/:id/historical":               public,
	"GET /api/v1/public/map/devices":                          public,
	"GET /api/v1/version":                                     open,
	"PATCH /api/v1/devices/:id":                               signedIn,
	"POST /api/v1/data":                                       devices,
	"POST /api/v1/device/logs":                                devices,
	"POST /api/v1/device/ota/status":                          devices,
	"POST /api/v1/devices":                                    signedIn,
	"POST /api/v1/devices/:id/ota/approve":                    signedIn,
	"POST /api/v1/devices/:id/ota/cancel":                     signedIn,
	"POST /api/v1/devices/:id/rotate-key":                     signedIn,
	"POST /api/v1/firmware/releases":                          token,
}

// guardHeader records which sentinel guard ran.
const guardHeader = "X-Test-Guard"

// sentinel stands in for a real guard: it records its name and stops the
// request, so the domain handler (built here without a service) never runs.
func sentinel(name string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Add(guardHeader, name)
		c.AbortWithStatus(http.StatusTeapot)
	}
}

// passing records its name like sentinel, then lets the request through.
func passing(name string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Add(guardHeader, name)
		c.Next()
	}
}

func newRouter() *gin.Engine { return newRouterWith(sentinel(signedIn)) }

func newRouterWith(signedInGuard gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	server.RegisterAPI(r, server.Handlers{
		Version:    version.NewHandler("test"),
		AirQuality: &airquality.Handler{},
		Device:     &device.Handler{},
		Firmware:   &firmware.Handler{},
		Logs:       &devicelog.Handler{},
		Locations:  &devicelocation.Handler{},
		Readings:   &devicereading.Handler{},
		Account:    &account.Handler{},
		Push:       &push.Handler{},
		Admin:      &admin.Handler{},
	}, server.Guards{
		SignedIn:             signedInGuard,
		Admin:                sentinel(admins),
		Public:               sentinel(public),
		Device:               sentinel(devices),
		FirmwarePublishToken: "test-publish-token",
	})
	return r
}

// TestRoutes checks the method and path list RegisterAPI mounts.
func TestRoutes(t *testing.T) {
	var got, want []string
	for _, route := range newRouter().Routes() {
		got = append(got, fmt.Sprintf("%s %s", route.Method, route.Path))
	}
	for route := range wantRoutes {
		want = append(want, route)
	}
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("routes changed.\ngot:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestRouteGuards sends one request to every route and checks that exactly
// the expected guard answered it.
func TestRouteGuards(t *testing.T) {
	r := newRouter()
	for route, guard := range wantRoutes {
		method, path, _ := strings.Cut(route, " ")
		path = strings.ReplaceAll(path, ":id", "2b0a3f5e-8a5c-4a8e-9a77-3f1c5d1e6b2a")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(method, path, nil))

		ran := w.Header().Values(guardHeader)
		switch guard {
		case open:
			if len(ran) != 0 || w.Code != http.StatusOK {
				t.Errorf("%s: want no guard and 200, got guards %v and %d", route, ran, w.Code)
			}
		case token:
			if len(ran) != 0 || w.Code != http.StatusUnauthorized {
				t.Errorf("%s: want the publish token to refuse with 401, got guards %v and %d", route, ran, w.Code)
			}
		case admins:
			// Refused at sign-in here; TestAdminRoutes checks the second guard.
			if len(ran) != 1 || ran[0] != signedIn || w.Code != http.StatusTeapot {
				t.Errorf("%s: want sign-in checked first, got guards %v and %d", route, ran, w.Code)
			}
		default:
			if len(ran) != 1 || ran[0] != guard || w.Code != http.StatusTeapot {
				t.Errorf("%s: want only the %s guard, got guards %v and %d", route, guard, ran, w.Code)
			}
		}
	}
}

// TestAdminRoutes signs in without admin access and checks that every admin
// route is then refused by the admin guard.
func TestAdminRoutes(t *testing.T) {
	r := newRouterWith(passing(signedIn))
	for route, guard := range wantRoutes {
		if guard != admins {
			continue
		}
		method, path, _ := strings.Cut(route, " ")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		if ran := w.Header().Values(guardHeader); strings.Join(ran, ",") != signedIn+","+admins || w.Code != http.StatusTeapot {
			t.Errorf("%s: want the sign-in then admin guards, got %v and %d", route, ran, w.Code)
		}
	}
}
