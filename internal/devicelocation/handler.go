package devicelocation

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"go-aiq-backend/internal/platform/input"
	"go-aiq-backend/internal/platform/middleware"
	"go-aiq-backend/internal/platform/owner"
	"go-aiq-backend/internal/platform/problem"
)

// Handler holds dependencies for location log HTTP handlers.
type Handler struct {
	service *Service
}

// NewHandler creates a new location log handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Upload godoc
//
// @Summary Send a new location (device)
// @Description Adds a location to the calling device's log. A device sends each location once, after the app sets it. The entry with the newest ts is current; an older one is stored without replacing it, and a repeated ts changes nothing. Limited to 30 per device per hour.
// @Tags Device Data
// @Accept json
// @Produce json
//
// @Param X-Device-ID header string true "Public device id (dev_...)"
// @Param X-Device-Key header string true "Secret device key (sk_...)"
// @Param X-Firmware-Version header string false "Running firmware version"
// @Param X-Screen header string false "Screen controller: sh1106 or ssd1306"
// @Param request body LogRequest true "Location"
//
// @Success 201 {object} LocationResponse
// @Failure 400 {object} problem.Problem
// @Failure 401 {object} problem.Problem
// @Failure 413 {object} problem.Problem
// @Failure 415 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 429 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Router /device/location [post]
func (h *Handler) Upload(c *gin.Context) {
	if !input.RejectUnknownQuery(c) {
		return
	}
	var req LogRequest
	if !input.BindJSON(c, &req) {
		return
	}
	location, err := h.service.LogFromMonitor(c.Request.Context(), middleware.DeviceID(c), req)
	if err != nil {
		writeError(c, err, "Failed to store the location.")
		return
	}
	c.JSON(http.StatusCreated, LocationResponse{Data: *location})
}

// Add godoc
//
// @Summary Set a device's location
// @Description Adds a location to the device's log without needing the device itself. The entry with the newest ts is current, and new readings are stored against it. A repeated ts changes nothing.
// @Tags Devices
// @Accept json
// @Produce json
//
// @Param id path string true "Device id (UUID)"
// @Param request body LogRequest true "Location"
//
// @Success 201 {object} LocationResponse
// @Failure 400 {object} problem.Problem
// @Failure 401 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 413 {object} problem.Problem
// @Failure 415 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /devices/{id}/locations [post]
func (h *Handler) Add(c *gin.Context) {
	if !input.RejectUnknownQuery(c) {
		return
	}
	id, ok := input.PathUUID(c, "id")
	if !ok {
		return
	}
	var req LogRequest
	if !input.BindJSON(c, &req) {
		return
	}
	location, err := h.service.LogFromApp(c.Request.Context(), middleware.UserID(c), id, req)
	if err != nil {
		writeError(c, err, "Failed to store the location.")
		return
	}
	c.JSON(http.StatusCreated, LocationResponse{Data: *location})
}

// List godoc
//
// @Summary List a device's locations
// @Description Returns the device's 50 latest locations, newest taken first, so the first one is current.
// @Tags Devices
// @Produce json
//
// @Param id path string true "Device id (UUID)"
//
// @Success 200 {object} ListResponse
// @Failure 401 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /devices/{id}/locations [get]
func (h *Handler) List(c *gin.Context) {
	if !input.RejectUnknownQuery(c) {
		return
	}
	id, ok := input.PathUUID(c, "id")
	if !ok {
		return
	}
	locations, err := h.service.List(c.Request.Context(), middleware.UserID(c), id)
	if err != nil {
		writeError(c, err, "Failed to list the locations.")
		return
	}
	c.JSON(http.StatusOK, ListResponse{Data: locations})
}

// writeError maps a service error to its problem response; anything
// unexpected becomes a 500 with fallback as the detail.
func writeError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, owner.ErrDeviceNotFound):
		problem.Write(c, problem.NotFound, "Device not found.")
	case errors.Is(err, ErrFutureLocation):
		problem.Write(c, problem.Validation, "The location was taken in the future. Check the clock.", problem.Violation{In: problem.InBody, Name: "ts", Code: problem.CodeMax, Detail: "ts must not be in the future"})
	default:
		problem.Fail(c, err, fallback)
	}
}
