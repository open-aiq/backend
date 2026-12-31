package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHandlerStatuses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const deviceID = "2b0a3f5e-8a5c-4a8e-9a77-3f1c5d1e6b2a"
	tests := map[string]struct {
		method, path, body string
		want               int
	}{
		"get a user":         {"GET", "/admin/users/user_sam", "", http.StatusOK},
		"unknown user":       {"GET", "/admin/users/user_gone", "", http.StatusNotFound},
		"path in a user id":  {"GET", "/admin/users/user_sam%2Fban", "", http.StatusNotFound},
		"dots as a user id":  {"GET", "/admin/users/..", "", http.StatusUnprocessableEntity},
		"rename":             {"PATCH", "/admin/users/user_sam", `{"first_name":" Sam "}`, http.StatusOK},
		"rename nothing":     {"PATCH", "/admin/users/user_sam", `{}`, http.StatusUnprocessableEntity},
		"change an email":    {"PATCH", "/admin/users/user_sam", `{"email":"x@example.com"}`, http.StatusUnprocessableEntity},
		"suspend an admin":   {"POST", "/admin/users/user_boss/suspend", "", http.StatusConflict},
		"delete an admin":    {"DELETE", "/admin/users/user_boss", "", http.StatusConflict},
		"delete a user":      {"DELETE", "/admin/users/user_sam", "", http.StatusNoContent},
		"share a device":     {"PATCH", "/admin/users/user_sam/devices/" + deviceID, `{"is_public":true}`, http.StatusUnprocessableEntity},
		"bad device id":      {"DELETE", "/admin/users/user_sam/devices/1", "", http.StatusUnprocessableEntity},
		"bad invitation":     {"POST", "/admin/admins", `{"email":"nope"}`, http.StatusUnprocessableEntity},
		"invite twice":       {"POST", "/admin/admins", `{"email":"Boss@Example.com"}`, http.StatusConflict},
		"filter users":       {"GET", "/admin/users?status=suspended", "", http.StatusOK},
		"unknown status":     {"GET", "/admin/users?status=gone", "", http.StatusUnprocessableEntity},
		"locations":          {"GET", "/admin/users/user_sam/devices/" + deviceID + "/locations", "", http.StatusOK},
		"log filters":        {"GET", "/admin/users/user_sam/devices/" + deviceID + "/log-filters", "", http.StatusOK},
		"one log level":      {"GET", "/admin/users/user_sam/devices/" + deviceID + "/logs?only=info&tag=wifi", "", http.StatusOK},
		"unknown log level":  {"GET", "/admin/users/user_sam/devices/" + deviceID + "/logs?only=x", "", http.StatusUnprocessableEntity},
		"not their device":   {"GET", "/admin/users/user_boss/devices/" + deviceID + "/locations", "", http.StatusNotFound},
		"all devices":        {"GET", "/admin/devices?visibility=public", "", http.StatusOK},
		"unknown visibility": {"GET", "/admin/devices?visibility=x", "", http.StatusUnprocessableEntity},
		"oversized page":     {"GET", "/admin/users?limit=101", "", http.StatusUnprocessableEntity},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, s := newWorld()
			r := gin.New()
			NewHandler(s).RegisterRoutes(r.Group(""))
			req := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != test.want {
				t.Fatalf("status = %d, want %d: %s", w.Code, test.want, w.Body)
			}
		})
	}
}
