package admin

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"go-aiq-backend/internal/airquality"
	"go-aiq-backend/internal/device"
	"go-aiq-backend/internal/devicelocation"
	"go-aiq-backend/internal/devicelog"
	"go-aiq-backend/internal/platform/owner"
	"go-aiq-backend/internal/push"
)

// world is an in-memory stand-in for everything the service depends on.
type world struct {
	admins     []Record
	identities map[string]*Identity
	device     device.UpdateDeviceRequest
	deviceErr  error
	deleteErr  error
	inviteErr  error
	getCalls   int
	// listed is the suspended or public filter of the last listing.
	listed  *bool
	invited []string
	revoked []string
	deleted []string
	// events is the order in which tokens were looked up, accounts deleted
	// and messages sent.
	events []string
}

func (w *world) List(context.Context) ([]Record, error) { return slices.Clone(w.admins), nil }
func (w *world) Create(_ context.Context, email string, invitedBy *string) (*Record, error) {
	for _, a := range w.admins {
		if a.Email == email {
			return nil, ErrAlreadyAdmin
		}
	}
	w.admins = append(w.admins, Record{Admin: Admin{ID: uuid.New(), Email: email, InvitedBy: invitedBy}})
	created := w.admins[len(w.admins)-1]
	return &created, nil
}
func (w *world) SetInvitation(_ context.Context, id uuid.UUID, invitationID string) error {
	for i := range w.admins {
		if w.admins[i].ID == id {
			w.admins[i].InvitationID = &invitationID
		}
	}
	return nil
}
func (w *world) Join(_ context.Context, id uuid.UUID, userID string, now time.Time) (bool, error) {
	for i := range w.admins {
		if w.admins[i].ID == id && w.admins[i].UserID == nil {
			w.admins[i].UserID, w.admins[i].JoinedAt = &userID, &now
			return true, nil
		}
	}
	return false, nil
}
func (w *world) Remove(_ context.Context, id uuid.UUID) (*Record, error) {
	for i, a := range w.admins {
		if a.ID == id {
			w.admins = slices.Delete(w.admins, i, i+1)
			return &a, nil
		}
	}
	return nil, ErrAdminNotFound
}
func (w *world) MonitorCounts(context.Context, []string) (map[string]int, error) {
	return map[string]int{"user_sam": 2}, nil
}

func (w *world) ListDevices(_ context.Context, _ string, public *bool, _, _ int) ([]Device, int64, error) {
	w.listed = public
	return []Device{
		{Name: "Garden", Owner: &DeviceOwner{ID: "user_sam"}},
		{Name: "Orphan", Owner: &DeviceOwner{ID: "user_gone"}},
		{Name: "Legacy"},
	}, 3, nil
}

type usersStub struct{ *world }

func (u usersStub) ListByID(_ context.Context, ids []string) ([]Identity, error) {
	var out []Identity
	for _, id := range ids {
		if who, ok := u.identities[id]; ok {
			out = append(out, *who)
		}
	}
	return out, nil
}

func (u usersStub) Get(_ context.Context, id string) (*Identity, error) {
	u.getCalls++
	if who, ok := u.identities[id]; ok {
		return who, nil
	}
	return nil, ErrUserNotFound
}
func (u usersStub) List(_ context.Context, _ string, suspended *bool, _, _ int) ([]Identity, int64, error) {
	u.listed = suspended
	return nil, 0, nil
}
func (u usersStub) UpdateName(ctx context.Context, id string, first, _ *string) (*Identity, error) {
	who, err := u.Get(ctx, id)
	if err == nil && first != nil {
		who.FirstName = *first
	}
	return who, err
}
func (u usersStub) suspended(ctx context.Context, id string, value bool) (*Identity, error) {
	who, err := u.Get(ctx, id)
	if err == nil {
		who.Suspended = value
	}
	return who, err
}
func (u usersStub) Suspend(ctx context.Context, id string) (*Identity, error) {
	return u.suspended(ctx, id, true)
}
func (u usersStub) Unsuspend(ctx context.Context, id string) (*Identity, error) {
	return u.suspended(ctx, id, false)
}
func (u usersStub) Exists(_ context.Context, email string) (bool, error) {
	for _, who := range u.identities {
		if who.Email == email {
			return true, nil
		}
	}
	return false, nil
}
func (u usersStub) Invite(_ context.Context, email string) (string, error) {
	u.invited = append(u.invited, email)
	return "inv_1", u.inviteErr
}
func (u usersStub) RevokeInvitation(_ context.Context, id string) error {
	u.revoked = append(u.revoked, id)
	return nil
}

