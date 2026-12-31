package firmware

import (
	"context"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"go-aiq-backend/internal/platform/ent"
	"go-aiq-backend/internal/platform/ent/firmwarerelease"
	"go-aiq-backend/internal/platform/ent/otajob"
	"go-aiq-backend/internal/platform/owner"
)

// NewRelease is a firmware release to store.
type NewRelease struct {
	Version string
	Screen  string
	URL     string
	SHA256  string
	Size    int64
	Notes   string
}

// JobUpdate holds the job fields to change; nil fields are left unchanged.
type JobUpdate struct {
	Status     *otajob.Status
	Progress   *int
	Error      *string
	ClearError bool
	ReleaseID  *uuid.UUID
	// ApprovedBy and ApprovedAt record a new approval; set both or neither.
	ApprovedBy *string
	ApprovedAt *time.Time
}

// Repository defines data access for firmware releases and OTA jobs.
type Repository interface {
	// CreateRelease stores a release, or returns ErrReleaseExists for a
	// duplicate version and screen.
	CreateRelease(ctx context.Context, release NewRelease) (*ent.FirmwareRelease, error)
	ListReleases(ctx context.Context) ([]*ent.FirmwareRelease, error)
	// GetRelease returns the release, or ErrReleaseNotFound.
	GetRelease(ctx context.Context, id uuid.UUID) (*ent.FirmwareRelease, error)
	// GetOwnedDevice returns owner.ErrDeviceNotFound unless ownerID owns the device.
	GetOwnedDevice(ctx context.Context, ownerID string, id uuid.UUID) (*ent.Device, error)
	// LatestJob returns the newest job of a device (release and device
	// loaded), or nil.
	LatestJob(ctx context.Context, deviceID uuid.UUID) (*ent.OtaJob, error)
	// LatestJobs returns the newest job per device (release loaded).
	LatestJobs(ctx context.Context, deviceIDs []uuid.UUID) (map[uuid.UUID]*ent.OtaJob, error)
	// CreateJob stores an approved job, or returns ErrJobChanged when the
	// device already has a job in flight.
	CreateJob(ctx context.Context, deviceID, releaseID uuid.UUID, approvedBy string) (*ent.OtaJob, error)
	// UpdateJob applies update only while the job's status is one of from, so
	// a concurrent change can't be overwritten. Otherwise it returns
	// ErrJobChanged.
	UpdateJob(ctx context.Context, id uuid.UUID, from []otajob.Status, update JobUpdate) (*ent.OtaJob, error)
}

type entRepository struct {
	client *ent.Client
}

// NewEntRepository creates a firmware repository backed by the Ent client.
func NewEntRepository(client *ent.Client) Repository {
	return &entRepository{client: client}
}

func (r *entRepository) CreateRelease(ctx context.Context, release NewRelease) (*ent.FirmwareRelease, error) {
	created, err := r.client.FirmwareRelease.Create().
		SetVersion(release.Version).
		SetScreen(firmwarerelease.Screen(release.Screen)).
		SetURL(release.URL).
		SetSha256(release.SHA256).
		SetSize(release.Size).
		SetNotes(release.Notes).
		Save(ctx)
	if ent.IsConstraintError(err) {
		return nil, ErrReleaseExists
	}
	return created, err
}

func (r *entRepository) ListReleases(ctx context.Context) ([]*ent.FirmwareRelease, error) {
	return r.client.FirmwareRelease.Query().
		Order(firmwarerelease.ByCreatedAt(entsql.OrderDesc())).
		All(ctx)
}

func (r *entRepository) GetRelease(ctx context.Context, id uuid.UUID) (*ent.FirmwareRelease, error) {
	release, err := r.client.FirmwareRelease.Get(ctx, id)
	if ent.IsNotFound(err) {
		return nil, ErrReleaseNotFound
	}
	return release, err
}

func (r *entRepository) GetOwnedDevice(ctx context.Context, ownerID string, id uuid.UUID) (*ent.Device, error) {
	d, err := r.client.Device.Query().Where(owner.Device(ownerID, id)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, owner.ErrDeviceNotFound
	}
	return d, err
}

func (r *entRepository) LatestJob(ctx context.Context, deviceID uuid.UUID) (*ent.OtaJob, error) {
	job, err := r.client.OtaJob.Query().
		Where(otajob.DeviceID(deviceID)).
		WithRelease().
		WithDevice().
		Order(otajob.ByCreatedAt(entsql.OrderDesc())).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return job, err
}

func (r *entRepository) LatestJobs(ctx context.Context, deviceIDs []uuid.UUID) (map[uuid.UUID]*ent.OtaJob, error) {
	jobs, err := r.client.OtaJob.Query().
		Where(otajob.DeviceIDIn(deviceIDs...)).
		WithRelease().
		Order(otajob.ByCreatedAt(entsql.OrderDesc())).
		All(ctx)
	if err != nil {
		return nil, err
	}
	latest := make(map[uuid.UUID]*ent.OtaJob, len(deviceIDs))
	for _, job := range jobs {
		if _, seen := latest[job.DeviceID]; !seen {
			latest[job.DeviceID] = job
		}
	}
	return latest, nil
}

func (r *entRepository) CreateJob(ctx context.Context, deviceID, releaseID uuid.UUID, approvedBy string) (*ent.OtaJob, error) {
	job, err := r.client.OtaJob.Create().
		SetDeviceID(deviceID).
		SetReleaseID(releaseID).
		SetApprovedBy(approvedBy).
		Save(ctx)
	if ent.IsConstraintError(err) {
		return nil, ErrJobChanged
	}
	if err != nil {
		return nil, err
	}
	return r.client.OtaJob.Query().Where(otajob.ID(job.ID)).WithRelease().Only(ctx)
}

func (r *entRepository) UpdateJob(ctx context.Context, id uuid.UUID, from []otajob.Status, update JobUpdate) (*ent.OtaJob, error) {
	builder := r.client.OtaJob.UpdateOneID(id).Where(otajob.StatusIn(from...))
	if update.Status != nil {
		builder.SetStatus(*update.Status)
	}
	if update.Progress != nil {
		builder.SetProgress(*update.Progress)
	}
	if update.Error != nil {
		builder.SetError(*update.Error)
	} else if update.ClearError {
		builder.ClearError()
	}
	if update.ReleaseID != nil {
		builder.SetReleaseID(*update.ReleaseID)
	}
	if update.ApprovedBy != nil {
		builder.SetApprovedBy(*update.ApprovedBy)
	}
	if update.ApprovedAt != nil {
		builder.SetApprovedAt(*update.ApprovedAt)
	}
	if err := builder.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrJobChanged
		}
		return nil, err
	}
	return r.client.OtaJob.Query().Where(otajob.ID(id)).WithRelease().Only(ctx)
}
