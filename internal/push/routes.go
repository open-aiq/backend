package push

import "github.com/gin-gonic/gin"

// RegisterRoutes registers push token routes on the given (authenticated)
// router group.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.PUT(PathPushTokens, h.Save)
	rg.DELETE(PathPushTokens, h.Remove)
}
