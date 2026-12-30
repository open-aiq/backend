package devicelocation

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"go-aiq-backend/internal/platform/owner"
)

const (
	// UploadsPerWindow locations are accepted per device per RateWindow. A
	// monitor sends each location once and retries at most every upload
	// interval, so this only stops a runaway one.
	UploadsPerWindow = 30
	RateWindow       = time.Hour
	// clockSkew is how far ahead a phone's clock may run. An entry from the
	// future would stay current and hide every later one.
	clockSkew = 5 * time.Minute
	// listLimit is how many entries List returns.
	listLimit = 50
)

// ErrFutureLocation is returned for a location taken in the future.
var ErrFutureLocation = errors.New("location taken in the future")

// Service handles location log business logic.
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService creates a new location log service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

// LogFromMonitor adds a location an authenticated monitor sent.
func (s *Service) LogFromMonitor(ctx context.Context, deviceID uuid.UUID, req LogRequest) (*Location, error) {
	return s.log(ctx, deviceID, SourceMonitor, req)
}

// LogFromApp adds a location the device's owner entered. It returns
// owner.ErrDeviceNotFound if ownerID has no device with that id.
func (s *Service) LogFromApp(ctx context.Context, ownerID string, deviceID uuid.UUID, req LogRequest) (*Location, error) {
	if err := s.checkOwner(ctx, ownerID, deviceID); err != nil {
		return nil, err
	}
	return s.log(ctx, deviceID, SourceApp, req)
}

// List returns the device's latest locations for its owner, newest taken
// first, so the first entry is the current one.
func (s *Service) List(ctx context.Context, ownerID string, deviceID uuid.UUID) ([]Location, error) {
	if err := s.checkOwner(ctx, ownerID, deviceID); err != nil {
		return nil, err
	}
	locations, err := s.repo.List(ctx, deviceID, listLimit)
	if err != nil {
		return nil, fmt.Errorf("list locations: %w", err)
	}
	return locations, nil
}

func (s *Service) checkOwner(ctx context.Context, ownerID string, deviceID uuid.UUID) error {
	owned, err := s.repo.DeviceOwned(ctx, ownerID, deviceID)
	if err != nil {
		return fmt.Errorf("check owner: %w", err)
	}
	if !owned {
		return owner.ErrDeviceNotFound
	}
	return nil
}

// log stores the entry. An entry older than the current one is kept but
// doesn't replace it, and a resent one returns what is already stored.
func (s *Service) log(ctx context.Context, deviceID uuid.UUID, source string, req LogRequest) (*Location, error) {
	takenAt := time.Unix(*req.Ts, 0).UTC()
	if takenAt.After(s.now().Add(clockSkew)) {
		return nil, ErrFutureLocation
	}
	entry := NewLocation{Lat: *req.Lat, Lon: *req.Lon, Source: source, TakenAt: takenAt}
	if req.Address != "" {
		entry.Address = &req.Address
	}
	location, err := s.repo.Create(ctx, deviceID, entry)
	if err != nil {
		return nil, fmt.Errorf("store location: %w", err)
	}
	return location, nil
}
