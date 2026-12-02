package backend_test

import (
	"os"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

// README.md is a stub that links to the docs site. Every Open AIQ repository
// checks the same shape, so it can't grow back into a second set of docs:
//
//	# <Title>
//
//	<optional: one image, or one licence line>
//
//	- <what this is>: https://docs.air-iq.net/<page>/
//	- Contributing: https://docs.air-iq.net/contributing/
//
// Anything else (more headings, paragraphs, code blocks, bullets) fails.
const (
	docsSite        = "https://docs.air-iq.net/"
	contributingURL = "https://docs.air-iq.net/contributing/"
)

func TestReadme(t *testing.T) {
	source, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range checkReadme(source) {
		t.Error(problem)
	}
}

// TestReadmeRules shows what the check accepts and rejects.
func TestReadmeRules(t *testing.T) {
	const bullets = "- The API: https://docs.air-iq.net/quick-start/\n- Contributing: https://docs.air-iq.net/contributing/\n"
	for _, c := range []struct {
		name   string
		readme string
		ok     bool
	}{
		{"minimal", "# Backend\n\n" + bullets, true},
		{"wrapped bullet", "# Backend\n\n- The API:\n  https://docs.air-iq.net/quick-start/\n- Contributing: https://docs.air-iq.net/contributing/\n", true},
		{"image", "# Board\n\n![Board](renders/board.png)\n\n" + bullets, true},
		{"licence line", "# App\n\nFlutterBluePlus needs a licence for for-profit use.\n\n" + bullets, true},
		{"no title", bullets, false},
		{"second heading", "# Backend\n\n## Setup\n\n" + bullets, false},
		{"extra paragraph", "# Backend\n\nRun make init first.\n\n" + bullets, false},
		{"code block", "# Backend\n\n```\nmake help\n```\n\n" + bullets, false},
		{"third bullet", "# Backend\n\n" + bullets + "- Run make help\n", false},
		{"no docs link", "# Backend\n\n- The API\n- Contributing: https://docs.air-iq.net/contributing/\n", false},
		{"other site", "# Backend\n\n- The API: https://example.com/\n- Contributing: https://docs.air-iq.net/contributing/\n", false},
		{"wrong contributing", "# Backend\n\n- The API: https://docs.air-iq.net/quick-start/\n- Contributing: see CONTRIBUTING.md\n", false},
		{"text after list", "# Backend\n\n" + bullets + "\nMore text.\n", false},
	} {
		problems := checkReadme([]byte(c.readme))
		if ok := len(problems) == 0; ok != c.ok {
			t.Errorf("%s: ok = %v, want %v (%v)", c.name, ok, c.ok, problems)
		}
	}
}

func checkReadme(source []byte) []string {
	md := goldmark.New(goldmark.WithExtensions(extension.Linkify))
	doc := md.Parser().Parse(text.NewReader(source))

	var blocks []ast.Node
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		blocks = append(blocks, n)
	}
	var problems []string
	fail := func(msg string) { problems = append(problems, "README.md: "+msg) }

	if len(blocks) == 0 {
		return []string{"README.md: empty"}
	}
	if h, ok := blocks[0].(*ast.Heading); !ok || h.Level != 1 {
		fail("must start with one # title")
	}
	rest := blocks[1:]
	if len(rest) == 2 {
		if !isImageOrLicence(rest[0], source) {
			fail("the line between the title and the bullets may only be one image or one licence line")
		}
		rest = rest[1:]
	}
	if len(rest) != 1 {
		fail("after the title, only an optional image/licence line and one bullet list are allowed")
		return problems
	}
	list, ok := rest[0].(*ast.List)
	if !ok || list.IsOrdered() || list.ChildCount() != 2 {
		fail("must end with exactly two bullets")
		return problems
	}
	first, second := list.FirstChild(), list.FirstChild().NextSibling()
	if !hasLink(first, source, func(url string) bool { return strings.HasPrefix(url, docsSite) && url != contributingURL }) {
		fail("the first bullet must link to a page on " + docsSite)
	}
	if got := plainText(second, source); got != "Contributing: "+contributingURL {
		fail("the second bullet must be exactly \"Contributing: " + contributingURL + "\", got \"" + got + "\"")
	}
	return problems
}

// isImageOrLicence reports whether n is a paragraph holding only an image,
// or a single line that mentions the licence.
func isImageOrLicence(n ast.Node, source []byte) bool {
	p, ok := n.(*ast.Paragraph)
	if !ok {
		return false
	}
	if p.ChildCount() == 1 {
		if _, ok := p.FirstChild().(*ast.Image); ok {
			return true
		}
	}
	line := strings.ToLower(plainText(p, source))
	return p.Lines().Len() == 1 && (strings.Contains(line, "licence") || strings.Contains(line, "license"))
}

// hasLink reports whether any link under n has a URL that matches.
func hasLink(n ast.Node, source []byte, match func(string) bool) bool {
	found := false
	_ = ast.Walk(n, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch link := node.(type) {
		case *ast.Link:
			found = found || match(string(link.Destination))
		case *ast.AutoLink:
			found = found || match(string(link.URL(source)))
		}
		return ast.WalkContinue, nil
	})
	return found
}

// plainText joins the source lines of every text block under n.
func plainText(n ast.Node, source []byte) string {
	var parts []string
	_ = ast.Walk(n, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || node.Type() != ast.TypeBlock {
			return ast.WalkContinue, nil
		}
		lines := node.Lines()
		for i := 0; i < lines.Len(); i++ {
			segment := lines.At(i)
			parts = append(parts, strings.TrimSpace(string(segment.Value(source))))
		}
		return ast.WalkContinue, nil
	})
	return strings.Join(parts, " ")
}
