package architect

import (
	"fmt"
	"html"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

func publishReport(paths auditPaths) error {
	draft, err := auditFile(paths.Root, filepath.Join(paths.AuditDir, "report-draft.md"))
	if err != nil {
		return err
	}
	data, err := checkedReport(paths, draft)
	if err != nil {
		return err
	}
	return writeFile(paths.Report, data, true, 0755, 0644)
}

func checkedReport(paths auditPaths, file string) ([]byte, error) {
	content, err := readUTF8(file)
	if err != nil {
		return nil, err
	}
	data := []byte(content)
	var files []string
	err = checkReportMarkdown(data, func(path string) bool {
		// Interpret links at the published location, including on the first
		// publication when its parent directories do not yet exist.
		target := filepath.Join(filepath.Dir(paths.Report), path)
		relative, err := filepath.Rel(paths.Root, target)
		if err != nil || !filepath.IsLocal(relative) || within(target, filepath.Dir(paths.Report)) {
			return false
		}
		actual, err := filepath.EvalSymlinks(target)
		if err != nil || actual != target || !isFile(actual) {
			return false
		}
		files = append(files, relative)
		return true
	})
	if err != nil || len(files) == 0 {
		return data, err
	}
	// A local note can be inside the checkout but absent from every other
	// working copy. Check all targets together with literal Git pathspecs.
	policy, err := loadPolicy("")
	if err != nil {
		return nil, err
	}
	timeout := time.Duration(numeric(object(policy["runtime"])["command_timeout_seconds"]) * float64(time.Second))
	tools := collectionTools{root: paths.Root, timeout: timeout}
	git, err := tools.git()
	if err != nil {
		return nil, fmt.Errorf("cannot verify project links with Git, use module names or anchors: %w", err)
	}
	args := append([]string{"--literal-pathspecs", "ls-files", "--error-unmatch", "--"}, files...)
	if _, err := tools.run(git.Path, args...); err != nil {
		return nil, fmt.Errorf("could not verify all linked files in the Git index, use tracked files or report anchors: %w", err)
	}
	return data, nil
}

// Markdown parsers skip link-looking text in code and unused definitions.
// Also check the prose itself for machine paths and private audit references.
var privateReference = regexp.MustCompile(
	`(?i)\bfile:/|\$\{?HOME\}?|~[\w.-]*/|(?:^|[\s\x60"'«(=<>\[])/[^/\s]|` +
		`(?:^|[^\w.-])(?:\.sdd|\.codex|\.agents|\.claude|\.git|assignments|raw|selections|metrics|logs)/|` +
		`\b(?:collection(?:-input)?\.json|state\.json|status(?:-indicators)?\.(?:json|md)|report-draft\.md|collection-plan\.md|[\w-]+\.jsonl)\b`,
)

func checkReportMarkdown(data []byte, projectTarget func(string) bool) error {
	content := strings.TrimSpace(string(data))
	if content == "" {
		return fmt.Errorf("empty report")
	}
	plain := html.UnescapeString(content)
	if decoded, err := url.PathUnescape(plain); err == nil {
		plain = decoded
	}
	if privateReference.MatchString(plain) {
		return fmt.Errorf("remove personal paths and audit file references from the report")
	}
	check := func(raw []byte) error {
		link, err := url.Parse(html.UnescapeString(string(raw)))
		if err != nil || link.Scheme != "" || link.Host != "" || link.User != nil || link.RawQuery != "" ||
			strings.HasPrefix(link.Path, "/") || strings.ContainsAny(link.Path, "\\%") || privateReference.MatchString(link.Path) || privateReference.MatchString(link.Fragment) ||
			(link.Path == "" && link.Fragment == "") || (link.Path != "" && !projectTarget(link.Path)) {
			return fmt.Errorf("use a report anchor or a relative link to a shared project file")
		}
		return nil
	}
	ctx := parser.NewContext()
	doc := goldmark.DefaultParser().Parse(text.NewReader(data), parser.WithContext(ctx))
	for _, ref := range ctx.References() {
		if err := check(ref.Destination()); err != nil {
			return err
		}
	}
	return ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch n := node.(type) {
			case *ast.Link:
				return ast.WalkContinue, check(n.Destination)
			case *ast.Image:
				return ast.WalkContinue, check(n.Destination)
			case *ast.AutoLink:
				return ast.WalkContinue, check(n.URL(data))
			case *ast.RawHTML, *ast.HTMLBlock:
				return ast.WalkStop, fmt.Errorf("use Markdown without embedded HTML in the report")
			}
		}
		return ast.WalkContinue, nil
	})
}
