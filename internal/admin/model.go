package admin

import (
	"time"

	"github.com/google/uuid"

	"go-aiq-backend/internal/push"
)

// Me confirms the caller's admin access.
type Me struct {
	UserID string `json:"user_id" example:"user_2abc"`
}

// User is an account as admins see it.
type User struct {
	ID           string     `json:"id" example:"user_2abc"`
	Email        string     `json:"email" example:"sam@example.com"`
	FirstName    string     `json:"first_name" example:"Sam"`
	LastName     string     `json:"last_name" example:"Lee"`
	ImageURL     string     `json:"image_url"`
	Suspended    bool       `json:"suspended"`
	IsAdmin      bool       `json:"is_admin"`
	MonitorCount int        `json:"monitor_count" example:"2"`
	CreatedAt    time.Time  `json:"created_at"`
	LastActiveAt *time.Time `json:"last_active_at"`
}

// The states a user listing can be filtered by.
const (
	StatusActive    = "active"
	StatusSuspended = "suspended"
)

// ListUsersQuery searches, filters and pages through users.
type ListUsersQuery struct {
	Query  string `form:"query" mod:"trim" validate:"max=100"`
	Status string `form:"status" validate:"omitempty,oneof=active suspended"`
	Limit  int    `form:"limit" validate:"omitempty,gte=1,lte=100"`
	Offset int    `form:"offset" validate:"gte=0"`
}

// UpdateUserRequest changes a user's name. Only the provided fields change;
// an empty string clears one.
type UpdateUserRequest struct {
	FirstName *string `json:"first_name,omitempty" mod:"trim" validate:"omitempty,max=100" example:"Sam"`
	LastName  *string `json:"last_name,omitempty" mod:"trim" validate:"omitempty,max=100" example:"Lee"`
}

// The visibilities a device listing can be filtered by.
const (
	VisibilityPublic  = "public"
	VisibilityPrivate = "private"
)

// ListDevicesQuery searches, filters and pages through every device.
type ListDevicesQuery struct {
	Query      string `form:"query" mod:"trim" validate:"max=100"`
	Visibility string `form:"visibility" validate:"omitempty,oneof=public private"`
	Limit      int    `form:"limit" validate:"omitempty,gte=1,lte=100"`
	Offset     int    `form:"offset" validate:"gte=0"`
}

// Device is a device with its owner, as listed across all accounts.
type Device struct {
	ID              uuid.UUID `json:"id"`
	DeviceID        string    `json:"device_id" example:"dev_9f1c8a3b4d2e4f0a5b6c7d8e9f001122"`
	Name            string    `json:"name" example:"Living Room Sensor"`
	IsOutdoor       bool      `json:"is_outdoor" example:"false"`
	IsPublic        bool      `json:"is_public" example:"false"`
	FirmwareVersion *string   `json:"firmware_version" example:"0.1.0"`
	// Owner is null for devices from before accounts existed.
	Owner     *DeviceOwner `json:"owner"`
	CreatedAt time.Time    `json:"created_at"`
}

// DeviceOwner names a device's owner. Only the id is set when the account no
// longer exists.
type DeviceOwner struct {
	ID        string `json:"id" example:"user_2abc"`
	Email     string `json:"email" example:"sam@example.com"`
	FirstName string `json:"first_name" example:"Sam"`
	LastName  string `json:"last_name" example:"Lee"`
}

// Admin is someone with admin access, or an open invitation to it.
type Admin struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email" example:"sam@example.com"`
	// UserID is null until the admin first uses their access.
	UserID *string `json:"user_id" example:"user_2abc"`
	// InvitedBy is the inviting admin's email; null for the first admin.
	InvitedBy *string    `json:"invited_by" example:"alex@example.com"`
	JoinedAt  *time.Time `json:"joined_at"`
	CreatedAt time.Time  `json:"created_at"`
}

// InviteAdminRequest names the person to give admin access.
type InviteAdminRequest struct {
	Email string `json:"email" mod:"trim,lcase" validate:"required,max=320,email" example:"sam@example.com"`
}

// Response types for swagger documentation.

type MeResponse struct {
	Data Me `json:"data"`
}

type UserResponse struct {
	Data User `json:"data"`
}

type TestNotificationResponse struct {
	Data push.Delivery `json:"data"`
}

type ListUsersResponse struct {
	Data []User `json:"data"`
	// Total counts every match, not only this page.
	Total int64 `json:"total" example:"42"`
}

type ListDevicesResponse struct {
	Data []Device `json:"data"`
	// Total counts every match, not only this page.
	Total int64 `json:"total" example:"42"`
}

type AdminResponse struct {
	Data Admin `json:"data"`
}

type ListAdminsResponse struct {
	Data []Admin `json:"data"`
}
