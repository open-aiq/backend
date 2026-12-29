package airquality

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go-aiq-backend/internal/platform/input"
	"go-aiq-backend/internal/platform/middleware"
	"go-aiq-backend/internal/platform/owner"
	"go-aiq-backend/internal/platform/problem"
)

// Handler holds dependencies for air quality HTTP handlers.
type Handler struct {
	service *Service
}

// NewHandler creates a new air quality handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetCurrent godoc
//
// @Summary Get current air quality
// @Description Returns sensor metrics averaged over the last hour, the device status (offline when nothing was received for 20 minutes), the last_seen timestamp, and the latest known location. 404 only when the device has never reported.
// @Tags Air Quality
// @Produce json
//
// @Success 200 {object} CurrentResponse
// @Failure 401 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /air-quality/current [get]
func (h *Handler) GetCurrent(c *gin.Context) {
	h.respondCurrent(c, nil, Scope{OwnerID: middleware.UserID(c)})
}

// GetDeviceCurrent godoc
//
// @Summary Get current air quality for one device
// @Description Same as /air-quality/current but restricted to a single device
// @Tags Air Quality
// @Produce json
//
// @Param id path string true "Device id (UUID)"
//
// @Success 200 {object} CurrentResponse
// @Failure 401 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /devices/{id}/current [get]
func (h *Handler) GetDeviceCurrent(c *gin.Context) {
	id, ok := input.PathUUID(c, "id")
	if !ok {
		return
	}
	h.respondCurrent(c, &id, Scope{OwnerID: middleware.UserID(c)})
}

// GetPublicDeviceCurrent godoc
// @Summary Get current readings for a public device
// @Tags Public
// @Produce json
// @Param id path string true "Device id (UUID)"
// @Success 200 {object} CurrentResponse
// @Failure 404 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
// @Failure 429 {object} problem.Problem
// @Router /public/devices/{id}/current [get]
func (h *Handler) GetPublicDeviceCurrent(c *gin.Context) {
	id, ok := input.PathUUID(c, "id")
	if !ok {
		return
	}
	h.respondCurrent(c, &id, Scope{Public: true})
}

// GetPublicMapDevices godoc
// @Summary List public devices for the community map
// @Description Returns the latest complete sample for devices whose owners explicitly publish both readings and exact location. city and country name the city it belongs to, within 30 km, and are left out when there is none.
// @Tags Public
// @Produce json
// @Success 200 {object} PublicMapResponse
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
// @Failure 429 {object} problem.Problem
// @Router /public/map/devices [get]
func (h *Handler) GetPublicMapDevices(c *gin.Context) {
	if !input.RejectUnknownQuery(c) {
		return
	}
	devices, err := h.service.GetPublicMapDevices(c.Request.Context())
	if err != nil {
		writeError(c, err, "Failed to get the public map devices.")
		return
	}
	c.Header("Cache-Control", "public, max-age=60, stale-while-revalidate=300")
	c.JSON(http.StatusOK, PublicMapResponse{Data: devices})
}

// respondCurrent renders the current aggregate, optionally scoped to a device.
func (h *Handler) respondCurrent(c *gin.Context, deviceID *uuid.UUID, scope Scope) {
	if !input.RejectUnknownQuery(c) {
		return
	}
	current, err := h.service.GetCurrent(c.Request.Context(), deviceID, scope)
	if err != nil {
		writeError(c, err, "Failed to get the current readings.")
		return
	}

	c.JSON(http.StatusOK, CurrentResponse{Data: *current})
}

// writeError maps a service error to its problem response; anything
// unexpected becomes a 500 with fallback as the detail.
func writeError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, owner.ErrDeviceNotFound):
		problem.Write(c, problem.NotFound, "Device not found.")
	case errors.Is(err, ErrNoData):
		problem.Write(c, problem.NoReadings, "No readings received yet.")
	default:
		problem.Fail(c, err, fallback)
	}
}

// GetHistorical godoc
//
// @Summary Get historical air quality data
// @Description Returns historical air quality data aggregated by timeline
// @Tags Air Quality
// @Produce json
//
// @Param timeline query string true "Timeline" Enums(daily, weekly, monthly, yearly)
//
// @Success 200 {object} HistoricalResponse
// @Failure 401 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /air-quality/historical [get]
func (h *Handler) GetHistorical(c *gin.Context) {
	h.respondHistorical(c, nil, Scope{OwnerID: middleware.UserID(c)})
}

