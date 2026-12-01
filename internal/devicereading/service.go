package devicereading

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// Service handles device reading business logic.
type Service struct {
	repo Repository
}

// NewService creates a new device reading service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Ingest stores one reading uploaded by the device with the given internal id.
func (s *Service) Ingest(ctx context.Context, deviceID uuid.UUID, req *UploadRequest) (*UploadedReading, error) {
	reading := NewReading{
		DeviceID:            deviceID,
		PM10:                *req.PMSData.PM10,
		PM25:                *req.PMSData.PM25,
		PM100:               *req.PMSData.PM100,
		PMSProvider:         req.PMSData.Provider,
		AQI:                 *req.AQI,
		Temperature:         *req.TemperatureData.Temperature,
		Humidity:            *req.TemperatureData.Humidity,
		HeatIndex:           *req.TemperatureData.HeatIndex,
		TemperatureProvider: req.TemperatureData.Provider,
	}
	if req.Location != nil {
		reading.Lat, reading.Lon, reading.LocationProvider = req.Location.Lat, req.Location.Lon, req.Location.Provider
	}
	created, err := s.repo.Create(ctx, reading)
	if err != nil {
		return nil, fmt.Errorf("create reading: %w", err)
	}

	return &UploadedReading{
		ID:        created.ID,
		CreatedAt: created.CreatedAt,
	}, nil
}
