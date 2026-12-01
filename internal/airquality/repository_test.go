package airquality

import (
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"

	entreading "go-aiq-backend/internal/platform/ent/devicereading"
)

// The map query once compared each reading with itself, so the API sent
// every reading ever stored instead of the newest per device.
func TestNewestReadingPerDeviceComparesAgainstOtherRows(t *testing.T) {
	latest := entsql.Dialect(dialect.Postgres).
		Select("*").
		From(entsql.Table(entreading.Table))
	newestReadingPerDevice(latest)
	query, _ := latest.Query()

	for _, want := range []string{
		`FROM "device_readings" AS "newer"`,
		`"newer"."device_id" = "device_readings"."device_id"`,
		`"newer"."created_at" > "device_readings"."created_at"`,
		`"newer"."id" > "device_readings"."id"`,
	} {
		if !strings.Contains(query, want) {
			t.Errorf("query is missing %s\n%s", want, query)
		}
	}
	if strings.Contains(query, `"device_readings"."created_at" > "device_readings"."created_at"`) {
		t.Errorf("the subquery compares a reading with itself\n%s", query)
	}
}
