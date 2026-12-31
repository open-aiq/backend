package admin

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"go-aiq-backend/internal/airquality"
	"go-aiq-backend/internal/device"
	"go-aiq-backend/internal/devicelocation"
	"go-aiq-backend/internal/devicelog"
	"go-aiq-backend/internal/push"
)

var (
	// ErrUserNotFound is returned when no account has the given id.
	ErrUserNotFound = errors.New("user not found")
	// ErrAdminNotFound is returned when no admin has the given id.
	ErrAdminNotFound = errors.New("admin not found")
	// ErrAlreadyAdmin is returned when inviting an email that has access or
	// an open invitation.
	ErrAlreadyAdmin = errors.New("already an admin or invited")
	// ErrLastAdmin is returned when a removal would leave no working admin.
	ErrLastAdmin = errors.New("the last admin can't be removed")
	// ErrProtectedUser is returned when an admin tries to suspend or delete
	// themself or another admin.
	ErrProtectedUser = errors.New("admins can't be suspended or deleted")
	// ErrNoUserFields is returned when a user update contains no fields.
	ErrNoUserFields = errors.New("no user fields to update")
	// ErrSharingIsOwners is returned when an admin tries to turn sharing on.
	// Consent to publish readings or a location belongs to the owner.
	ErrSharingIsOwners = errors.New("only the owner can turn sharing on")
)

// defaultLimit is the page size when a listing names none.
const defaultLimit = 25

// Devices is what admins do with a user's devices. Implemented by
// device.Service.
type Devices interface {
	List(ctx context.Context, ownerID string) ([]device.Device, error)
	Update(ctx context.Context, ownerID string, id uuid.UUID, req device.UpdateDeviceRequest) (*device.Device, error)
	Delete(ctx context.Context, ownerID string, id uuid.UUID) error
}

// Readings reads a device's air quality. Implemented by airquality.Service.
type Readings interface {
	GetCurrent(ctx context.Context, deviceID *uuid.UUID, scope airquality.Scope) (*airquality.CurrentAirQuality, error)
	GetHistorical(ctx context.Context, timeline string, deviceID *uuid.UUID, scope airquality.Scope) ([]airquality.DataPoint, error)
}

// Logs reads a device's logs. Implemented by devicelog.Service.
type Logs interface {
	List(ctx context.Context, ownerID string, deviceID uuid.UUID, query devicelog.ListQuery) ([]devicelog.Log, *int64, error)
	Filters(ctx context.Context, ownerID string, deviceID uuid.UUID) (*devicelog.Filters, error)
}

// Locations reads where a device has been. Implemented by
// devicelocation.Service.
type Locations interface {
	List(ctx context.Context, ownerID string, deviceID uuid.UUID) ([]devicelocation.Location, error)
}

// Accounts deletes a user with everything they own. Implemented by
// account.Service.
type Accounts interface {
	Delete(ctx context.Context, userID string) error
}

// Notifier tells a user about a change. Implemented by push.Service.
type Notifier interface {
	Prepare(ctx context.Context, userID string) func(push.Message)
	Test(ctx context.Context, userID string, message push.Message) (*push.Delivery, error)
}

// Dependencies are the services the admin service builds on.
type Dependencies struct {
	Users     Users
	Devices   Devices
	Readings  Readings
	Logs      Logs
	Locations Locations
	Accounts  Accounts
	Notifier  Notifier
}

// Service handles admin business logic.
type Service struct {
	repo Repository
	Dependencies
	now func() time.Time
}

// NewService creates a new admin service.
func NewService(repo Repository, deps Dependencies) *Service {
	return &Service{repo: repo, Dependencies: deps, now: time.Now}
}

// Seed invites the first admin when there are none. It never adds a second
// one, so removing the seeded admin later sticks.
func (s *Service) Seed(ctx context.Context, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return nil
	}
	admins, err := s.repo.List(ctx)
	if err != nil {
		return fmt.Errorf("list admins: %w", err)
	}
	if len(admins) > 0 {
		return nil
	}
	// ErrAlreadyAdmin means another server instance got there first.
	if _, err := s.repo.Create(ctx, email, nil); err != nil && !errors.Is(err, ErrAlreadyAdmin) {
		return fmt.Errorf("seed admin: %w", err)
	}
	return nil
}

