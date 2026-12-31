package middleware

import (
	"context"

	"github.com/gin-gonic/gin"

	"go-aiq-backend/internal/platform/problem"
)

// AdminAuthenticator reports whether a signed-in user is an admin. err is for
// failures such as a database outage. Implemented by admin.Service.
type AdminAuthenticator interface {
	AuthenticateAdmin(ctx context.Context, userID string) (ok bool, err error)
}

// RequireAdmin rejects signed-in users who aren't admins. Use it after
// ClerkAuth.
func RequireAdmin(auth AdminAuthenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := UserID(c)
		if userID == "" {
			problem.Abort(c, problem.Unauthorized, "A valid Clerk session token is required.")
			return
		}
		ok, err := auth.AuthenticateAdmin(c.Request.Context(), userID)
		if err != nil {
			problem.Fail(c, err, "Failed to check admin access.")
			c.Abort()
			return
		}
		if !ok {
			problem.Abort(c, problem.AdminOnly, "")
			return
		}
		c.Next()
	}
}