type devicesStub struct{ *world }

func (d devicesStub) List(context.Context, string) ([]device.Device, error) { return nil, nil }
func (d devicesStub) Update(_ context.Context, _ string, id uuid.UUID, req device.UpdateDeviceRequest) (*device.Device, error) {
	d.device = req
	return &device.Device{ID: id}, d.deviceErr
}
func (d devicesStub) Delete(context.Context, string, uuid.UUID) error { return d.deviceErr }

type readingsStub struct{}

func (readingsStub) GetCurrent(context.Context, *uuid.UUID, airquality.Scope) (*airquality.CurrentAirQuality, error) {
	return &airquality.CurrentAirQuality{Status: "online", Location: &airquality.Location{Lat: 1, Lon: 2}}, nil
}
func (readingsStub) GetHistorical(context.Context, string, *uuid.UUID, airquality.Scope) ([]airquality.DataPoint, error) {
	return nil, nil
}

type logsStub struct{}

func (logsStub) List(context.Context, string, uuid.UUID, devicelog.ListQuery) ([]devicelog.Log, *int64, error) {
	return nil, nil, nil
}

func (logsStub) Filters(context.Context, string, uuid.UUID) (*devicelog.Filters, error) {
	return &devicelog.Filters{}, nil
}

type locationsStub struct{}

func (locationsStub) List(_ context.Context, ownerID string, _ uuid.UUID) ([]devicelocation.Location, error) {
	if ownerID != "user_sam" {
		return nil, owner.ErrDeviceNotFound
	}
	return []devicelocation.Location{{ID: 1, Lat: 1, Lon: 2}}, nil
}

type accountsStub struct{ *world }

func (a accountsStub) Delete(_ context.Context, id string) error {
	if a.deleteErr != nil {
		return a.deleteErr
	}
	a.events = append(a.events, "delete")
	a.deleted = append(a.deleted, id)
	return nil
}

type notifierStub struct{ *world }

func (n notifierStub) Prepare(_ context.Context, id string) func(push.Message) {
	n.events = append(n.events, "prepare:"+id)
	return func(m push.Message) { n.events = append(n.events, "send:"+m.Title) }
}

func (n notifierStub) Test(_ context.Context, id string, m push.Message) (*push.Delivery, error) {
	n.events = append(n.events, "test:"+id+":"+m.Title)
	return &push.Delivery{Enabled: true, Installs: 1, Accepted: 1}, nil
}

func (w *world) sent() []string {
	var out []string
	for _, e := range w.events {
		if title, ok := cutPrefix(e, "send:"); ok {
			out = append(out, title)
		}
	}
	return out
}

func cutPrefix(s, prefix string) (string, bool) {
	if len(s) >= len(prefix) && s[:len(prefix)] == prefix {
		return s[len(prefix):], true
	}
	return "", false
}

func ptr[T any](v T) *T { return &v }

// newWorld has one admin (boss) and one ordinary user (sam).
func newWorld() (*world, *Service) {
	w := &world{
		admins: []Record{{Admin: Admin{ID: uuid.New(), Email: "boss@example.com", UserID: ptr("user_boss")}}},
		identities: map[string]*Identity{
			"user_boss": {ID: "user_boss", Email: "boss@example.com", EmailVerified: true},
			"user_sam":  {ID: "user_sam", Email: "sam@example.com", EmailVerified: true},
		},
	}
	return w, NewService(w, Dependencies{
		Users: usersStub{w}, Devices: devicesStub{w}, Readings: readingsStub{},
		Logs: logsStub{}, Locations: locationsStub{}, Accounts: accountsStub{w}, Notifier: notifierStub{w},
	})
}