// AuthenticateAdmin reports whether the user is an admin. A user whose
// verified primary email has an open invitation becomes one here.
// Implements middleware.AdminAuthenticator.
func (s *Service) AuthenticateAdmin(ctx context.Context, userID string) (bool, error) {
	admins, err := s.repo.List(ctx)
	if err != nil {
		return false, fmt.Errorf("list admins: %w", err)
	}
	open := make(map[string]uuid.UUID)
	for _, a := range admins {
		if a.UserID == nil {
			open[a.Email] = a.ID
		} else if *a.UserID == userID {
			return true, nil
		}
	}
	// Only ask Clerk who this is while someone could still claim access.
	if len(open) == 0 {
		return false, nil
	}
	who, err := s.Users.Get(ctx, userID)
	if errors.Is(err, ErrUserNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("get user: %w", err)
	}
	id, invited := open[who.Email]
	if !invited || !who.EmailVerified {
		return false, nil
	}
	joined, err := s.repo.Join(ctx, id, userID, s.now())
	if err != nil {
		return false, fmt.Errorf("join admins: %w", err)
	}
	if joined {
		audit(ctx, userID, "admin.join", "admin_id", id)
	}
	return joined, nil
}

// ListUsers returns one page of users and how many match in all.
func (s *Service) ListUsers(ctx context.Context, query ListUsersQuery) ([]User, int64, error) {
	limit := query.Limit
	if limit == 0 {
		limit = defaultLimit
	}
	var suspended *bool
	if query.Status != "" {
		only := query.Status == StatusSuspended
		suspended = &only
	}
	identities, total, err := s.Users.List(ctx, query.Query, suspended, limit, query.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	users, err := s.describe(ctx, identities...)
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// GetUser returns one user.
func (s *Service) GetUser(ctx context.Context, userID string) (*User, error) {
	who, err := s.Users.Get(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return s.describeOne(ctx, who)
}

// UpdateUser changes a user's name.
func (s *Service) UpdateUser(ctx context.Context, actorID, userID string, req UpdateUserRequest) (*User, error) {
	if req.FirstName == nil && req.LastName == nil {
		return nil, ErrNoUserFields
	}
	notify := s.Notifier.Prepare(ctx, userID)
	who, err := s.Users.UpdateName(ctx, userID, req.FirstName, req.LastName)
	if err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}
	audit(ctx, actorID, "user.update", "target_user_id", userID)
	notify(messageNameChanged)
	return s.describeOne(ctx, who)
}

// SuspendUser signs a user out everywhere and blocks sign-in. Their monitors
// and data stay, and the monitors keep recording.
func (s *Service) SuspendUser(ctx context.Context, actorID, userID string) (*User, error) {
	if err := s.checkUnprotected(ctx, actorID, userID); err != nil {
		return nil, err
	}
	notify := s.Notifier.Prepare(ctx, userID)
	who, err := s.Users.Suspend(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("suspend user: %w", err)
	}
	audit(ctx, actorID, "user.suspend", "target_user_id", userID)
	notify(messageSuspended)
	return s.describeOne(ctx, who)
}

// UnsuspendUser lets a suspended user sign in again.
func (s *Service) UnsuspendUser(ctx context.Context, actorID, userID string) (*User, error) {
	notify := s.Notifier.Prepare(ctx, userID)
	who, err := s.Users.Unsuspend(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("unsuspend user: %w", err)
	}
	audit(ctx, actorID, "user.unsuspend", "target_user_id", userID)
	notify(messageRestored)
	return s.describeOne(ctx, who)
}

// TestNotification sends a user a test notification and reports how it went.
func (s *Service) TestNotification(ctx context.Context, actorID, userID string) (*push.Delivery, error) {
	if _, err := s.Users.Get(ctx, userID); err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	delivery, err := s.Notifier.Test(ctx, userID, messageTest)
	if err != nil {
		return nil, fmt.Errorf("send test notification: %w", err)
	}
	audit(ctx, actorID, "user.test_notification", "target_user_id", userID)
	return delivery, nil
}

// DeleteUser permanently deletes a user, their devices and the devices' data.
func (s *Service) DeleteUser(ctx context.Context, actorID, userID string) error {
	if err := s.checkUnprotected(ctx, actorID, userID); err != nil {
		return err
	}
	// Deleting the account deletes its push tokens, so look them up first.
	notify := s.Notifier.Prepare(ctx, userID)
	if err := s.Accounts.Delete(ctx, userID); err != nil {
		return fmt.Errorf("delete account: %w", err)
	}
	audit(ctx, actorID, "user.delete", "target_user_id", userID)
	notify(messageDeleted)
	return nil
}

// checkUnprotected refuses the caller and other admins, including people
// whose invitation is still open. It also checks that the user exists.
func (s *Service) checkUnprotected(ctx context.Context, actorID, userID string) error {
	if actorID == userID {
		return ErrProtectedUser
	}
	target, err := s.GetUser(ctx, userID)
	if err != nil {
		return err
	}
	if target.IsAdmin {
		return ErrProtectedUser
	}
	return nil
}

// ListAllDevices returns one page of every account's devices with their
// owners, and how many match in all.
func (s *Service) ListAllDevices(ctx context.Context, query ListDevicesQuery) ([]Device, int64, error) {
	limit := query.Limit
	if limit == 0 {
		limit = defaultLimit
	}
	var public *bool
	if query.Visibility != "" {
		only := query.Visibility == VisibilityPublic
		public = &only
	}
	devices, total, err := s.repo.ListDevices(ctx, query.Query, public, limit, query.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list devices: %w", err)
	}
	var ids []string
	for _, d := range devices {
		if d.Owner != nil && !slices.Contains(ids, d.Owner.ID) {
			ids = append(ids, d.Owner.ID)
		}
	}
	owners, err := s.Users.ListByID(ctx, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("list owners: %w", err)
	}
	for _, d := range devices {
		for _, who := range owners {
			if d.Owner != nil && d.Owner.ID == who.ID {
				d.Owner.Email, d.Owner.FirstName, d.Owner.LastName = who.Email, who.FirstName, who.LastName
			}
		}
	}
	return devices, total, nil
}

// ListDevices returns a user's devices, newest first.
func (s *Service) ListDevices(ctx context.Context, userID string) ([]device.Device, error) {
	return s.Devices.List(ctx, userID)
}

// UpdateDevice changes a user's device. Sharing can be turned off, never on.
func (s *Service) UpdateDevice(ctx context.Context, actorID, userID string, id uuid.UUID, req device.UpdateDeviceRequest) (*device.Device, error) {
	if isTrue(req.IsPublic) || isTrue(req.IsLocationPublic) {
		return nil, ErrSharingIsOwners
	}
	notify := s.Notifier.Prepare(ctx, userID)
	updated, err := s.Devices.Update(ctx, userID, id, req)
	if err != nil {
		return nil, err
	}
	audit(ctx, actorID, "device.update", "target_user_id", userID, "target_device_id", id)
	notify(messageMonitorChanged)
	return updated, nil
}

// DeleteDevice permanently deletes a user's device and its data.
func (s *Service) DeleteDevice(ctx context.Context, actorID, userID string, id uuid.UUID) error {
	notify := s.Notifier.Prepare(ctx, userID)
	if err := s.Devices.Delete(ctx, userID, id); err != nil {
		return err
	}
	audit(ctx, actorID, "device.delete", "target_user_id", userID, "target_device_id", id)
	notify(messageMonitorDeleted)
	return nil
}

// DeviceCurrent returns a device's current readings without its location.
func (s *Service) DeviceCurrent(ctx context.Context, userID string, id uuid.UUID) (*airquality.CurrentAirQuality, error) {
	current, err := s.Readings.GetCurrent(ctx, &id, airquality.Scope{OwnerID: userID})
	if err != nil {
		return nil, err
	}
	current.Location = nil
	return current, nil
}

// DeviceHistorical returns a device's readings over a timeline.
func (s *Service) DeviceHistorical(ctx context.Context, userID string, id uuid.UUID, timeline string) ([]airquality.DataPoint, error) {
	return s.Readings.GetHistorical(ctx, timeline, &id, airquality.Scope{OwnerID: userID})
}

// DeviceLogs returns a page of a device's logs and the next page's cursor.
func (s *Service) DeviceLogs(ctx context.Context, userID string, id uuid.UUID, query devicelog.ListQuery) ([]devicelog.Log, *int64, error) {
	return s.Logs.List(ctx, userID, id, query)
}

// DeviceLogFilters returns the levels and tags a device has logs with.
func (s *Service) DeviceLogFilters(ctx context.Context, userID string, id uuid.UUID) (*devicelog.Filters, error) {
	return s.Logs.Filters(ctx, userID, id)
}

// DeviceLocations returns a device's latest locations, newest taken first.
func (s *Service) DeviceLocations(ctx context.Context, userID string, id uuid.UUID) ([]devicelocation.Location, error) {
	return s.Locations.List(ctx, userID, id)
}

// ListAdmins returns every admin and open invitation, oldest first.
func (s *Service) ListAdmins(ctx context.Context) ([]Admin, error) {
	records, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list admins: %w", err)
	}
	out := make([]Admin, 0, len(records))
	for _, r := range records {
		out = append(out, r.Admin)
	}
	return out, nil
}

// InviteAdmin gives an email admin access. Someone without an account gets a
// sign-up email from Clerk; an existing user has access on their next visit.
func (s *Service) InviteAdmin(ctx context.Context, actorID string, req InviteAdminRequest) (*Admin, error) {
	inviter, err := s.adminEmail(ctx, actorID)
	if err != nil {
		return nil, err
	}
	created, err := s.repo.Create(ctx, req.Email, inviter)
	if err != nil {
		return nil, fmt.Errorf("create admin: %w", err)
	}
	if err := s.sendInvitation(ctx, created); err != nil {
		// Without the email they'd never know, so take the access back.
		if _, undoErr := s.repo.Remove(context.WithoutCancel(ctx), created.ID); undoErr != nil {
			err = errors.Join(err, fmt.Errorf("undo invitation: %w", undoErr))
		}
		return nil, err
	}
	audit(ctx, actorID, "admin.invite", "admin_id", created.ID)
	return &created.Admin, nil
}

func (s *Service) sendInvitation(ctx context.Context, admin *Record) error {
	exists, err := s.Users.Exists(ctx, admin.Email)
	if err != nil {
		return fmt.Errorf("find user: %w", err)
	}
	if exists {
		return nil
	}
	invitationID, err := s.Users.Invite(ctx, admin.Email)
	if err != nil {
		return fmt.Errorf("invite user: %w", err)
	}
	if err := s.repo.SetInvitation(ctx, admin.ID, invitationID); err != nil {
		return fmt.Errorf("save invitation: %w", err)
	}
	return nil
}

// RemoveAdmin takes admin access or an open invitation away. The person's
// own account stays.
func (s *Service) RemoveAdmin(ctx context.Context, actorID string, id uuid.UUID) error {
	removed, err := s.repo.Remove(ctx, id)
	if err != nil {
		return fmt.Errorf("remove admin: %w", err)
	}
	audit(ctx, actorID, "admin.remove", "admin_id", id)
	if removed.UserID == nil && removed.InvitationID != nil {
		// The access is already gone; a leftover link only opens sign-up.
		if err := s.Users.RevokeInvitation(ctx, *removed.InvitationID); err != nil {
			slog.ErrorContext(ctx, "revoke invitation failed", "admin_id", id, "error", err)
		}
	}
	return nil
}

func (s *Service) adminEmail(ctx context.Context, userID string) (*string, error) {
	admins, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list admins: %w", err)
	}
	for _, a := range admins {
		if a.UserID != nil && *a.UserID == userID {
			return &a.Email, nil
		}
	}
	return nil, nil
}

