package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type adminStub struct {
	ok  bool
	err error
}

func (s adminStub) AuthenticateAdmin(context.Context, string) (bool, error) { return s.ok, s.err }

func TestRequireAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := map[string]struct {
		userID string
		auth   adminStub
		want   int
	}{
		"admin":        {"user_1", adminStub{ok: true}, http.StatusNoContent},
		"not an admin": {"user_1", adminStub{}, http.StatusForbidden},
		"no session":   {"", adminStub{ok: true}, http.StatusUnauthorized},
		"lookup fails": {"user_1", adminStub{ok: true, err: errors.New("database down")}, http.StatusInternalServerError},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			r := gin.New()
			r.Use(func(c *gin.Context) { c.Set(userIDKey, test.userID) })
			r.GET("/", RequireAdmin(test.auth), func(c *gin.Context) { c.Status(http.StatusNoContent) })
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
			if w.Code != test.want {
				t.Fatalf("status = %d, want %d", w.Code, test.want)
			}
		})
	}
}
