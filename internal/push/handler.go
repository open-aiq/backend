package push

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-aiq-backend/internal/platform/input"
	"go-aiq-backend/internal/platform/middleware"
	"go-aiq-backend/internal/platform/problem"
)

// Handler handles HTTP requests for push tokens.
type Handler struct {
	service *Service
}

// NewHandler creates a new push token handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Save godoc
//
// @Summary Save a push token
// @Description Registers this app install, by its Firebase Installation ID, for push notifications to the signed-in user. Saving a token again refreshes it; a token belongs to the last user who saved it.
// @Tags Account
// @Accept json
// @Produce json
//
// @Param request body SaveTokenRequest true "Token to save"
//
// @Success 204 "No Content"
// @Failure 400 {object} problem.Problem
// @Failure 401 {object} problem.Problem
// @Failure 413 {object} problem.Problem
// @Failure 415 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /push-tokens [put]
func (h *Handler) Save(c *gin.Context) {
	if !input.RejectUnknownQuery(c) {
		return
	}
	var req SaveTokenRequest
	if !input.BindJSON(c, &req) {
		return
	}
	if err := h.service.Save(c.Request.Context(), middleware.UserID(c), req); err != nil {
		problem.Fail(c, err, "Failed to save the push token.")
		return
	}
	c.Status(http.StatusNoContent)
}

// Remove godoc
//
// @Summary Remove a push token
// @Description Stops push notifications to an app install. Call it before signing out. Removing a token that isn't yours or doesn't exist also returns 204.
// @Tags Account
// @Accept json
// @Produce json
//
// @Param request body RemoveTokenRequest true "Token to remove"
//
// @Success 204 "No Content"
// @Failure 400 {object} problem.Problem
// @Failure 401 {object} problem.Problem
// @Failure 413 {object} problem.Problem
// @Failure 415 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /push-tokens [delete]
func (h *Handler) Remove(c *gin.Context) {
	if !input.RejectUnknownQuery(c) {
		return
	}
	var req RemoveTokenRequest
	if !input.BindJSON(c, &req) {
		return
	}
	if err := h.service.Remove(c.Request.Context(), middleware.UserID(c), req.Token); err != nil {
		problem.Fail(c, err, "Failed to remove the push token.")
		return
	}
	c.Status(http.StatusNoContent)
}