func (s *Service) describeOne(ctx context.Context, who *Identity) (*User, error) {
	users, err := s.describe(ctx, *who)
	if err != nil {
		return nil, err
	}
	return &users[0], nil
}

// describe adds monitor counts and admin access to identities.
func (s *Service) describe(ctx context.Context, identities ...Identity) ([]User, error) {
	users := make([]User, 0, len(identities))
	if len(identities) == 0 {
		return users, nil
	}
	ids := make([]string, 0, len(identities))
	for _, who := range identities {
		ids = append(ids, who.ID)
	}
	counts, err := s.repo.MonitorCounts(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("count monitors: %w", err)
	}
	admins, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list admins: %w", err)
	}
	joined := make(map[string]bool)
	invited := make(map[string]bool)
	for _, a := range admins {
		if a.UserID != nil {
			joined[*a.UserID] = true
		} else {
			invited[a.Email] = true
		}
	}
	for _, who := range identities {
		users = append(users, User{
			ID:           who.ID,
			Email:        who.Email,
			FirstName:    who.FirstName,
			LastName:     who.LastName,
			ImageURL:     who.ImageURL,
			Suspended:    who.Suspended,
			IsAdmin:      joined[who.ID] || (who.EmailVerified && invited[who.Email]),
			MonitorCount: counts[who.ID],
			CreatedAt:    who.CreatedAt,
			LastActiveAt: who.LastActiveAt,
		})
	}
	return users, nil
}

// audit logs an admin's change: who, what and to whom. It names ids only,
// never emails or names.
func audit(ctx context.Context, actorID, action string, target ...any) {
	slog.InfoContext(ctx, "admin action", append([]any{"action", action, "actor_user_id", actorID}, target...)...)
}

func isTrue(b *bool) bool { return b != nil && *b }
