// Command erdgen writes the database diagram's data, docs/erd.json, from the
// Ent schema. The docs site draws it at /reference/database/.
package main

import (
	"flag"
	"fmt"
	"os"

	"entgo.io/ent"
	"github.com/open-aiq/erdgen"

	"go-aiq-backend/internal/platform/ent/admin"
	"go-aiq-backend/internal/platform/ent/device"
	"go-aiq-backend/internal/platform/ent/devicelog"
	"go-aiq-backend/internal/platform/ent/devicereading"
	"go-aiq-backend/internal/platform/ent/firmwarerelease"
	"go-aiq-backend/internal/platform/ent/locationlog"
	"go-aiq-backend/internal/platform/ent/migrate"
	"go-aiq-backend/internal/platform/ent/otajob"
	"go-aiq-backend/internal/platform/ent/pushtoken"
	"go-aiq-backend/internal/platform/ent/schema"
)

// entities names the Ent schema behind each table. Generate fails on a table
// that's missing here, so add a line for each new schema.
var entities = map[string]ent.Interface{
	admin.Table:           schema.Admin{},
	device.Table:          schema.Device{},
	devicelog.Table:       schema.DeviceLog{},
	devicereading.Table:   schema.DeviceReading{},
	firmwarerelease.Table: schema.FirmwareRelease{},
	locationlog.Table:     schema.LocationLog{},
	otajob.Table:          schema.OtaJob{},
	pushtoken.Table:       schema.PushToken{},
}

func main() {
	output := flag.String("out", "docs/erd.json", "output path")
	flag.Parse()
	if err := write(*output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func write(path string) error {
	diagram, err := erdgen.Generate(migrate.Tables, entities)
	if err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := diagram.Encode(file); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
