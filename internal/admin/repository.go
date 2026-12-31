package admin

import (
	"context"
	"database/sql"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"go-aiq-backend/internal/platform/ent"
	entadmin "go-aiq-backend/internal/platform/ent/admin"
	entdevice "go-aiq-backend/internal/platform/ent/device"
)

// Record is a stored admin.
type Record struct {
	Admin
	// InvitationID is the Clerk invitation to revoke with the access.
	InvitationID *string
}

// Repository defines the data access interface for admins.
type Repository interface {
	// List returns every admin and open invitation, oldest first.
	List(ctx context.Context) ([]Record, error)
	// Create adds an open invitation. It returns ErrAlreadyAdmin when the
	// email already has one or is an admin.
	Create(ctx context.Context, email string, invitedBy *string) (*Record, error)
	SetInvitation(ctx context.Context, id uuid.UUID, invitationID string) error
	// Join ties an open invitation to a Clerk user. It reports false when the
	// invitation is gone or was already taken.
	Join(ctx context.Context, id uuid.UUID, userID string, now time.Time) (bool, error)
	// Remove deletes an admin. It returns ErrAdminNotFound, or ErrLastAdmin
	// when nobody who has joined would be left.
	Remove(ctx context.Context, id uuid.UUID) (*Record, error)
	// MonitorCounts returns how many devices each user owns; users without
	// any are left out.
	MonitorCounts(ctx context.Context, userIDs []string) (map[string]int, error)
	// ListDevices returns one page of matching devices, newest first, and how
	// many match in all. Owners have only their id. The query looks in names
	// and device ids; a nil public matches both kinds.
	ListDevices(ctx context.Context, query string, public *bool, limit, offset int) ([]Device, int64, error)
}

// entRepository is an Ent-backed implementation of Repository.
type entRepository struct {
	client *ent.Client
}

// NewEntRepository creates an admin repository backed by the Ent client.
func NewEntRepository(client *ent.Client) Repository {
	return &entRepository{client: client}
}

func (r *entRepository) List(ctx context.Context) ([]Record, error) {
	rows, err := r.client.Admin.Query().Order(entadmin.ByCreatedAt(), entadmin.ByID()).All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Record, 0, len(rows))
	for _, row := range rows {
		out = append(out, *toRecord(row))
	}
	return out, nil
}

func (r *entRepository) Create(ctx context.Context, email string, invitedBy *string) (*Record, error) {
	row, err := r.client.Admin.Create().SetEmail(email).SetNillableInvitedBy(invitedBy).Save(ctx)
	if ent.IsConstraintError(err) {
		return nil, ErrAlreadyAdmin
	}
	if err != nil {
		return nil, err
	}
	return toRecord(row), nil
}

func (r *entRepository) SetInvitation(ctx context.Context, id uuid.UUID, invitationID string) error {
	return r.client.Admin.UpdateOneID(id).SetClerkInvitationID(invitationID).Exec(ctx)
}

func (r *entRepository) Join(ctx context.Context, id uuid.UUID, userID string, now time.Time) (bool, error) {
	n, err := r.client.Admin.Update().
		Where(entadmin.ID(id), entadmin.ClerkUserIDIsNil()).
		SetClerkUserID(userID).
		SetJoinedAt(now).
		Save(ctx)
	return n > 0, err
}

func (r *entRepository) Remove(ctx context.Context, id uuid.UUID) (*Record, error) {
	// Serializable, so two admins removing each other can't both succeed.
	tx, err := r.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, err
	}
	// After a commit this does nothing.
	defer func() { _ = tx.Rollback() }()

	row, err := tx.Admin.Get(ctx, id)
	if ent.IsNotFound(err) {
		return nil, ErrAdminNotFound
	}
	if err != nil {
		return nil, err
	}
	if row.ClerkUserID != nil {
		othersJoined, err := tx.Admin.Query().
			Where(entadmin.IDNEQ(id), entadmin.ClerkUserIDNotNil()).
			Exist(ctx)
		if err != nil {
			return nil, err
		}
		if !othersJoined {
			return nil, ErrLastAdmin
		}
	}
	if err := tx.Admin.DeleteOneID(id).Exec(ctx); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return toRecord(row), nil
}

func (r *entRepository) MonitorCounts(ctx context.Context, userIDs []string) (map[string]int, error) {
	var rows []struct {
		OwnerID string `json:"owner_id"`
		Count   int    `json:"count"`
	}
	err := r.client.Device.Query().
		Where(entdevice.OwnerIDIn(userIDs...)).
		GroupBy(entdevice.FieldOwnerID).
		Aggregate(ent.Count()).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int, len(rows))
	for _, row := range rows {
		counts[row.OwnerID] = row.Count
	}
	return counts, nil
}

func (r *entRepository) ListDevices(ctx context.Context, query string, public *bool, limit, offset int) ([]Device, int64, error) {
	q := r.client.Device.Query()
	if query != "" {
		q.Where(entdevice.Or(entdevice.NameContainsFold(query), entdevice.DeviceIDContainsFold(query)))
	}
	if public != nil {
		q.Where(entdevice.IsPublic(*public))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	// The id breaks ties, so pages never repeat or skip a device.
	rows, err := q.
		Order(entdevice.ByCreatedAt(entsql.OrderDesc()), entdevice.ByID()).
		Limit(limit).
		Offset(offset).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	out := make([]Device, 0, len(rows))
	for _, row := range rows {
		d := Device{
			ID:              row.ID,
			DeviceID:        row.DeviceID,
			Name:            row.Name,
			IsOutdoor:       row.IsOutdoor,
			IsPublic:        row.IsPublic,
			FirmwareVersion: row.FirmwareVersion,
			CreatedAt:       row.CreatedAt,
		}
		if row.OwnerID != nil {
			d.Owner = &DeviceOwner{ID: *row.OwnerID}
		}
		out = append(out, d)
	}
	return out, int64(total), nil
}

func toRecord(row *ent.Admin) *Record {
	return &Record{
		Admin: Admin{
			ID:        row.ID,
			Email:     row.Email,
			UserID:    row.ClerkUserID,
			InvitedBy: row.InvitedBy,
			JoinedAt:  row.JoinedAt,
			CreatedAt: row.CreatedAt,
		},
		InvitationID: row.ClerkInvitationID,
	}
}
