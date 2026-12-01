package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func clientIP(t *testing.T, trustedProxies []string, remoteAddr string, headers map[string]string) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	if err := ConfigureClientIP(router, trustedProxies); err != nil {
		t.Fatal(err)
	}
	var got string
	router.GET("/", func(c *gin.Context) { got = c.ClientIP() })
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = remoteAddr
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	router.ServeHTTP(httptest.NewRecorder(), req)
	return got
}

func TestClientIPComesFromCloudflare(t *testing.T) {
	// How production looks: Render's proxy connects from localhost.
	got := clientIP(t, nil, "[::1]:41234", map[string]string{
		"CF-Connecting-IP": "203.0.113.9",
		"X-Forwarded-For":  "198.51.100.1, 203.0.113.9",
	})
	if got != "203.0.113.9" {
		t.Fatalf("client IP = %q, want the CF-Connecting-IP address", got)
	}
}

func TestClientIPIgnoresForwardedForFromUntrustedPeers(t *testing.T) {
	got := clientIP(t, nil, "192.0.2.10:5000", map[string]string{"X-Forwarded-For": "198.51.100.1"})
	if got != "192.0.2.10" {
		t.Fatalf("client IP = %q, want the connecting address", got)
	}
}

func TestClientIPBelievesForwardedForFromTrustedProxies(t *testing.T) {
	got := clientIP(t, []string{"10.0.0.0/8"}, "10.1.2.3:5000", map[string]string{"X-Forwarded-For": "198.51.100.1"})
	if got != "198.51.100.1" {
		t.Fatalf("client IP = %q, want the forwarded address", got)
	}
}
