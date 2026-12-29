package place

import "testing"

func TestListParses(t *testing.T) {
	list, err := parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) < 20000 {
		t.Fatalf("got %d places, want at least 20000", len(list))
	}
}

func TestParseRejectsBadLines(t *testing.T) {
	for _, tsv := range []string{"Sydney\tAU\t-33.8", "Sydney\tAU\tsouth\t151.2\t100\t1"} {
		if _, err := parse(tsv); err == nil {
			t.Errorf("parse(%q) gave no error", tsv)
		}
	}
}

func TestNearby(t *testing.T) {
	tests := []struct {
		name     string
		lat, lon float64
		city     string
		country  string
		ok       bool
	}{
		{"city centre", -33.8688, 151.2093, "Sydney", "AU", true},
		{"a suburb with its own entry counts as its city", -33.8178, 151.0035, "Sydney", "AU", true},
		{"same name, other country", 46.1351, -60.1831, "Sydney", "CA", true},
		{"Karachi", 24.8607, 67.0011, "Karachi", "PK", true},
		{"Lahore", 31.5204, 74.3587, "Lahore", "PK", true},
		{"Islamabad, beside a larger city", 33.7294, 73.0931, "Islamabad", "PK", true},
		{"Islamabad's E-11, between the two", 33.70, 72.98, "Islamabad", "PK", true},
		{"Rawalpindi, beside the capital", 33.5973, 73.0479, "Rawalpindi", "PK", true},
		{"too far from any city", -25.3444, 131.0369, "", "", false},
		{"open ocean", 0, 0, "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Nearby(tt.lat, tt.lon)
			if got.City != tt.city || got.Country != tt.country || ok != tt.ok {
				t.Fatalf("got %v %v, want %s %s %v", got, ok, tt.city, tt.country, tt.ok)
			}
		})
	}
}

func TestDistanceCrossesTheDateLine(t *testing.T) {
	if d := distanceKm(0, 179.95, 0, -179.95); d > 12 {
		t.Fatalf("got %.1f km, want about 11", d)
	}
}

func BenchmarkNearbyMiss(b *testing.B) {
	for b.Loop() {
		Nearby(-25.3444, 131.0369)
	}
}
