package middleware

import "github.com/gin-gonic/gin"

// ConfigureClientIP sets how the router works out each request's client IP,
// which the request log and the per-IP rate limits use.
//
// In production every request reaches us through Cloudflare and then Render's
// own proxy, which connects from localhost, so the connecting address is
// useless. Cloudflare puts the visitor's address in CF-Connecting-IP and
// overwrites any value the visitor sends, so that header is believed first.
// Without it (local development), the client IP comes from X-Forwarded-For
// only when the connection is from one of trustedProxies, and otherwise is the
// connecting address. Gin's default of trusting every proxy would let any
// caller choose its own client IP.
func ConfigureClientIP(r *gin.Engine, trustedProxies []string) error {
	r.TrustedPlatform = gin.PlatformCloudflare
	return r.SetTrustedProxies(trustedProxies)
}