var ctx = context.Background()

func TestSeedOnlyFillsAnEmptyTable(t *testing.T) {
	w, s := newWorld()
	if err := s.Seed(ctx, "other@example.com"); err != nil || len(w.admins) != 1 {
		t.Fatalf("err = %v, admins = %v", err, w.admins)
	}
	w.admins = nil
	if err := s.Seed(ctx, ""); err != nil || len(w.admins) != 0 {
		t.Fatalf("an empty email seeded: %v, %v", err, w.admins)
	}
	if err := s.Seed(ctx, " First@Example.com "); err != nil {
		t.Fatal(err)
	}
	if len(w.admins) != 1 || w.admins[0].Email != "first@example.com" || w.admins[0].UserID != nil {
		t.Fatalf("admins = %+v", w.admins)
	}
}

func TestAuthenticateAdmin(t *testing.T) {
	invite := func(w *world) {
		w.admins = append(w.admins, Record{Admin: Admin{ID: uuid.New(), Email: "sam@example.com"}})
	}
	tests := map[string]struct {
		userID    string
		setup     func(*world)
		want      bool
		wantCalls int
	}{
		"joined admin":           {"user_boss", func(*world) {}, true, 0},
		"nobody invited":         {"user_sam", func(*world) {}, false, 0},
		"invited and verified":   {"user_sam", invite, true, 1},
		"invited but unverified": {"user_sam", func(w *world) { invite(w); w.identities["user_sam"].EmailVerified = false }, false, 1},
		"someone else invited": {"user_other", func(w *world) {
			invite(w)
			w.identities["user_other"] = &Identity{ID: "user_other", EmailVerified: true}
		}, false, 1},
		"deleted user": {"user_gone", invite, false, 1},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			w, s := newWorld()
			test.setup(w)
			ok, err := s.AuthenticateAdmin(ctx, test.userID)
			if err != nil || ok != test.want || w.getCalls != test.wantCalls {
				t.Fatalf("ok = %v, err = %v, Clerk lookups = %d", ok, err, w.getCalls)
			}
			// A second visit no longer needs Clerk.
			if test.want {
				if ok, _ := s.AuthenticateAdmin(ctx, test.userID); !ok || w.getCalls != test.wantCalls {
					t.Fatalf("second visit: ok = %v, Clerk lookups = %d", ok, w.getCalls)
				}
			}
		})
	}
}

func TestAnInvitationCanOnlyBeTakenOnce(t *testing.T) {
	w, s := newWorld()
	w.admins = append(w.admins, Record{Admin: Admin{ID: uuid.New(), Email: "sam@example.com"}})
	w.identities["user_twin"] = &Identity{ID: "user_twin", Email: "sam@example.com", EmailVerified: true}
	if ok, err := s.AuthenticateAdmin(ctx, "user_sam"); !ok || err != nil {
		t.Fatalf("ok = %v, err = %v", ok, err)
	}
	if ok, err := s.AuthenticateAdmin(ctx, "user_twin"); ok || err != nil {
		t.Fatalf("a second account took the invitation: ok = %v, err = %v", ok, err)
	}
}

func TestAdminsAreProtected(t *testing.T) {
	setups := map[string]struct {
		target string
		setup  func(*world)
	}{
		"yourself":      {"user_boss", func(*world) {}},
		"another admin": {"user_sam", func(w *world) { w.admins = append(w.admins, Record{Admin: Admin{UserID: ptr("user_sam")}}) }},
		"open invitation": {"user_sam", func(w *world) {
			w.admins = append(w.admins, Record{Admin: Admin{Email: "sam@example.com"}})
		}},
	}
	for name, test := range setups {
		t.Run(name, func(t *testing.T) {
			w, s := newWorld()
			test.setup(w)
			if _, err := s.SuspendUser(ctx, "user_boss", test.target); !errors.Is(err, ErrProtectedUser) {
				t.Errorf("suspend: err = %v", err)
			}
			if err := s.DeleteUser(ctx, "user_boss", test.target); !errors.Is(err, ErrProtectedUser) {
				t.Errorf("delete: err = %v", err)
			}
			if w.identities[test.target].Suspended || len(w.deleted) != 0 || len(w.events) != 0 {
				t.Errorf("something changed: %+v", w)
			}
		})
	}
}

