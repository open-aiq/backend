package device

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"go-aiq-backend/internal/platform/ent"
	entdevice "go-aiq-backend/internal/platform/ent/device"
	"go-aiq-backend/internal/platform/owner"
)

type deviceRepositoryStub struct {
	existing        *ent.Device
	updated         Changes
	byDeviceID      *ent.Device
	firmwareVersion string
	firmwareWrites  int
	screenWrites    int
}

func (r *deviceRepositoryStub) Create(context.Context, NewDevice) (*ent.Device, error) {
	return nil, nil
}
func (r *deviceRepositoryStub) List(context.Context, string) ([]*ent.Device, error) { return nil, nil }
func (r *deviceRepositoryStub) ListPublic(context.Context) ([]*ent.Device, error)   { return nil, nil }
func (r *deviceRepositoryStub) Get(context.Context, string, uuid.UUID) (*ent.Device, error) {
	return r.existing, nil
}
func (r *deviceRepositoryStub) GetPublic(context.Context, uuid.UUID) (*ent.Device, error) {
	return nil, nil
}
func (r *deviceRepositoryStub) GetByDeviceID(context.Context, string) (*ent.Device, error) {
	if r.byDeviceID == nil {
		return nil, owner.ErrDeviceNotFound
	}
	return r.byDeviceID, nil
}
func (r *deviceRepositoryStub) Update(_ context.Context, _ string, id uuid.UUID, req Changes) (*ent.Device, error) {
	r.updated = req
	locationPublic := req.IsLocationPublic != nil && *req.IsLocationPublic
	isPublic := req.IsPublic == nil || *req.IsPublic
	return &ent.Device{ID: id, Name: "Sensor", IsPublic: isPublic, IsLocationPublic: locationPublic}, nil
}
func (r *deviceRepositoryStub) UpdateKey(context.Context, string, uuid.UUID, string) (*ent.Device, error) {
	return nil, nil
}
func (r *deviceRepositoryStub) Delete(context.Context, string, uuid.UUID) error { return nil }
func (r *deviceRepositoryStub) SetFirmwareVersion(_ context.Context, _ uuid.UUID, version string) error {
	r.firmwareVersion = version
	r.firmwareWrites++
	if r.byDeviceID != nil {
		r.byDeviceID.FirmwareVersion = &version
	}
	return nil
}

func (r *deviceRepositoryStub) SetScreen(_ context.Context, _ uuid.UUID, screen string) error {
	value := entdevice.Screen(screen)
	r.byDeviceID.Screen = &value
	r.screenWrites++
	return nil
}

func TestUpdateMakingPrivateResetsLocationConsent(t *testing.T) {
	repo := &deviceRepositoryStub{}
	value := false
	_, err := NewService(repo, nil).Update(context.Background(), "owner", uuid.New(), UpdateDeviceRequest{IsPublic: &value})
	if err != nil {
		t.Fatal(err)
	}
	if repo.updated.IsLocationPublic == nil || *repo.updated.IsLocationPublic {
		t.Fatal("location consent was not reset")
	}
}

func TestUpdateRejectsLocationConsentForPrivateDevice(t *testing.T) {
	repo := &deviceRepositoryStub{existing: &ent.Device{IsPublic: false}}
	value := true
	_, err := NewService(repo, nil).Update(context.Background(), "owner", uuid.New(), UpdateDeviceRequest{IsLocationPublic: &value})
	if err != ErrLocationRequiresPublic {
		t.Fatalf("got %v, want %v", err, ErrLocationRequiresPublic)
	}
}

func TestUpdateAllowsLocationConsentForExistingPublicDevice(t *testing.T) {
	repo := &deviceRepositoryStub{existing: &ent.Device{IsPublic: true}}
	value := true
	_, err := NewService(repo, nil).Update(context.Background(), "owner", uuid.New(), UpdateDeviceRequest{IsLocationPublic: &value})
	if err != nil {
		t.Fatal(err)
	}
	if repo.updated.IsLocationPublic == nil || !*repo.updated.IsLocationPublic {
		t.Fatal("location consent was not saved")
	}
}

func TestAuthenticateDeviceRecordsChangedFirmwareVersion(t *testing.T) {
	old := "0.1.0"
	repo := &deviceRepositoryStub{byDeviceID: &ent.Device{ID: uuid.New(), DeviceKey: hashDeviceKey("sk_good"), FirmwareVersion: &old}}
	service := NewService(repo, nil)

	id, ok, err := service.AuthenticateDevice(context.Background(), "dev_1", "sk_good", "0.2.0", "")
	if err != nil || !ok || id != repo.byDeviceID.ID {
		t.Fatalf("id = %s, ok = %v, err = %v", id, ok, err)
	}
	if repo.firmwareVersion != "0.2.0" || repo.firmwareWrites != 1 {
		t.Fatalf("version = %q, writes = %d", repo.firmwareVersion, repo.firmwareWrites)
	}

	if _, _, err := service.AuthenticateDevice(context.Background(), "dev_1", "sk_good", "0.2.0", ""); err != nil {
		t.Fatal(err)
	}
	if _, _, err := service.AuthenticateDevice(context.Background(), "dev_1", "sk_good", "", ""); err != nil {
		t.Fatal(err)
	}
	if repo.firmwareWrites != 1 {
		t.Fatalf("unchanged or empty versions must not be written; writes = %d", repo.firmwareWrites)
	}
}

func TestAuthenticateDeviceRecordsChangedScreen(t *testing.T) {
	repo := &deviceRepositoryStub{byDeviceID: &ent.Device{ID: uuid.New(), DeviceKey: hashDeviceKey("sk_good")}}
	service := NewService(repo, nil)
	for _, step := range []struct {
		key, screen, want string
		writes            int
	}{
		{"sk_bad", "ssd1306", "", 0},
		{"sk_good", "", "", 0},
		{"sk_good", "sh1106", "sh1106", 1},
		{"sk_good", "sh1106", "sh1106", 1},
		{"sk_good", "", "sh1106", 1},
		{"sk_good", "ssd1306", "ssd1306", 2},
	} {
		if _, _, err := service.AuthenticateDevice(context.Background(), "dev_1", step.key, "", step.screen); err != nil {
			t.Fatal(err)
		}
		got := ""
		if repo.byDeviceID.Screen != nil {
			got = string(*repo.byDeviceID.Screen)
		}
		if got != step.want || repo.screenWrites != step.writes {
			t.Fatalf("%+v: screen = %q, writes = %d", step, got, repo.screenWrites)
		}
	}
}

func TestAuthenticateDeviceRejectsBadCredentials(t *testing.T) {
	repo := &deviceRepositoryStub{byDeviceID: &ent.Device{ID: uuid.New(), DeviceKey: hashDeviceKey("sk_good")}}
	if _, ok, err := NewService(repo, nil).AuthenticateDevice(context.Background(), "dev_1", "sk_bad", "0.2.0", ""); ok || err != nil {
		t.Fatalf("wrong key: ok = %v, err = %v", ok, err)
	}
	if repo.firmwareWrites != 0 {
		t.Fatal("firmware version must not be recorded for a rejected device")
	}
	if _, ok, err := NewService(&deviceRepositoryStub{}, nil).AuthenticateDevice(context.Background(), "dev_x", "sk", "", ""); ok || err != nil {
		t.Fatalf("unknown device: ok = %v, err = %v", ok, err)
	}
}
