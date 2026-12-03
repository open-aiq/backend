// Package version reports which build of the server is running.
package version

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Info is the running build.
type Info struct {
	// Version is the release tag the binary was built from (the VERSION file),
	// or "dev" for a local build without it.
	Version string `json:"version" example:"v0.4.4"`
}

// Response wraps Info in the standard data envelope.
type Response struct {
	Data Info `json:"data"`
}

// Handler serves the build version.
type Handler struct {
	version string
}

// NewHandler creates a handler that reports version.
func NewHandler(version string) *Handler {
	return &Handler{version: version}
}

// RegisterRoutes mounts GET /version. It needs no sign-in.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET(PathVersion, h.Get)
}

// Get godoc
//
// @Summary Get the server version
// @Description Returns the release the running server was built from.
// @Tags Version
// @Produce json
//
// @Success 200 {object} Response
//
// @Router /version [get]
func (h *Handler) Get(c *gin.Context) {
	c.JSON(http.StatusOK, Response{Data: Info{Version: h.version}})
}