func TestSuspendAndRestore(t *testing.T) {
	w, s := newWorld()
	user, err := s.SuspendUser(ctx, "user_boss", "user_sam")
	if err != nil || !user.Suspended || user.MonitorCount != 2 {
		t.Fatalf("user = %+v, err = %v", user, err)
	}
	if user, err = s.UnsuspendUser(ctx, "user_boss", "user_sam"); err != nil || user.Suspended {
		t.Fatalf("user = %+v, err = %v", user, err)
	}
	if want := []string{messageSuspended.Title, messageRestored.Title}; !slices.Equal(w.sent(), want) {
		t.Fatalf("sent = %v, want %v", w.sent(), want)
	}
}

func TestDeleteLooksUpTokensBeforeDeletingThem(t *testing.T) {
	w, s := newWorld()
	if err := s.DeleteUser(ctx, "user_boss", "user_sam"); err != nil {
		t.Fatal(err)
	}
	want := []string{"prepare:user_sam", "delete", "send:" + messageDeleted.Title}
	if !slices.Equal(w.events, want) {
		t.Fatalf("events = %v, want %v", w.events, want)
	}
}

func TestFailedChangesSendNothing(t *testing.T) {
	w, s := newWorld()
	w.deleteErr = errors.New("database down")
	w.deviceErr = owner.ErrDeviceNotFound
	if err := s.DeleteUser(ctx, "user_boss", "user_sam"); err == nil {
		t.Error("delete user succeeded")
	}
	if err := s.DeleteUser(ctx, "user_boss", "user_gone"); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("unknown user: err = %v", err)
	}
	if _, err := s.UpdateDevice(ctx, "user_boss", "user_sam", uuid.New(), device.UpdateDeviceRequest{Name: ptr("x")}); !errors.Is(err, owner.ErrDeviceNotFound) {
		t.Errorf("update device: err = %v", err)
	}
	if err := s.DeleteDevice(ctx, "user_boss", "user_sam", uuid.New()); !errors.Is(err, owner.ErrDeviceNotFound) {
		t.Errorf("delete device: err = %v", err)
	}
	if _, err := s.UpdateUser(ctx, "user_boss", "user_sam", UpdateUserRequest{}); !errors.Is(err, ErrNoUserFields) {
		t.Errorf("empty update: err = %v", err)
	}
	if len(w.sent()) != 0 {
		t.Fatalf("sent = %v", w.sent())
	}
}

