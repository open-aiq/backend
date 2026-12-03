package internal_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// databasePackages are the packages that reach the database. In a domain
// package (internal/<domain>/), only repository*.go files may import them.
var databasePackages = []string{
	"go-aiq-backend/internal/platform/ent",
	"go-aiq-backend/internal/platform/database",
	"entgo.io/ent",
	"database/sql",
}

// knownServiceImports lists the domain files that import Ent outside a
// repository today. Each one is debt, not a rule: the repositories return
// Ent entities, so these services convert them or use Ent's enums. The list
// may only shrink; the test fails when an entry no longer needs to be here.
var knownServiceImports = map[string]string{
	"device/service.go":    "converts *ent.Device to the API model; SummarizeOta takes []*ent.Device",
	"devicelog/service.go": "converts *ent.DeviceLog and uses the generated devicelog.Level enum",
	"firmware/service.go":  "uses the generated otajob.Status enum and *ent entities from its repository",
}

// TestDomainsReachTheDatabaseOnlyThroughRepositories checks imports only:
// every non-test .go file in a domain package, other than repository*.go
// and the files in knownServiceImports, must not import a database package.
// internal/platform/owner is allowed; domains use it for ErrDeviceNotFound.
func TestDomainsReachTheDatabaseOnlyThroughRepositories(t *testing.T) {
	files := domainFiles(t)
	stillImporting := map[string]bool{}
	for _, path := range files {
		if strings.HasPrefix(filepath.Base(path), "repository") {
			continue
		}
		for _, imported := range databaseImports(t, path) {
			if _, known := knownServiceImports[path]; known {
				stillImporting[path] = true
				continue
			}
			t.Errorf("%s imports %s; only repository*.go files may reach the database", path, imported)
		}
	}
	for path := range knownServiceImports {
		if !stillImporting[path] {
			t.Errorf("%s no longer imports a database package; remove it from knownServiceImports", path)
		}
	}
}

// TestHandlersDontReachRepositories catches the route around the import
// check: a handler shares its package with the service and repository, so it
// could select h.service.repo or a client field without importing anything.
func TestHandlersDontReachRepositories(t *testing.T) {
	forbidden := map[string]bool{"repo": true, "repository": true, "client": true, "db": true}
	for _, path := range domainFiles(t) {
		if !strings.HasPrefix(filepath.Base(path), "handler") {
			continue
		}
		file := parse(t, path, 0)
		ast.Inspect(file, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && forbidden[sel.Sel.Name] {
				t.Errorf("%s selects .%s; handlers go through their service", path, sel.Sel.Name)
			}
			return true
		})
	}
}

// domainFiles returns every non-test .go file in internal/<domain>/, sorted,
// skipping internal/platform.
func domainFiles(t *testing.T) []string {
	t.Helper()
	all, err := filepath.Glob("*/*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, path := range all {
		if strings.HasPrefix(path, "platform/") || strings.HasSuffix(path, "_test.go") {
			continue
		}
		files = append(files, path)
	}
	if len(files) == 0 {
		t.Fatal("no domain files found under internal/; did the layout change?")
	}
	sort.Strings(files)
	return files
}

func databaseImports(t *testing.T, path string) []string {
	t.Helper()
	var found []string
	for _, spec := range parse(t, path, parser.ImportsOnly).Imports {
		imported, _ := strconv.Unquote(spec.Path.Value)
		for _, pkg := range databasePackages {
			if imported == pkg || strings.HasPrefix(imported, pkg+"/") {
				found = append(found, imported)
			}
		}
	}
	return found
}

func parse(t *testing.T, path string, mode parser.Mode) *ast.File {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, mode)
	if err != nil {
		t.Fatal(err)
	}
	return file
}
