package admin

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"go-aiq-backend/internal/airquality"
	"go-aiq-backend/internal/device"
	"go-aiq-backend/internal/devicelocation"
	"go-aiq-backend/internal/devicelog"
	"go-aiq-backend/internal/platform/input"
	"go-aiq-backend/internal/platform/middleware"
	"go-aiq-backend/internal/platform/owner"
	"go-aiq-backend/internal/platform/problem"
)

// userIDRE is the shape of a Clerk user id. Ids go into Clerk API paths, so
// nothing else may pass.
var userIDRE = regexp.MustCompile(`^user_[0-9A-Za-z]{1,64}$`)

// Handler handles HTTP requests for the admin panel.
type Handler struct {
	service *Service
}

// NewHandler creates a new admin handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Me godoc
//
// @Summary Check your admin access
// @Description Answers 200 for admins and 403 admin-required for everyone else.
// @Tags Admin
// @Produce json
//
// @Success 200 {object} MeResponse
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/me [get]
func (h *Handler) Me(c *gin.Context) {
	if !input.RejectUnknownQuery(c) {
		return
	}
	c.JSON(http.StatusOK, MeResponse{Data: Me{UserID: middleware.UserID(c)}})
}

// ListUsers godoc
//
// @Summary List users
// @Description Searches names and emails, newest account first.
// @Tags Admin
// @Produce json
//
// @Param query query string false "Name or email to look for"
// @Param status query string false "Only accounts in this state" Enums(active, suspended)
// @Param limit query int false "Page size (1-100, default 25)"
// @Param offset query int false "Users to skip"
//
// @Success 200 {object} ListUsersResponse
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/users [get]
func (h *Handler) ListUsers(c *gin.Context) {
	if !input.RejectUnknownQuery(c, "query", "status", "limit", "offset") {
		return
	}
	var query ListUsersQuery
	if !input.BindQuery(c, &query) {
		return
	}
	users, total, err := h.service.ListUsers(c.Request.Context(), query)
	if err != nil {
		writeError(c, err, "Failed to list the users.")
		return
	}
	c.JSON(http.StatusOK, ListUsersResponse{Data: users, Total: total})
}

// GetUser godoc
//
// @Summary Get a user
// @Description Returns one account.
// @Tags Admin
// @Produce json
//
// @Param userId path string true "User id (user_...)"
//
// @Success 200 {object} UserResponse
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/users/{userId} [get]
func (h *Handler) GetUser(c *gin.Context) {
	userID, ok := h.target(c)
	if !ok {
		return
	}
	user, err := h.service.GetUser(c.Request.Context(), userID)
	respondUser(c, user, err, "Failed to get the user.")
}

// UpdateUser godoc
//
// @Summary Change a user's name
// @Description Changes the first or last name, and notifies the user.
// @Tags Admin
// @Accept json
// @Produce json
//
// @Param userId path string true "User id (user_...)"
// @Param request body UpdateUserRequest true "Fields to update"
//
// @Success 200 {object} UserResponse
// @Failure 400 {object} problem.Problem
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 413 {object} problem.Problem
// @Failure 415 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/users/{userId} [patch]
func (h *Handler) UpdateUser(c *gin.Context) {
	userID, ok := h.target(c)
	if !ok {
		return
	}
	var req UpdateUserRequest
	if !input.BindJSON(c, &req) {
		return
	}
	user, err := h.service.UpdateUser(c.Request.Context(), middleware.UserID(c), userID, req)
	respondUser(c, user, err, "Failed to update the user.")
}

// DeleteUser godoc
//
// @Summary Delete a user
// @Description Permanently deletes the account, its devices and their data, and notifies the user. Admins, and you, can't be deleted here (409).
// @Tags Admin
// @Produce json
//
// @Param userId path string true "User id (user_...)"
//
// @Success 204 "No Content"
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 409 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/users/{userId} [delete]
func (h *Handler) DeleteUser(c *gin.Context) {
	userID, ok := h.target(c)
	if !ok {
		return
	}
	if err := h.service.DeleteUser(c.Request.Context(), middleware.UserID(c), userID); err != nil {
		writeError(c, err, "Failed to delete the user.")
		return
	}
	c.Status(http.StatusNoContent)
}

