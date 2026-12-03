package backend_test

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// README.md is a stub that links to the docs site. Every Open AIQ repository
// checks the same shape, so it can't grow back into a second set of docs:
//
//	# <Title>
//
//	<optional: one image, or one "License: …" line, then a blank line>
//	- <Label>: https://docs.air-iq.net/<page>
//	- Contributing: https://docs.air-iq.net/contributing/
//
// The docs bullet may wrap once, onto a line indented two spaces that holds
// only the URL. LF line endings, one trailing newline, nothing else.
//
// The lines are matched against that grammar first; the file is then parsed
// as Markdown and must give exactly those blocks, so nothing can hide inside
// a line that looks right.
const (
	contributingLine = "- Contributing: https://docs.air-iq.net/contributing/"
	docsURL          = `https://docs\.air-iq\.net/\S*`
)

var (
	titleLine   = regexp.MustCompile(`^# [^#\s<>][^<>]*$`)
	imageLine   = regexp.MustCompile(`^!\[[^\]<>\n]{1,80}\]\([^\s()<>]+\)$`)
	licenceLine = regexp.MustCompile(`^License: [^<>\n]{1,200}$`)
	docsBullet  = regexp.MustCompile(`^- [^:<>\n]+: ` + docsURL + `$`)
	docsLabel   = regexp.MustCompile(`^- [^:<>\n]+:$`)
	docsWrapped = regexp.MustCompile(`^  ` + docsURL + `$`)
	errNoReadme = errors.New("README.md is missing")
	errEmpty    = errors.New("README.md is empty")
)

func TestReadme(t *testing.T) {
	for _, problem := range checkReadmeFile("README.md") {
		t.Error(problem)
	}
}

func checkReadmeFile(path string) []string {
	source, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return []string{errNoReadme.Error()}
	}
	if err != nil {
		return []string{err.Error()}
	}
	return checkReadme(source)
}

