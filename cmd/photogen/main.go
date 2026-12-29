// Command photogen rebuilds internal/platform/place/photos.tsv: a freely
// licensed photo for each larger city in places.tsv, with its credit.
//
// Wikidata links a GeoNames id to a photo on Wikimedia Commons; Wikipedia's
// API gives that file's author and licence. Cities without a usable photo are
// left out, and clients draw a skyline for them.
package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"io"
	"log"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	sparqlURL = "https://query.wikidata.org/sparql"
	apiURL    = "https://en.wikipedia.org/w/api.php"
	userAgent = "city-photo-gen/1.0"

	minPeople   = 300_000
	thumbWidth  = 960 // one of Wikimedia's standard thumbnail sizes
	minWidth    = 600
	sparqlBatch = 500
	apiBatch    = 50              // the API's limit
	pause       = 2 * time.Second // between requests, to stay under Wikimedia's limit
	maxWait     = 60 * time.Second
)

// pick is a photo chosen by hand. focusY is the height to keep in view when
// the photo is cropped to a wide strip: 0 is the top, 100 the bottom.
type pick struct {
	file   string
	focusY int
}

const centre = 50

// picks win over Wikidata's photos, by GeoNames id.
var picks = map[string]pick{
	"1172451": {"Badshahi Mosque front picture.jpg", centre},  // Lahore
	"1174872": {"Qaid-e-Azam tomb, Marar-e-Qaid 18.jpg", 36},  // Karachi
	"1176615": {"Faisal Mosque, Islamabad, Pakistan.jpg", 84}, // Islamabad
}

type photo struct{ url, title, author, license, licenseURL string }

var client = &http.Client{Timeout: 60 * time.Second}