// SuspendUser godoc
//
// @Summary Suspend a user
// @Description Signs the user out everywhere, blocks sign-in and notifies them. Their devices keep recording. Admins, and you, can't be suspended (409).
// @Tags Admin
// @Produce json
//
// @Param userId path string true "User id (user_...)"
//
// @Success 200 {object} UserResponse
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 409 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/users/{userId}/suspend [post]
func (h *Handler) SuspendUser(c *gin.Context) {
	userID, ok := h.target(c)
	if !ok {
		return
	}
	user, err := h.service.SuspendUser(c.Request.Context(), middleware.UserID(c), userID)
	respondUser(c, user, err, "Failed to suspend the user.")
}

// UnsuspendUser godoc
//
// @Summary Restore a suspended user
// @Description Lets the user sign in again, and notifies them.
// @Tags Admin
// @Produce json
//
// @Param userId path string true "User id (user_...)"
//
// @Success 200 {object} UserResponse
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/users/{userId}/unsuspend [post]
func (h *Handler) UnsuspendUser(c *gin.Context) {
	userID, ok := h.target(c)
	if !ok {
		return
	}
	user, err := h.service.UnsuspendUser(c.Request.Context(), middleware.UserID(c), userID)
	respondUser(c, user, err, "Failed to restore the user.")
}

// TestNotification godoc
//
// @Summary Send a user a test notification
// @Description Sends a fixed test message to the user's app installs now, and says how many Firebase accepted it for.
// @Tags Admin
// @Produce json
//
// @Param userId path string true "User id (user_...)"
//
// @Success 200 {object} TestNotificationResponse
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/users/{userId}/test-notification [post]
func (h *Handler) TestNotification(c *gin.Context) {
	userID, ok := h.target(c)
	if !ok {
		return
	}
	delivery, err := h.service.TestNotification(c.Request.Context(), middleware.UserID(c), userID)
	if err != nil {
		writeError(c, err, "Failed to send the test notification.")
		return
	}
	c.JSON(http.StatusOK, TestNotificationResponse{Data: *delivery})
}

// ListDevices godoc
//
// @Summary List a user's devices
// @Description Returns the user's devices, newest first, with the firmware version each last reported.
// @Tags Admin
// @Produce json
//
// @Param userId path string true "User id (user_...)"
//
// @Success 200 {object} device.ListDevicesResponse
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/users/{userId}/devices [get]
func (h *Handler) ListDevices(c *gin.Context) {
	userID, ok := h.target(c)
	if !ok {
		return
	}
	devices, err := h.service.ListDevices(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err, "Failed to list the user's devices.")
		return
	}
	c.JSON(http.StatusOK, device.ListDevicesResponse{Data: devices})
}

// UpdateDevice godoc
//
// @Summary Update a user's device
// @Description Partially updates the device and notifies its owner. Sharing can be turned off, never on: is_public and is_location_public accept only false.
// @Tags Admin
// @Accept json
// @Produce json
//
// @Param userId path string true "User id (user_...)"
// @Param id path string true "Device id (UUID)"
// @Param request body device.UpdateDeviceRequest true "Fields to update"
//
// @Success 200 {object} device.UpdateDeviceResponse
// @Failure 400 {object} problem.Problem
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 413 {object} problem.Problem
// @Failure 415 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/users/{userId}/devices/{id} [patch]
func (h *Handler) UpdateDevice(c *gin.Context) {
	userID, id, ok := h.targetDevice(c)
	if !ok {
		return
	}
	var req device.UpdateDeviceRequest
	if !input.BindJSON(c, &req) {
		return
	}
	updated, err := h.service.UpdateDevice(c.Request.Context(), middleware.UserID(c), userID, id, req)
	if err != nil {
		writeError(c, err, "Failed to update the device.")
		return
	}
	c.JSON(http.StatusOK, device.UpdateDeviceResponse{Data: *updated})
}