// TestReadmeRules shows what the check accepts and rejects. The cases follow
// README-SPEC's numbered failure list.
func TestReadmeRules(t *testing.T) {
	const (
		docs    = "- The API: https://docs.air-iq.net/quick-start/\n"
		contrib = contributingLine + "\n"
		bullets = docs + contrib
	)
	for _, c := range []struct {
		name   string
		readme string
		ok     bool
	}{
		// Accepted shapes.
		{"minimal", "# Backend\n\n" + bullets, true},
		{"wrapped docs bullet", "# Backend\n\n- The Go API that stores readings:\n  https://docs.air-iq.net/quick-start/\n" + contrib, true},
		{"image", "# Board\n\n![Board](renders/board.png)\n\n" + bullets, true},
		{"licence line", "# App\n\nLicense: FlutterBluePlus needs a paid licence for for-profit use.\n\n" + bullets, true},

		// 1. Missing or empty.
		{"empty", "", false},
		{"only newline", "\n", false},

		// 2. Front matter.
		{"yaml front matter", "---\ntitle: x\n---\n# Backend\n\n" + bullets, false},
		{"toml front matter", "+++\ntitle = 'x'\n+++\n# Backend\n\n" + bullets, false},

		// 3. HTML, including comments that would switch a linter off.
		{"html comment", "# Backend\n\n<!-- markdownlint-disable -->\n\n" + bullets, false},
		{"html block", "# Backend\n\n<details>Setup</details>\n\n" + bullets, false},
		{"html in title", "# Backend <b>API</b>\n\n" + bullets, false},
		{"html under bullet", "# Backend\n\n- The API: https://docs.air-iq.net/quick-start/\n  <details>x</details>\n" + contrib, false},
		{"trailing comment", "# Backend\n\n" + bullets + "<!-- -->\n", false},

		// 4. Headings.
		{"no title", bullets, false},
		{"h2 title", "## Backend\n\n" + bullets, false},
		{"setext title", "Backend\n=======\n\n" + bullets, false},
		{"second heading", "# Backend\n\n## Setup\n\n" + bullets, false},
		{"closing hashes", "# Backend #\n\n" + bullets, true},

		// 5. The optional line.
		{"prose line", "# Backend\n\nRun make init first.\n\n" + bullets, false},
		{"prose mentioning license", "# Backend\n\nSetup: run make init. License: MIT.\n\n" + bullets, false},
		{"two optional lines", "# Backend\n\nLicense: MIT\n![B](b.png)\n\n" + bullets, false},
		{"long alt text", "# Board\n\n![" + strings.Repeat("a", 81) + "](b.png)\n\n" + bullets, false},
		{"image with text", "# Board\n\n![B](b.png) and setup notes\n\n" + bullets, false},
		{"no blank after optional", "# Backend\n\nLicense: MIT\n" + bullets, false},

		// 6. Exactly two bullets.
		{"one bullet", "# Backend\n\n" + contrib, false},
		{"third bullet", "# Backend\n\n" + bullets + "- Run make help\n", false},
		{"ordered list", "# Backend\n\n1. The API: https://docs.air-iq.net/quick-start/\n2. Contributing: https://docs.air-iq.net/contributing/\n", false},
		{"star bullets", "# Backend\n\n* The API: https://docs.air-iq.net/quick-start/\n* Contributing: https://docs.air-iq.net/contributing/\n", false},
		{"nested list", "# Backend\n\n" + docs + "  - make init\n" + contrib, false},

		// 7. The docs bullet.
		{"no docs link", "# Backend\n\n- The API\n" + contrib, false},
		{"other site", "# Backend\n\n- The API: https://example.com/\n" + contrib, false},
		{"docs url inside another url", "# Backend\n\n- See: https://evil.example/?u=https://docs.air-iq.net/\n" + contrib, false},
		{"docs url mid-sentence", "# Backend\n\n- Read the old docs, not https://docs.air-iq.net/ at all\n" + contrib, false},
		{"markdown link", "# Backend\n\n- The API: [docs](https://docs.air-iq.net/quick-start/)\n" + contrib, false},
		{"prose on wrapped line", "# Backend\n\n- The Go API that stores\n  readings: https://docs.air-iq.net/quick-start/\n" + contrib, false},
		{"two wrapped lines", "# Backend\n\n- The API:\n  https://docs.air-iq.net/quick-start/\n  Run make init.\n" + contrib, false},
		{"lazy continuation", "# Backend\n\n" + docs + "Run make init then set DATABASE_URL.\n" + contrib, false},
		{"code under bullet", "# Backend\n\n" + docs + "\n      make init\n\n" + contrib, false},
		{"docs bullet is contributing", "# Backend\n\n- Docs: https://docs.air-iq.net/contributing/\n" + contrib, false},

		// 8. The contributing bullet.
		{"wrong contributing", "# Backend\n\n" + docs + "- Contributing: see CONTRIBUTING.md\n", false},
		{"contributing without slash", "# Backend\n\n" + docs + "- Contributing: https://docs.air-iq.net/contributing\n", false},
		{"bullets swapped", "# Backend\n\n" + contrib + docs, false},

		// 9. Line endings and other blocks.
		{"crlf", strings.ReplaceAll("# Backend\n\n"+bullets, "\n", "\r\n"), false},
		{"byte order mark", "\ufeff# Backend\n\n" + bullets, false},
		{"no trailing newline", "# Backend\n\n" + strings.TrimSuffix(bullets, "\n"), false},
		{"two trailing newlines", "# Backend\n\n" + bullets + "\n", false},
		{"trailing paragraph", "# Backend\n\n" + bullets + "\nMore text.\n", false},
		{"link reference", "# Backend\n\n" + bullets + "\n[docs]: https://docs.air-iq.net/\n", false},
		{"code block", "# Backend\n\n```\nmake help\n```\n\n" + bullets, false},
		{"table", "# Backend\n\n| a | b |\n| - | - |\n\n" + bullets, false},
		{"blockquote", "# Backend\n\n> Note\n\n" + bullets, false},

		// 10. Anything after the contributing bullet.
		{"heading after", "# Backend\n\n" + bullets + "\n## More\n", false},
		{"text right after", "# Backend\n\n" + bullets + "More.\n", false},
	} {
		problems := checkReadme([]byte(c.readme))
		if ok := len(problems) == 0; ok != c.ok {
			t.Errorf("%s: ok = %v, want %v %q", c.name, ok, c.ok, problems)
		}
	}
	if got := checkReadmeFile("testdata/no-such-readme.md"); len(got) != 1 || got[0] != errNoReadme.Error() {
		t.Errorf("missing file: got %q, want %q", got, errNoReadme)
	}
}

