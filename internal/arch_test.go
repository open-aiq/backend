package internal_test

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// entPackage is the generated Ent client. Only repositories may use it.
const entPackage = "go-aiq-backend/internal/platform/ent"

// TestHandlersDontTouchTheDatabase keeps the request flow
// routes -> handler -> service -> repository: a domain's handler.go must not
// import the Ent client (or any of its subpackages).
func TestHandlersDontTouchTheDatabase(t *testing.T) {
	handlers, err := filepath.Glob("*/handler.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(handlers) == 0 {
		t.Fatal("no */handler.go files found; did the layout change?")
	}
	for _, path := range handlers {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			imported, _ := strconv.Unquote(spec.Path.Value)
			if imported == entPackage || strings.HasPrefix(imported, entPackage+"/") {
				t.Errorf("%s imports %s; go through the service and repository instead", path, imported)
			}
		}
	}
}