// DeleteDevice godoc
//
// @Summary Delete a user's device
// @Description Permanently deletes the device and its data, and notifies its owner.
// @Tags Admin
// @Produce json
//
// @Param userId path string true "User id (user_...)"
// @Param id path string true "Device id (UUID)"
//
// @Success 204 "No Content"
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/users/{userId}/devices/{id} [delete]
func (h *Handler) DeleteDevice(c *gin.Context) {
	userID, id, ok := h.targetDevice(c)
	if !ok {
		return
	}
	if err := h.service.DeleteDevice(c.Request.Context(), middleware.UserID(c), userID, id); err != nil {
		writeError(c, err, "Failed to delete the device.")
		return
	}
	c.Status(http.StatusNoContent)
}

// DeviceCurrent godoc
//
// @Summary Get a user's device's current readings
// @Description Same as /devices/{id}/current, but without the location, which /locations has.
// @Tags Admin
// @Produce json
//
// @Param userId path string true "User id (user_...)"
// @Param id path string true "Device id (UUID)"
//
// @Success 200 {object} airquality.CurrentResponse
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/users/{userId}/devices/{id}/current [get]
func (h *Handler) DeviceCurrent(c *gin.Context) {
	userID, id, ok := h.targetDevice(c)
	if !ok {
		return
	}
	current, err := h.service.DeviceCurrent(c.Request.Context(), userID, id)
	if err != nil {
		writeError(c, err, "Failed to get the current readings.")
		return
	}
	c.JSON(http.StatusOK, airquality.CurrentResponse{Data: *current})
}

// DeviceHistorical godoc
//
// @Summary Get a user's device's past readings
// @Description Same as /devices/{id}/historical.
// @Tags Admin
// @Produce json
//
// @Param userId path string true "User id (user_...)"
// @Param id path string true "Device id (UUID)"
// @Param timeline query string true "Timeline" Enums(daily, weekly, monthly, yearly)
//
// @Success 200 {object} airquality.HistoricalResponse
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/users/{userId}/devices/{id}/historical [get]
func (h *Handler) DeviceHistorical(c *gin.Context) {
	userID, id, ok := h.targetDevice(c, "timeline")
	if !ok {
		return
	}
	var query airquality.HistoricalQuery
	if !input.BindQuery(c, &query) {
		return
	}
	points, err := h.service.DeviceHistorical(c.Request.Context(), userID, id, query.Timeline)
	if err != nil {
		writeError(c, err, "Failed to get the past readings.")
		return
	}
	c.JSON(http.StatusOK, airquality.HistoricalResponse{Timeline: query.Timeline, Data: points})
}

// DeviceLogs godoc
//
// @Summary List a user's device's logs
// @Description Same as /devices/{id}/logs, and can also return only one level or tag. /log-filters has the values to pick from.
// @Tags Admin
// @Produce json
//
// @Param userId path string true "User id (user_...)"
// @Param id path string true "Device id (UUID)"
// @Param level query string false "Minimum level" Enums(debug, info, warn, error)
// @Param only query string false "Return only this level; wins over level" Enums(debug, info, warn, error)
// @Param tag query string false "Return only this tag"
// @Param limit query int false "Page size (1-200, default 50)"
// @Param before query int false "Return entries older than this id (from next_before)"
//
// @Success 200 {object} devicelog.ListResponse
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/users/{userId}/devices/{id}/logs [get]
func (h *Handler) DeviceLogs(c *gin.Context) {
	userID, id, ok := h.targetDevice(c, "level", "only", "tag", "limit", "before")
	if !ok {
		return
	}
	var query devicelog.ListQuery
	if !input.BindQuery(c, &query) {
		return
	}
	logs, next, err := h.service.DeviceLogs(c.Request.Context(), userID, id, query)
	if err != nil {
		writeError(c, err, "Failed to list the device logs.")
		return
	}
	c.JSON(http.StatusOK, devicelog.ListResponse{Data: logs, NextBefore: next})
}