// checkReadme returns one message per problem; none means the stub is valid.
func checkReadme(source []byte) []string {
	if problems := checkLines(source); len(problems) != 0 {
		return problems
	}
	return checkBlocks(source)
}

// checkLines matches the raw text against the stub grammar.
func checkLines(source []byte) []string {
	fail := func(format string, args ...any) []string {
		return []string{"README.md: " + fmt.Sprintf(format, args...)}
	}
	switch {
	case len(bytes.TrimSpace(source)) == 0:
		return []string{errEmpty.Error()}
	case bytes.HasPrefix(source, []byte("\ufeff")):
		return fail("starts with a byte order mark; save it as plain UTF-8")
	case bytes.ContainsRune(source, '\r'):
		return fail("uses CRLF line endings; use LF")
	case !bytes.HasSuffix(source, []byte("\n")) || bytes.HasSuffix(source, []byte("\n\n")):
		return fail("must end with exactly one newline")
	case bytes.ContainsAny(source, "<>"):
		return fail("contains HTML or angle brackets; the stub is plain Markdown")
	}

	lines := strings.Split(strings.TrimSuffix(string(source), "\n"), "\n")
	next := 0
	take := func() (string, bool) {
		if next >= len(lines) {
			return "", false
		}
		next++
		return lines[next-1], true
	}

	if line, _ := take(); !titleLine.MatchString(line) {
		return fail("line 1 must be the only heading, written as \"# Title\" (got %q)", line)
	}
	if line, ok := take(); !ok || line != "" {
		return fail("line 2 must be blank")
	}

	line, _ := take()
	if imageLine.MatchString(line) || licenceLine.MatchString(line) {
		if blank, ok := take(); !ok || blank != "" {
			return fail("line %d must be blank after the image or License line", next)
		}
		line, _ = take()
	}

	var url string
	switch {
	case docsBullet.MatchString(line):
		url = line[strings.LastIndex(line, " ")+1:]
	case docsLabel.MatchString(line):
		wrapped, _ := take()
		if !docsWrapped.MatchString(wrapped) {
			return fail("line %d: a wrapped docs bullet continues with only the URL, indented two spaces (got %q)", next, wrapped)
		}
		url = strings.TrimSpace(wrapped)
	default:
		return fail("line %d must be the docs bullet, \"- <Label>: https://docs.air-iq.net/<page>\", or one image or License line before it (got %q)", next, line)
	}
	if strings.HasSuffix(contributingLine, " "+url) {
		return fail("line %d: the docs bullet links a page about this repository, not the Contributing page", next)
	}

	if line, _ := take(); line != contributingLine {
		return fail("line %d must be exactly %q (got %q)", next, contributingLine, line)
	}
	if next != len(lines) {
		return fail("line %d: nothing may follow the Contributing bullet", next+1)
	}
	return nil
}

// checkBlocks parses the Markdown and expects the blocks the grammar allows:
// a level 1 heading, an optional paragraph, then one bullet list of two items
// that each hold a single line of text and nothing nested.
func checkBlocks(source []byte) []string {
	doc := goldmark.New().Parser().Parse(text.NewReader(source))
	var blocks []ast.Node
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		blocks = append(blocks, n)
	}
	fail := func(msg string) []string { return []string{"README.md: " + msg} }

	if len(blocks) == 0 {
		return fail("parses to nothing")
	}
	if h, ok := blocks[0].(*ast.Heading); !ok || h.Level != 1 {
		return fail("must start with one level 1 heading")
	}
	rest := blocks[1:]
	if len(rest) == 2 {
		if _, ok := rest[0].(*ast.Paragraph); !ok {
			return fail("only one image or License line may sit between the title and the bullets")
		}
		rest = rest[1:]
	}
	if len(rest) != 1 {
		return fail("after the title only an optional line and one bullet list are allowed")
	}
	list, ok := rest[0].(*ast.List)
	if !ok || list.IsOrdered() || list.Marker != '-' || list.ChildCount() != 2 {
		return fail("must end with one \"-\" list of exactly two bullets")
	}
	for item := list.FirstChild(); item != nil; item = item.NextSibling() {
		if item.ChildCount() != 1 {
			return fail("each bullet holds one line of text and nothing nested")
		}
		if _, ok := item.FirstChild().(*ast.TextBlock); !ok {
			return fail("each bullet holds one line of text and nothing nested")
		}
	}
	return nil
}
