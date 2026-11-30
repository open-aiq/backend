// Package owner holds the device-ownership rules every domain shares.
package owner

import (
	"errors"

	"github.com/google/uuid"

	entdevice "go-aiq-backend/internal/platform/ent/device"
	"go-aiq-backend/internal/platform/ent/predicate"
)

// ErrDeviceNotFound is returned when a device doesn't exist or the caller
// doesn't own it. The two cases are deliberately the same, so device ids
// can't be probed.
var ErrDeviceNotFound = errors.New("device not found")

// Device matches the device with the given id when ownerID owns it.
func Device(ownerID string, id uuid.UUID) predicate.Device {
	return entdevice.And(entdevice.ID(id), entdevice.OwnerID(ownerID))
}