// GetDeviceHistorical godoc
//
// @Summary Get historical air quality data for one device
// @Description Same as /air-quality/historical but restricted to a single device
// @Tags Air Quality
// @Produce json
//
// @Param id path string true "Device id (UUID)"
// @Param timeline query string true "Timeline" Enums(daily, weekly, monthly, yearly)
//
// @Success 200 {object} HistoricalResponse
// @Failure 401 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /devices/{id}/historical [get]
func (h *Handler) GetDeviceHistorical(c *gin.Context) {
	id, ok := input.PathUUID(c, "id")
	if !ok {
		return
	}
	h.respondHistorical(c, &id, Scope{OwnerID: middleware.UserID(c)})
}

// GetPublicDeviceHistorical godoc
// @Summary Get historical readings for a public device
// @Tags Public
// @Produce json
// @Param id path string true "Device id (UUID)"
// @Param timeline query string true "Timeline" Enums(daily, weekly, monthly, yearly)
// @Success 200 {object} HistoricalResponse
// @Failure 404 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
// @Failure 429 {object} problem.Problem
// @Router /public/devices/{id}/historical [get]
func (h *Handler) GetPublicDeviceHistorical(c *gin.Context) {
	id, ok := input.PathUUID(c, "id")
	if !ok {
		return
	}
	h.respondHistorical(c, &id, Scope{Public: true})
}

// respondHistorical renders the bucketed timeline, optionally scoped to a device.
func (h *Handler) respondHistorical(c *gin.Context, deviceID *uuid.UUID, scope Scope) {
	if !input.RejectUnknownQuery(c, "timeline") {
		return
	}
	var query HistoricalQuery
	if !input.BindQuery(c, &query) {
		return
	}

	data, err := h.service.GetHistorical(c.Request.Context(), query.Timeline, deviceID, scope)
	if err != nil {
		writeError(c, err, "Failed to get the reading history.")
		return
	}

	c.JSON(http.StatusOK, HistoricalResponse{Timeline: query.Timeline, Data: data})
}

// GetCustomRange godoc
//
// @Summary Get air quality data for a custom date range
// @Description Returns daily air quality averages between start_date and end_date (both included). The range can cover at most 366 days.
// @Tags Air Quality
// @Produce json
//
// @Param start_date query string true "Start date (YYYY-MM-DD)"
// @Param end_date query string true "End date (YYYY-MM-DD)"
//
// @Success 200 {object} CustomRangeResponse
// @Failure 401 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /air-quality/custom [get]
func (h *Handler) GetCustomRange(c *gin.Context) {
	if !input.RejectUnknownQuery(c, "start_date", "end_date") {
		return
	}
	var query CustomQuery
	if !input.BindQuery(c, &query) {
		return
	}

	start, err := time.Parse("2006-01-02", query.StartDate)
	if err != nil {
		problem.Write(c, problem.Validation, "One or more query parameters are invalid.", problem.Violation{In: problem.InQuery, Name: "start_date", Code: problem.CodeFormat, Detail: "start_date must use YYYY-MM-DD"})
		return
	}

	end, err := time.Parse("2006-01-02", query.EndDate)
	if err != nil {
		problem.Write(c, problem.Validation, "One or more query parameters are invalid.", problem.Violation{In: problem.InQuery, Name: "end_date", Code: problem.CodeFormat, Detail: "end_date must use YYYY-MM-DD"})
		return
	}

	if end.Before(start) {
		problem.Write(c, problem.Validation, "One or more query parameters are invalid.", problem.Violation{In: problem.InQuery, Name: "end_date", Code: problem.CodeGTE, Detail: "end_date must be on or after start_date"})
		return
	}

	if end.After(start.AddDate(0, 0, MaxCustomRangeDays-1)) {
		problem.Write(c, problem.Validation, "One or more query parameters are invalid.", problem.Violation{In: problem.InQuery, Name: "end_date", Code: problem.CodeMaxRange, Detail: fmt.Sprintf("end_date must be within %d days of start_date", MaxCustomRangeDays)})
		return
	}

	data, err := h.service.GetCustomRange(c.Request.Context(), start, end, Scope{OwnerID: middleware.UserID(c)})
	if err != nil {
		writeError(c, err, "Failed to get the readings for that date range.")
		return
	}

	c.JSON(http.StatusOK, CustomRangeResponse{Data: data})
}