// DeviceLogFilters godoc
//
// @Summary List what a user's device's logs can be filtered by
// @Description Returns the levels and tags the device has stored logs with.
// @Tags Admin
// @Produce json
//
// @Param userId path string true "User id (user_...)"
// @Param id path string true "Device id (UUID)"
//
// @Success 200 {object} devicelog.FiltersResponse
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/users/{userId}/devices/{id}/log-filters [get]
func (h *Handler) DeviceLogFilters(c *gin.Context) {
	userID, id, ok := h.targetDevice(c)
	if !ok {
		return
	}
	filters, err := h.service.DeviceLogFilters(c.Request.Context(), userID, id)
	if err != nil {
		writeError(c, err, "Failed to list the log filters.")
		return
	}
	c.JSON(http.StatusOK, devicelog.FiltersResponse{Data: *filters})
}

// DeviceLocations godoc
//
// @Summary List a user's device's locations
// @Description Same as /devices/{id}/locations.
// @Tags Admin
// @Produce json
//
// @Param userId path string true "User id (user_...)"
// @Param id path string true "Device id (UUID)"
//
// @Success 200 {object} devicelocation.ListResponse
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/users/{userId}/devices/{id}/locations [get]
func (h *Handler) DeviceLocations(c *gin.Context) {
	userID, id, ok := h.targetDevice(c)
	if !ok {
		return
	}
	locations, err := h.service.DeviceLocations(c.Request.Context(), userID, id)
	if err != nil {
		writeError(c, err, "Failed to list the locations.")
		return
	}
	c.JSON(http.StatusOK, devicelocation.ListResponse{Data: locations})
}

// ListAllDevices godoc
//
// @Summary List every device
// @Description Searches the names and device ids of all accounts' devices, newest first, and names each owner.
// @Tags Admin
// @Produce json
//
// @Param query query string false "Name or device id to look for"
// @Param visibility query string false "Only devices with this visibility" Enums(public, private)
// @Param limit query int false "Page size (1-100, default 25)"
// @Param offset query int false "Devices to skip"
//
// @Success 200 {object} ListDevicesResponse
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/devices [get]
func (h *Handler) ListAllDevices(c *gin.Context) {
	if !input.RejectUnknownQuery(c, "query", "visibility", "limit", "offset") {
		return
	}
	var query ListDevicesQuery
	if !input.BindQuery(c, &query) {
		return
	}
	devices, total, err := h.service.ListAllDevices(c.Request.Context(), query)
	if err != nil {
		writeError(c, err, "Failed to list the devices.")
		return
	}
	c.JSON(http.StatusOK, ListDevicesResponse{Data: devices, Total: total})
}

// ListAdmins godoc
//
// @Summary List admins
// @Description Returns every admin and open invitation, oldest first.
// @Tags Admin
// @Produce json
//
// @Success 200 {object} ListAdminsResponse
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/admins [get]
func (h *Handler) ListAdmins(c *gin.Context) {
	if !input.RejectUnknownQuery(c) {
		return
	}
	admins, err := h.service.ListAdmins(c.Request.Context())
	if err != nil {
		writeError(c, err, "Failed to list the admins.")
		return
	}
	c.JSON(http.StatusOK, ListAdminsResponse{Data: admins})
}

// InviteAdmin godoc
//
// @Summary Invite an admin
// @Description Gives an email admin access. Someone without an account gets a sign-up email; an existing user has access on their next visit.
// @Tags Admin
// @Accept json
// @Produce json
//
// @Param request body InviteAdminRequest true "Who to invite"
//
// @Success 201 {object} AdminResponse
// @Failure 400 {object} problem.Problem
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 409 {object} problem.Problem
// @Failure 413 {object} problem.Problem
// @Failure 415 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/admins [post]
func (h *Handler) InviteAdmin(c *gin.Context) {
	if !input.RejectUnknownQuery(c) {
		return
	}
	var req InviteAdminRequest
	if !input.BindJSON(c, &req) {
		return
	}
	created, err := h.service.InviteAdmin(c.Request.Context(), middleware.UserID(c), req)
	if err != nil {
		writeError(c, err, "Failed to invite the admin.")
		return
	}
	c.JSON(http.StatusCreated, AdminResponse{Data: *created})
}

