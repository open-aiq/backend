package devicelocation

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"go-aiq-backend/internal/platform/input"
	"go-aiq-backend/internal/platform/owner"
)

var now = time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC)

type repoStub struct {
	owned  bool
	stored []NewLocation
}

func (r *repoStub) Create(_ context.Context, _ uuid.UUID, l NewLocation) (*Location, error) {
	r.stored = append(r.stored, l)
	return &Location{Lat: l.Lat, Lon: l.Lon, Address: l.Address, Source: l.Source, TakenAt: l.TakenAt}, nil
}

func (r *repoStub) DeviceOwned(context.Context, string, uuid.UUID) (bool, error) {
	return r.owned, nil
}

func (r *repoStub) List(context.Context, uuid.UUID, int) ([]Location, error) {
	return []Location{{ID: 1}}, nil
}

func newService(repo *repoStub) *Service {
	s := NewService(repo)
	s.now = func() time.Time { return now }
	return s
}

func request(at time.Time, address string) LogRequest {
	lat, lon, ts := 0.0, 67.0, at.Unix()
	return LogRequest{Lat: &lat, Lon: &lon, Address: address, Ts: &ts}
}

func TestLogKeepsWhereWhenAndWhoSentIt(t *testing.T) {
	repo := &repoStub{owned: true}
	s := newService(repo)
	taken := now.Add(-time.Hour)
	if _, err := s.LogFromMonitor(context.Background(), uuid.New(), request(taken, "1 Example Street")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LogFromApp(context.Background(), "owner", uuid.New(), request(taken, "")); err != nil {
		t.Fatal(err)
	}
	monitor, app := repo.stored[0], repo.stored[1]
	if monitor.Source != SourceMonitor || !monitor.TakenAt.Equal(taken) || monitor.Address == nil || *monitor.Address != "1 Example Street" {
		t.Errorf("monitor entry = %+v", monitor)
	}
	if app.Source != SourceApp || app.Address != nil {
		t.Errorf("app entry = %+v, want source app and no address", app)
	}
}

func TestLogRejectsTheFutureButAllowsClockSkew(t *testing.T) {
	repo := &repoStub{}
	s := newService(repo)
	if _, err := s.LogFromMonitor(context.Background(), uuid.New(), request(now.Add(clockSkew), "")); err != nil {
		t.Errorf("a clock %s ahead was refused: %v", clockSkew, err)
	}
	_, err := s.LogFromMonitor(context.Background(), uuid.New(), request(now.Add(clockSkew+time.Second), ""))
	if !errors.Is(err, ErrFutureLocation) {
		t.Errorf("err = %v, want %v", err, ErrFutureLocation)
	}
	if len(repo.stored) != 1 {
		t.Errorf("stored %d entries, want 1", len(repo.stored))
	}
}

func TestOnlyTheOwnerCanReadOrSetLocations(t *testing.T) {
	repo := &repoStub{owned: false}
	s := newService(repo)
	if _, err := s.LogFromApp(context.Background(), "stranger", uuid.New(), request(now, "")); !errors.Is(err, owner.ErrDeviceNotFound) {
		t.Errorf("add: err = %v", err)
	}
	if _, err := s.List(context.Background(), "stranger", uuid.New()); !errors.Is(err, owner.ErrDeviceNotFound) {
		t.Errorf("list: err = %v", err)
	}
	if len(repo.stored) != 0 {
		t.Error("a stranger's location was stored")
	}
}

func TestLogRequestValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name, body string
		ok         bool
	}{
		{"zero coordinates", `{"lat":0,"lon":0,"ts":1793700000}`, true},
		{"longest address", `{"lat":1,"lon":1,"ts":1,"address":"` + strings.Repeat("ا", 200) + `"}`, true},
		{"address too long", `{"lat":1,"lon":1,"ts":1,"address":"` + strings.Repeat("a", 201) + `"}`, false},
		{"latitude out of range", `{"lat":90.1,"lon":1,"ts":1}`, false},
		{"longitude out of range", `{"lat":1,"lon":-180.1,"ts":1}`, false},
		{"no longitude", `{"lat":1,"ts":1}`, false},
		{"no time", `{"lat":1,"lon":1}`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			c.Request.Header.Set("Content-Type", "application/json")
			var req LogRequest
			if ok := input.BindJSON(c, &req); ok != tt.ok {
				t.Fatalf("accepted = %v, want %v: %s", ok, tt.ok, w.Body.String())
			}
		})
	}
}
