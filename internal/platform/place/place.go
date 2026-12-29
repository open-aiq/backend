// Package place names the city around a coordinate. It works offline from an
// embedded list, so no coordinates ever leave the server.
//
// The list is GeoNames' places with 15,000 people or more, licensed CC BY 4.0
// (https://www.geonames.org). Rebuild it with `make places:gen`.
package place

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// RadiusKm is how far from a city's centre a coordinate still counts as in it.
const RadiusKm = 30.0

// coreKm is the distance under which being closer stops mattering, so a small
// place can't win just because the coordinate is right on its centre.
const coreKm = 3.0

// distancePower is how strongly distance counts against size. Lower, and
// Rawalpindi takes Islamabad's western sectors; higher, and Parramatta stops
// counting as Sydney.
const distancePower = 2.7

const (
	earthRadiusKm = 6371.0
	kmPerDegree   = earthRadiusKm * math.Pi / 180
)

// Place is a city and its ISO 3166-1 alpha-2 country code.
type Place struct {
	City    string
	Country string

	geoNameID string
}

type entry struct {
	Place
	lat, lon   float64
	population float64
}

//go:embed places.tsv
var raw string

// places holds the parsed list.
var places = sync.OnceValue(func() []entry {
	list, err := parse(raw)
	if err != nil {
		panic(err) // the file is compiled in and TestListParses reads it
	}
	return list
})

// Nearby names the city a coordinate belongs to, among those within RadiusKm.
// Size counts for a place and distance against it
// (population / distance^distancePower), so a suburb goes to its city while two
// real cities side by side, such as Islamabad and Rawalpindi, each keep their
// own centre. Near their border it's a guess. ok is false when none is near.
func Nearby(lat, lon float64) (p Place, ok bool) {
	best := 0.0
	for _, e := range places() {
		// Latitude alone rules out nearly every place, cheaply.
		if math.Abs(e.lat-lat)*kmPerDegree > RadiusKm {
			continue
		}
		d := distanceKm(lat, lon, e.lat, e.lon)
		if d > RadiusKm {
			continue
		}
		if pull := e.population / math.Pow(math.Max(d, coreKm), distancePower); pull > best {
			best, p, ok = pull, e.Place, true
		}
	}
	return p, ok
}

// distanceKm is the great-circle (haversine) distance.
func distanceKm(lat1, lon1, lat2, lon2 float64) float64 {
	rad := func(deg float64) float64 { return deg * math.Pi / 180 }
	dLat, dLon := rad(lat2-lat1), rad(lon2-lon1)
	h := math.Pow(math.Sin(dLat/2), 2) +
		math.Cos(rad(lat1))*math.Cos(rad(lat2))*math.Pow(math.Sin(dLon/2), 2)
	return 2 * earthRadiusKm * math.Asin(math.Min(1, math.Sqrt(h)))
}

func parse(tsv string) ([]entry, error) {
	lines := strings.Split(strings.TrimSpace(tsv), "\n")
	list := make([]entry, 0, len(lines))
	for i, line := range lines {
		cols := strings.Split(line, "\t")
		if len(cols) != 6 {
			return nil, fmt.Errorf("places.tsv line %d: got %d columns, want 6", i+1, len(cols))
		}
		lat, latErr := strconv.ParseFloat(cols[2], 64)
		lon, lonErr := strconv.ParseFloat(cols[3], 64)
		people, peopleErr := strconv.ParseFloat(cols[4], 64)
		if latErr != nil || lonErr != nil || peopleErr != nil {
			return nil, fmt.Errorf("places.tsv line %d: bad number", i+1)
		}
		list = append(list, entry{Place{City: cols[0], Country: cols[1], geoNameID: cols[5]}, lat, lon, people})
	}
	return list, nil
}