// RemoveAdmin godoc
//
// @Summary Remove an admin
// @Description Takes admin access or an open invitation away. The person keeps their account. The last admin can't be removed (409).
// @Tags Admin
// @Produce json
//
// @Param id path string true "Admin id (UUID)"
//
// @Success 204 "No Content"
// @Failure 401 {object} problem.Problem
// @Failure 403 {object} problem.Problem
// @Failure 404 {object} problem.Problem
// @Failure 409 {object} problem.Problem
// @Failure 422 {object} problem.Problem
// @Failure 500 {object} problem.Problem
//
// @Security BearerAuth
// @Router /admin/admins/{id} [delete]
func (h *Handler) RemoveAdmin(c *gin.Context) {
	if !input.RejectUnknownQuery(c) {
		return
	}
	id, ok := input.PathUUID(c, "id")
	if !ok {
		return
	}
	if err := h.service.RemoveAdmin(c.Request.Context(), middleware.UserID(c), id); err != nil {
		writeError(c, err, "Failed to remove the admin.")
		return
	}
	c.Status(http.StatusNoContent)
}

// target checks the query keys and returns the user the path names.
func (h *Handler) target(c *gin.Context, query ...string) (string, bool) {
	if !input.RejectUnknownQuery(c, query...) {
		return "", false
	}
	userID := c.Param("userId")
	if !userIDRE.MatchString(userID) {
		problem.Write(c, problem.Validation, "One or more path parameters are invalid.", problem.Violation{In: problem.InPath, Name: "userId", Code: problem.CodeFormat, Detail: "userId must be a Clerk user id"})
		return "", false
	}
	return userID, true
}

// targetDevice is target plus the device the path names.
func (h *Handler) targetDevice(c *gin.Context, query ...string) (string, uuid.UUID, bool) {
	userID, ok := h.target(c, query...)
	if !ok {
		return "", uuid.Nil, false
	}
	id, ok := input.PathUUID(c, "id")
	return userID, id, ok
}

func respondUser(c *gin.Context, user *User, err error, fallback string) {
	if err != nil {
		writeError(c, err, fallback)
		return
	}
	c.JSON(http.StatusOK, UserResponse{Data: *user})
}

// writeError maps a service error to its problem response; anything
// unexpected becomes a 500 with fallback as the detail.
func writeError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, ErrUserNotFound):
		problem.Write(c, problem.NotFound, "User not found.")
	case errors.Is(err, ErrAdminNotFound):
		problem.Write(c, problem.NotFound, "Admin not found.")
	case errors.Is(err, owner.ErrDeviceNotFound):
		problem.Write(c, problem.NotFound, "Device not found.")
	case errors.Is(err, airquality.ErrNoData):
		problem.Write(c, problem.NoReadings, "No readings received yet.")
	case errors.Is(err, ErrAlreadyAdmin):
		problem.Write(c, problem.Conflict, "This person is already an admin or has an open invitation.")
	case errors.Is(err, ErrLastAdmin):
		problem.Write(c, problem.Conflict, "The last admin can't be removed. Invite another one first, and have them sign in.")
	case errors.Is(err, ErrProtectedUser):
		problem.Write(c, problem.Conflict, "Admins can't be suspended or deleted. Remove their admin access first.")
	case errors.Is(err, ErrNoUserFields):
		problem.Write(c, problem.Validation, "Provide at least one field to update.", problem.Violation{In: problem.InBody, Name: "request", Code: problem.CodeRequired, Detail: "provide at least one of: first_name, last_name"})
	case errors.Is(err, device.ErrNoUpdateFields):
		problem.Write(c, problem.Validation, "Provide at least one field to update.", problem.Violation{In: problem.InBody, Name: "request", Code: problem.CodeRequired, Detail: "provide at least one of: name, is_outdoor, is_public, is_location_public"})
	case errors.Is(err, ErrSharingIsOwners):
		problem.Write(c, problem.Validation, "Only the owner can turn sharing on.", problem.Violation{In: problem.InBody, Name: "is_public", Code: problem.CodeUnsupported, Detail: "admins can only set is_public and is_location_public to false"})
	default:
		problem.Fail(c, err, fallback)
	}
}
