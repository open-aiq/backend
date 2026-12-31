package device

import (
	"context"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"go-aiq-backend/internal/platform/ent"
	entdevice "go-aiq-backend/internal/platform/ent/device"
	"go-aiq-backend/internal/platform/owner"
)

// NewDevice is a device to store. KeyHash is the SHA-256 digest of the secret
// key, never the raw key.
type NewDevice struct {
	OwnerID          string
	DeviceID         string
	Name             string
	KeyHash          string
	IsOutdoor        bool
	IsPublic         bool
	IsLocationPublic bool
}

// Changes holds the device fields to change; nil fields are left unchanged.
type Changes struct {
	Name             *string
	IsOutdoor        *bool
	IsPublic         *bool
	IsLocationPublic *bool
}

// Repository defines the data access interface for devices. Methods that
// target one device return owner.ErrDeviceNotFound when it doesn't exist or,
// where an ownerID is given, when that owner doesn't own it.
type Repository interface {
	Create(ctx context.Context, device NewDevice) (*ent.Device, error)
	List(ctx context.Context, ownerID string) ([]*ent.Device, error)
	Get(ctx context.Context, ownerID string, id uuid.UUID) (*ent.Device, error)
	ListPublic(ctx context.Context) ([]*ent.Device, error)
	GetPublic(ctx context.Context, id uuid.UUID) (*ent.Device, error)
	// GetByDeviceID returns the device with the given public device_id.
	GetByDeviceID(ctx context.Context, deviceID string) (*ent.Device, error)
	Update(ctx context.Context, ownerID string, id uuid.UUID, changes Changes) (*ent.Device, error)
	// UpdateKey replaces the stored key digest of the device.
	UpdateKey(ctx context.Context, ownerID string, id uuid.UUID, keyHash string) (*ent.Device, error)
	// SetFirmwareVersion records the firmware version a device reported.
	SetFirmwareVersion(ctx context.Context, id uuid.UUID, version string) error
	// SetScreen records the screen controller a device reported.
	SetScreen(ctx context.Context, id uuid.UUID, screen string) error
	Delete(ctx context.Context, ownerID string, id uuid.UUID) error
}

// entRepository is an Ent-backed implementation of Repository.
type entRepository struct {
	client *ent.Client
}

// NewEntRepository creates a device repository backed by the Ent client.
func NewEntRepository(client *ent.Client) Repository {
	return &entRepository{client: client}
}

func (r *entRepository) Create(ctx context.Context, device NewDevice) (*ent.Device, error) {
	return r.client.Device.
		Create().
		SetDeviceID(device.DeviceID).
		SetOwnerID(device.OwnerID).
		SetName(device.Name).
		SetDeviceKey(device.KeyHash).
		SetIsOutdoor(device.IsOutdoor).
		SetIsPublic(device.IsPublic).
		SetIsLocationPublic(device.IsLocationPublic).
		Save(ctx)
}

func (r *entRepository) Get(ctx context.Context, ownerID string, id uuid.UUID) (*ent.Device, error) {
	return notFound(r.client.Device.Query().Where(owner.Device(ownerID, id)).Only(ctx))
}

func (r *entRepository) List(ctx context.Context, ownerID string) ([]*ent.Device, error) {
	// Newest devices first.
	return r.client.Device.
		Query().
		Where(entdevice.OwnerID(ownerID)).
		Order(entdevice.ByCreatedAt(entsql.OrderDesc())).
		All(ctx)
}

func (r *entRepository) ListPublic(ctx context.Context) ([]*ent.Device, error) {
	return r.client.Device.Query().Where(entdevice.IsPublic(true)).Order(entdevice.ByCreatedAt(entsql.OrderDesc())).All(ctx)
}

func (r *entRepository) GetPublic(ctx context.Context, id uuid.UUID) (*ent.Device, error) {
	return notFound(r.client.Device.Query().Where(entdevice.ID(id), entdevice.IsPublic(true)).Only(ctx))
}

func (r *entRepository) GetByDeviceID(ctx context.Context, deviceID string) (*ent.Device, error) {
	return notFound(r.client.Device.Query().Where(entdevice.DeviceID(deviceID)).Only(ctx))
}

func (r *entRepository) Update(ctx context.Context, ownerID string, id uuid.UUID, changes Changes) (*ent.Device, error) {
	return notFound(r.client.Device.UpdateOneID(id).
		Where(entdevice.OwnerID(ownerID)).
		SetNillableName(changes.Name).
		SetNillableIsOutdoor(changes.IsOutdoor).
		SetNillableIsPublic(changes.IsPublic).
		SetNillableIsLocationPublic(changes.IsLocationPublic).
		Save(ctx))
}

func (r *entRepository) UpdateKey(ctx context.Context, ownerID string, id uuid.UUID, keyHash string) (*ent.Device, error) {
	return notFound(r.client.Device.UpdateOneID(id).
		Where(entdevice.OwnerID(ownerID)).
		SetDeviceKey(keyHash).
		Save(ctx))
}

func (r *entRepository) SetFirmwareVersion(ctx context.Context, id uuid.UUID, version string) error {
	return r.client.Device.UpdateOneID(id).SetFirmwareVersion(version).Exec(ctx)
}

func (r *entRepository) SetScreen(ctx context.Context, id uuid.UUID, screen string) error {
	return r.client.Device.UpdateOneID(id).SetScreen(entdevice.Screen(screen)).Exec(ctx)
}

func (r *entRepository) Delete(ctx context.Context, ownerID string, id uuid.UUID) error {
	n, err := r.client.Device.Delete().Where(owner.Device(ownerID, id)).Exec(ctx)
	if err == nil && n == 0 {
		return owner.ErrDeviceNotFound
	}
	return err
}

// notFound maps Ent's not-found error to owner.ErrDeviceNotFound.
func notFound(d *ent.Device, err error) (*ent.Device, error) {
	if ent.IsNotFound(err) {
		return nil, owner.ErrDeviceNotFound
	}
	return d, err
}