func main() {
	dir := flag.String("dir", "internal/platform/place", "folder with places.tsv")
	only := flag.String("only", "", "refresh one city, by GeoNames id, and keep the rest")
	flag.Parse()
	log.SetFlags(0)

	ids, err := cityIDs(path.Join(*dir, "places.tsv"))
	if err != nil {
		log.Fatal(err)
	}
	all := ids
	if *only != "" {
		if !slices.Contains(ids, *only) {
			log.Fatalf("%s isn't a city of %d people or more in places.tsv", *only, minPeople)
		}
		ids = []string{*only}
	}
	files := map[string][]string{} // GeoNames id → file names, best first
	log.Print("Asking Wikidata for photos")
	err = inBatches(ids, sparqlBatch, func(batch []string) error {
		found, err := wikidataFiles(batch)
		maps.Copy(files, found)
		return err
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, id := range ids {
		if pick, ok := picks[id]; ok {
			files[id] = append([]string{pick.file}, files[id]...)
		}
	}

	// Look up every city's first choice, then second choices only where the
	// first can't be used.
	photos := map[string]photo{}
	for choice := range 2 {
		unique := map[string]bool{}
		for _, names := range files {
			if len(names) > choice && (choice == 0 || photos[names[0]].url == "") {
				unique[names[choice]] = true
			}
		}
		log.Printf("Asking Wikipedia for credits, choice %d", choice+1)
		err = inBatches(slices.Sorted(maps.Keys(unique)), apiBatch, func(batch []string) error {
			found, err := photoInfo(batch)
			maps.Copy(photos, found)
			return err
		})
		if err != nil {
			log.Fatal(err)
		}
		time.Sleep(pause)
	}

	lines := map[string]string{} // GeoNames id → its row
	if *only != "" {
		raw, err := os.ReadFile(path.Join(*dir, "photos.tsv"))
		if err != nil {
			log.Fatal(err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			id, _, _ := strings.Cut(line, "\t")
			lines[id] = line
		}
	}
	for _, id := range ids {
		for _, name := range files[id] {
			if p, ok := photos[name]; ok {
				focusY := centre
				if pick, ok := picks[id]; ok && pick.file == name {
					focusY = pick.focusY
				}
				lines[id] = strings.Join([]string{id, p.url, p.title, p.author, p.license, p.licenseURL, strconv.Itoa(focusY)}, "\t")
				break
			}
		}
	}
	if len(lines) < len(all)/2 {
		log.Fatalf("found photos for only %d of %d cities; keeping the old file", len(lines), len(all))
	}
	var out strings.Builder
	for _, id := range all {
		if line, ok := lines[id]; ok {
			fmt.Fprintln(&out, line)
		}
	}
	if err := os.WriteFile(path.Join(*dir, "photos.tsv"), []byte(out.String()), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("Wrote photos for %d of %d cities", len(lines), len(all))
}

// cityIDs returns the GeoNames ids of the larger cities, in numeric order.
func cityIDs(file string) ([]string, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var ids []int
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		cols := strings.Split(line, "\t")
		if len(cols) != 6 {
			return nil, fmt.Errorf("%s: got %d columns, want 6", file, len(cols))
		}
		people, err := strconv.Atoi(cols[4])
		if err != nil {
			return nil, err
		}
		id, err := strconv.Atoi(cols[5])
		if err != nil {
			return nil, err
		}
		if people >= minPeople {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = strconv.Itoa(id)
	}
	return out, nil
}

// inBatches runs work over items a batch at a time, pausing in between.
func inBatches(items []string, size int, work func([]string) error) error {
	for start := 0; start < len(items); start += size {
		if start > 0 {
			time.Sleep(pause)
		}
		end := min(start+size, len(items))
		if err := work(items[start:end]); err != nil {
			return err
		}
		log.Printf("  %d of %d", end, len(items))
	}
	return nil
}

// post sends a form and returns the body, waiting and trying again when the
// server is busy. It waits as long as the server asks, up to maxWait.
func post(address, accept string, form url.Values) ([]byte, error) {
	var last error
	wait := time.Duration(0)
	for range 3 {
		time.Sleep(wait)
		wait = 10 * time.Second
		req, err := http.NewRequest(http.MethodPost, address, strings.NewReader(form.Encode()))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", accept)
		req.Header.Set("User-Agent", userAgent)
		res, err := client.Do(req)
		if err != nil {
			last = err
			continue
		}
		body, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err == nil && res.StatusCode == http.StatusOK {
			return body, nil
		}
		last = fmt.Errorf("%s answered %s (%v)", address, res.Status, err)
		if seconds, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil {
			wait = time.Duration(seconds) * time.Second
			if wait > maxWait {
				return nil, fmt.Errorf("%w; it asks to wait %s", last, wait)
			}
			log.Printf("  busy; waiting %s", wait)
		}
	}
	return nil, last
}

var collage = regexp.MustCompile(`(?i)montage|collage|\bmap\b|locator|\bflag\b|\blogo\b`)

// wikidataFiles returns each city's photo and, after it, its wide banner.
func wikidataFiles(ids []string) (map[string][]string, error) {
	query := `SELECT ?id (MIN(?p) AS ?photo) (MIN(?b) AS ?banner) WHERE {
		VALUES ?id { "` + strings.Join(ids, `" "`) + `" }
		?city wdt:P1566 ?id .
		OPTIONAL { ?city wdt:P18 ?p } OPTIONAL { ?city wdt:P948 ?b }
	} GROUP BY ?id`
	body, err := post(sparqlURL, "text/csv", url.Values{"query": {query}})
	if err != nil {
		return nil, err
	}
	rows, err := csv.NewReader(strings.NewReader(string(body))).ReadAll()
	if err != nil {
		return nil, err
	}
	found := map[string][]string{}
	for _, row := range rows[1:] {
		for _, link := range row[1:] {
			_, escaped, ok := strings.Cut(link, "Special:FilePath/")
			if !ok {
				continue
			}
			name, err := url.PathUnescape(escaped)
			if err != nil {
				return nil, err
			}
			ext := strings.ToLower(path.Ext(name))
			if (ext == ".jpg" || ext == ".jpeg" || ext == ".webp") && !collage.MatchString(name) {
				found[row[0]] = append(found[row[0]], name)
			}
		}
	}
	return found, nil
}

// photoInfo looks up files that have a licence and are large enough.
func photoInfo(names []string) (map[string]photo, error) {
	titles := make([]string, len(names))
	for i, name := range names {
		titles[i] = "File:" + name
	}
	body, err := post(apiURL, "application/json", url.Values{
		"action": {"query"}, "format": {"json"}, "formatversion": {"2"},
		"prop": {"imageinfo"}, "iiprop": {"url|size|extmetadata"},
		"iiurlwidth":            {strconv.Itoa(thumbWidth)},
		"iiextmetadatafilter":   {"Artist|LicenseShortName|LicenseUrl|NonFree"},
		"iiextmetadatalanguage": {"en"},
		"titles":                {strings.Join(titles, "|")},
	})
	if err != nil {
		return nil, err
	}
	var res struct {
		Query struct {
			Normalized []struct{ From, To string }
			Pages      []struct {
				Title     string
				ImageInfo []struct {
					Width       int
					ThumbURL    string
					ExtMetadata map[string]struct{ Value any }
				}
			}
		}
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, err
	}
	original := map[string]string{}
	for _, n := range res.Query.Normalized {
		original[n.To] = n.From
	}
	found := map[string]photo{}
	for _, page := range res.Query.Pages {
		if len(page.ImageInfo) == 0 {
			continue
		}
		info := page.ImageInfo[0]
		meta := func(key string) string {
			value, ok := info.ExtMetadata[key]
			if !ok {
				return ""
			}
			return plain(fmt.Sprint(value.Value))
		}
		license := meta("LicenseShortName")
		if license == "" || meta("NonFree") != "" || info.Width < minWidth ||
			!commonsImage.MatchString(info.ThumbURL) {
			continue
		}
		author := meta("Artist")
		if author == "" {
			author = "Unknown author"
		}
		licenseURL := meta("LicenseUrl")
		if strings.HasPrefix(licenseURL, "//") {
			licenseURL = "https:" + licenseURL
		}
		if !strings.HasPrefix(licenseURL, "http") {
			licenseURL = ""
		}
		title := page.Title
		if from, ok := original[title]; ok {
			title = from
		}
		address, _, _ := strings.Cut(info.ThumbURL, "?") // drop tracking
		found[strings.TrimPrefix(title, "File:")] = photo{
			url: address, title: strings.TrimPrefix(page.Title, "File:"),
			author: author, license: license, licenseURL: licenseURL,
		}
	}
	return found, nil
}

// commonsImage matches Wikimedia's two image servers, and only shared files.
var commonsImage = regexp.MustCompile(`^https://(upload|thumb)\.wikimedia\.org/wikipedia/commons/`)

var tags = regexp.MustCompile(`<[^>]*>`)

// plain turns the API's HTML into one short line of text.
func plain(s string) string {
	s = strings.Join(strings.Fields(html.UnescapeString(tags.ReplaceAllString(s, " "))), " ")
	if r := []rune(s); len(r) > 80 {
		s = strings.TrimSpace(string(r[:79])) + "…"
	}
	return s
}
