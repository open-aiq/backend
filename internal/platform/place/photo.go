package place

import (
	_ "embed"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

// Photo is a freely licensed picture of a city and the credit it needs.
type Photo struct {
	URL        string // on Wikimedia's image server
	SourceURL  string // the file's page on Wikimedia Commons
	Author     string
	License    string
	LicenseURL string // empty when the licence has no page, e.g. public domain
	FocusY     int    // height to keep in view when cropped, 0 top to 100 bottom
}

// photos.tsv is built by `make photos:gen` (cmd/photogen).
//
//go:embed photos.tsv
var rawPhotos string

var photos = sync.OnceValue(func() map[string]Photo {
	list, err := parsePhotos(rawPhotos)
	if err != nil {
		panic(err) // the file is compiled in and TestPhotosParse reads it
	}
	return list
})

// Photo returns the city's picture. ok is false when there's none.
func (p Place) Photo() (photo Photo, ok bool) {
	photo, ok = photos()[p.geoNameID]
	return photo, ok
}

func parsePhotos(tsv string) (map[string]Photo, error) {
	lines := strings.Split(strings.TrimSpace(tsv), "\n")
	list := make(map[string]Photo, len(lines))
	for i, line := range lines {
		cols := strings.Split(line, "\t")
		if len(cols) != 7 {
			return nil, fmt.Errorf("photos.tsv line %d: got %d columns, want 7", i+1, len(cols))
		}
		focusY, err := strconv.Atoi(cols[6])
		if err != nil || focusY < 0 || focusY > 100 {
			return nil, fmt.Errorf("photos.tsv line %d: bad focus %q", i+1, cols[6])
		}
		title := strings.ReplaceAll(cols[2], " ", "_")
		list[cols[0]] = Photo{
			URL:       cols[1],
			SourceURL: "https://commons.wikimedia.org/wiki/File:" + url.PathEscape(title),
			Author:    cols[3], License: cols[4], LicenseURL: cols[5],
			FocusY: focusY,
		}
	}
	return list, nil
}
