package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/open-aiq/erdgen"

	"go-aiq-backend/internal/platform/ent/migrate"
)

func TestCommittedFileMatchesTheSchema(t *testing.T) {
	diagram, err := erdgen.Generate(migrate.Tables, entities)
	if err != nil {
		t.Fatal(err)
	}
	if len(diagram.Tables) != len(migrate.Tables) {
		t.Errorf("got %d tables, want %d", len(diagram.Tables), len(migrate.Tables))
	}
	for _, table := range diagram.Tables {
		if table.Description == "" {
			t.Errorf("%s has no description; add an entschema.Comment annotation to %s", table.ID, table.Entity)
		}
	}

	var want bytes.Buffer
	if err := diagram.Encode(&want); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../docs/erd.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want.Bytes()) {
		t.Error("docs/erd.json is out of date; run make erd:gen")
	}
}
