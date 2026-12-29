package place

import (
	"strings"
	"testing"
)

func TestPhotosParse(t *testing.T) {
	list, err := parsePhotos(rawPhotos)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) < 1000 {
		t.Fatalf("got %d photos, want at least 1000", len(list))
	}
	for id, p := range list {
		if !strings.Contains(p.URL, ".wikimedia.org/wikipedia/commons/") || p.Author == "" || p.License == "" {
			t.Errorf("photo for %s has a bad address or no credit: %+v", id, p)
		}
		if p.LicenseURL != "" && !strings.HasPrefix(p.LicenseURL, "http") {
			t.Errorf("photo for %s has a bad licence link: %q", id, p.LicenseURL)
		}
	}
}

func TestPhotoOfACity(t *testing.T) {
	lahore, _ := Nearby(31.5204, 74.3587)
	if _, ok := lahore.Photo(); !ok {
		t.Fatal("Lahore has no photo")
	}
	if _, ok := (Place{}).Photo(); ok {
		t.Fatal("no place got a photo")
	}
}
