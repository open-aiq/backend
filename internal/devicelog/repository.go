package devicelog

import (
	"context"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"go-aiq-backend/internal/platform/ent"
	entlog "go-aiq-backend/internal/platform/ent/devicelog"
	"go-aiq-backend/internal/platform/owner"
)

// NewLog is a validated entry ready to store.
type NewLog struct {
	Level     entlog.Level
	Tag       string
	Message   string
	UptimeMs  int64
	BootCount int
	DeviceTs  *time.Time
}

// Repository defines data access for device logs.
type Repository interface {
	CreateBatch(ctx context.Context, deviceID uuid.UUID, logs []NewLog) error
	// DeviceOwned reports whether ownerID owns the device.
	DeviceOwned(ctx context.Context, ownerID string, deviceID uuid.UUID) (bool, error)
	// List returns up to limit logs at the given levels, newest first, with
	// id < before (0 = no cursor). An empty tag matches every tag.
	List(ctx context.Context, deviceID uuid.UUID, levels []entlog.Level, tag string, before int64, limit int) ([]*ent.DeviceLog, error)
	// Levels returns each level the device has stored logs at, in any order.
	Levels(ctx context.Context, deviceID uuid.UUID) ([]string, error)
	// Tags returns each tag the device's logs have, in any order. Logs without
	// one are left out.
	Tags(ctx context.Context, deviceID uuid.UUID) ([]string, error)
	DeleteOlderThan(ctx context.Context, cutoff time.Time) (int, error)
}

type entRepository struct {
	client *ent.Client
}

// NewEntRepository creates a device log repository backed by the Ent client.
func NewEntRepository(client *ent.Client) Repository {
	return &entRepository{client: client}
}

func (r *entRepository) CreateBatch(ctx context.Context, deviceID uuid.UUID, logs []NewLog) error {
	builders := make([]*ent.DeviceLogCreate, 0, len(logs))
	for _, log := range logs {
		builders = append(builders, r.client.DeviceLog.Create().
			SetDeviceID(deviceID).
			SetLevel(log.Level).
			SetTag(log.Tag).
			SetMessage(log.Message).
			SetUptimeMs(log.UptimeMs).
			SetBootCount(log.BootCount).
			SetNillableDeviceTs(log.DeviceTs))
	}
	return r.client.DeviceLog.CreateBulk(builders...).Exec(ctx)
}

func (r *entRepository) DeviceOwned(ctx context.Context, ownerID string, deviceID uuid.UUID) (bool, error) {
	return r.client.Device.Query().Where(owner.Device(ownerID, deviceID)).Exist(ctx)
}

func (r *entRepository) List(ctx context.Context, deviceID uuid.UUID, levels []entlog.Level, tag string, before int64, limit int) ([]*ent.DeviceLog, error) {
	query := r.client.DeviceLog.Query().Where(entlog.DeviceID(deviceID), entlog.LevelIn(levels...))
	if tag != "" {
		query = query.Where(entlog.Tag(tag))
	}
	if before > 0 {
		query = query.Where(entlog.IDLT(before))
	}
	return query.Order(entlog.ByID(entsql.OrderDesc())).Limit(limit).All(ctx)
}

func (r *entRepository) Levels(ctx context.Context, deviceID uuid.UUID) ([]string, error) {
	return r.client.DeviceLog.Query().Where(entlog.DeviceID(deviceID)).GroupBy(entlog.FieldLevel).Strings(ctx)
}

func (r *entRepository) Tags(ctx context.Context, deviceID uuid.UUID) ([]string, error) {
	return r.client.DeviceLog.Query().Where(entlog.DeviceID(deviceID), entlog.TagNEQ("")).GroupBy(entlog.FieldTag).Strings(ctx)
}

func (r *entRepository) DeleteOlderThan(ctx context.Context, cutoff time.Time) (int, error) {
	return r.client.DeviceLog.Delete().Where(entlog.CreatedAtLT(cutoff)).Exec(ctx)
}
