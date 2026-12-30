package devicelocation

import "time"

// LogRequest is one new location, from a monitor or its owner's app. The
// coordinates are pointers so 0 still passes `required`.
type LogRequest struct {
	Lat *float64 `json:"lat" validate:"required,gte=-90,lte=90" example:"24.8607"`
	Lon *float64 `json:"lon" validate:"required,gte=-180,lte=180" example:"67.0011"`
	// Address is left out when only the coordinates are known.
	Address string `json:"address" mod:"trim" validate:"max=200" example:"1 Example Street, Karachi, Pakistan"`
	// Ts is when the app took the location, in Unix seconds.
	Ts *int64 `json:"ts" validate:"required,gt=0" example:"1793700000"`
}

// Location is one entry of a device's location log, as its owner sees it.
type Location struct {
	ID      int64   `json:"id"`
	Lat     float64 `json:"lat" example:"24.8607"`
	Lon     float64 `json:"lon" example:"67.0011"`
	Address *string `json:"address" example:"1 Example Street, Karachi, Pakistan"`
	// Source is who sent the entry.
	Source string `json:"source" example:"app" enums:"monitor,app"`
	// TakenAt is when the app took the location. The newest one is current.
	TakenAt time.Time `json:"taken_at"`
	// CreatedAt is when the backend received the entry.
	CreatedAt time.Time `json:"created_at"`
}

// Response types for swagger documentation.

type LocationResponse struct {
	Data Location `json:"data"`
}

type ListResponse struct {
	Data []Location `json:"data"`
}