func TestAdminsCanTurnSharingOffButNotOn(t *testing.T) {
	w, s := newWorld()
	for name, req := range map[string]device.UpdateDeviceRequest{
		"public":   {IsPublic: ptr(true)},
		"location": {Name: ptr("x"), IsLocationPublic: ptr(true)},
	} {
		if _, err := s.UpdateDevice(ctx, "user_boss", "user_sam", uuid.New(), req); !errors.Is(err, ErrSharingIsOwners) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	if len(w.events) != 0 {
		t.Fatalf("events = %v", w.events)
	}
	if _, err := s.UpdateDevice(ctx, "user_boss", "user_sam", uuid.New(), device.UpdateDeviceRequest{IsPublic: ptr(false)}); err != nil {
		t.Fatal(err)
	}
	if w.device.IsPublic == nil || *w.device.IsPublic || !slices.Equal(w.sent(), []string{messageMonitorChanged.Title}) {
		t.Fatalf("device = %+v, sent = %v", w.device, w.sent())
	}
}

func TestCurrentReadingsLeaveOutTheLocation(t *testing.T) {
	_, s := newWorld()
	current, err := s.DeviceCurrent(ctx, "user_sam", uuid.New())
	if err != nil || current.Location != nil || current.Status != "online" {
		t.Fatalf("current = %+v, err = %v", current, err)
	}
}

func TestListUsersFiltersByStatus(t *testing.T) {
	for status, want := range map[string]*bool{"": nil, StatusActive: ptr(false), StatusSuspended: ptr(true)} {
		w, s := newWorld()
		if _, _, err := s.ListUsers(ctx, ListUsersQuery{Status: status}); err != nil {
			t.Fatal(err)
		}
		if got := w.listed; (got == nil) != (want == nil) || (got != nil && *got != *want) {
			t.Errorf("status %q: suspended filter = %v, want %v", status, got, want)
		}
	}
}

func TestListAllDevicesNamesTheOwners(t *testing.T) {
	w, s := newWorld()
	devices, total, err := s.ListAllDevices(ctx, ListDevicesQuery{Visibility: VisibilityPrivate})
	if err != nil || total != 3 || len(devices) != 3 {
		t.Fatalf("devices = %+v, total = %d, err = %v", devices, total, err)
	}
	if w.listed == nil || *w.listed {
		t.Errorf("public filter = %v, want false", w.listed)
	}
	if o := devices[0].Owner; o == nil || o.Email != "sam@example.com" {
		t.Errorf("owner = %+v", o)
	}
	if o := devices[1].Owner; o == nil || o.ID != "user_gone" || o.Email != "" {
		t.Errorf("owner without an account = %+v", o)
	}
	if devices[2].Owner != nil {
		t.Errorf("legacy device has an owner: %+v", devices[2].Owner)
	}
}

func TestInviteAdmin(t *testing.T) {
	w, s := newWorld()
	created, err := s.InviteAdmin(ctx, "user_boss", InviteAdminRequest{Email: "new@example.com"})
	if err != nil || created.InvitedBy == nil || *created.InvitedBy != "boss@example.com" {
		t.Fatalf("created = %+v, err = %v", created, err)
	}
	if _, err := s.InviteAdmin(ctx, "user_boss", InviteAdminRequest{Email: "sam@example.com"}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(w.invited, []string{"new@example.com"}) {
		t.Fatalf("emailed = %v, want only the person without an account", w.invited)
	}
	if _, err := s.InviteAdmin(ctx, "user_boss", InviteAdminRequest{Email: "new@example.com"}); !errors.Is(err, ErrAlreadyAdmin) {
		t.Fatalf("second invitation: err = %v", err)
	}
	if err := s.RemoveAdmin(ctx, "user_boss", created.ID); err != nil || !slices.Equal(w.revoked, []string{"inv_1"}) {
		t.Fatalf("err = %v, revoked = %v", err, w.revoked)
	}
}

func TestInviteIsUndoneWhenTheEmailFails(t *testing.T) {
	w, s := newWorld()
	w.inviteErr = errors.New("clerk down")
	if _, err := s.InviteAdmin(ctx, "user_boss", InviteAdminRequest{Email: "new@example.com"}); err == nil {
		t.Fatal("expected an error")
	}
	if len(w.admins) != 1 {
		t.Fatalf("the access was left behind: %+v", w.admins)
	}
}

func TestTestNotificationNeedsARealUser(t *testing.T) {
	w, s := newWorld()
	if _, err := s.TestNotification(ctx, "user_boss", "user_gone"); !errors.Is(err, ErrUserNotFound) || len(w.events) != 0 {
		t.Fatalf("err = %v, events = %v", err, w.events)
	}
	// Admins may test their own phone.
	for _, id := range []string{"user_sam", "user_boss"} {
		got, err := s.TestNotification(ctx, "user_boss", id)
		if err != nil || got.Accepted != 1 {
			t.Fatalf("%s: got %+v, err = %v", id, got, err)
		}
	}
	want := []string{"test:user_sam:Test notification", "test:user_boss:Test notification"}
	if !slices.Equal(w.events, want) {
		t.Fatalf("events = %v", w.events)
	}
}
