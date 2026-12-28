package spec

import (
	"bytes"
	"fmt"
	"html"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"go.yaml.in/yaml/v3"
)

// A specification can link up to the project root. A standalone example
// opened from the file picker has only its own directory as the root.
type projectFS string

func projectFiles(root string) (fs.FS, string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, "", err
	}
	base, change := abs, "."
	parent := filepath.Dir(abs)
	if filepath.Base(parent) == "changes" && filepath.Base(filepath.Dir(parent)) == "sdd" {
		base = filepath.Dir(filepath.Dir(parent))
		change = path.Join("sdd/changes", filepath.Base(abs))
	}
	base, err = filepath.EvalSymlinks(base)
	return projectFS(base), change, err
}

func (root projectFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, fs.ErrInvalid
	}
	file, err := filepath.EvalSymlinks(filepath.Join(string(root), name))
	if err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(string(root), file)
	if err != nil || !filepath.IsLocal(rel) {
		return nil, fmt.Errorf("link leaves the project")
	}
	info, err := os.Stat(file)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return nil, fmt.Errorf("expected a regular file or directory")
	}
	return os.Open(file)
}

type markdownLink struct {
	file string
	line int
	raw  string
}

func (l markdownLink) diagnostic(reason string) string {
	return fmt.Sprintf("%s:%d: %q: %s", l.file, l.line, l.raw, reason)
}

// The structural check has already validated the trace. Keep locations
// for explicit links, leaving free-form citations such as "writer.go:Export"
// to the author. Code examples and quoted traces are never instructions.
var sourceLink = regexp.MustCompile(`(?i)^(https?://|\.\.?/)\S+$`)

func traceLinks(file string, block *ast.FencedCodeBlock, source []byte) []markdownLink {
	if file != "spec.md" && file != "design.md" && file != "tasks.md" {
		return nil
	}
	if block.Parent().Kind() != ast.KindDocument || !traceBlock(block, source) {
		return nil
	}
	var trace struct{ Sources []yaml.Node }
	if err := yaml.Unmarshal(block.Lines().Value(source), &trace); err != nil {
		return nil
	}
	var links []markdownLink
	for _, src := range trace.Sources {
		if sourceLink.MatchString(src.Value) {
			line := bytes.Count(source[:block.Info.Segment.Start], []byte{'\n'}) + 1 + src.Line
			links = append(links, markdownLink{file, line, src.Value})
		}
	}
	return links
}

// Goldmark resolves inline and reference-style destinations and skips code
// examples. Report the location of the use, including in multiline paragraphs.
func markdownLinks(file string, source []byte) []markdownLink {
	doc := goldmark.DefaultParser().Parse(text.NewReader(source))
	var links []markdownLink
	var offset int
	ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		var raw []byte
		switch n := node.(type) {
		case *ast.Link:
			raw = n.Destination
		case *ast.Image:
			raw = n.Destination
		case *ast.FencedCodeBlock:
			links = append(links, traceLinks(file, n, source)...)
			return ast.WalkSkipChildren, nil
		case *ast.AutoLink:
			if n.AutoLinkType == ast.AutoLinkEmail {
				return ast.WalkContinue, nil
			}
			raw = n.URL(source)
		case *ast.Text:
			offset = n.Segment.Stop
			return ast.WalkContinue, nil
		default:
			if node.Type() == ast.TypeBlock && node.Lines().Len() > 0 {
				offset = node.Lines().At(0).Start
			}
			return ast.WalkContinue, nil
		}
		// Use the label's source segment where possible. A preceding
		// reference-style link may have a second pair of brackets.
		delimiter := "["
		if auto, ok := node.(*ast.AutoLink); ok {
			delimiter = "<" + string(auto.Label(source)) + ">"
		}
		if start := bytes.Index(source[offset:], []byte(delimiter)); start >= 0 {
			offset += start
		}
		for child := node.FirstChild(); child != nil; child = child.FirstChild() {
			if label, ok := child.(*ast.Text); ok {
				offset = label.Segment.Start
				break
			}
		}
		dest := markdownDestination(raw)
		links = append(links, markdownLink{file, bytes.Count(source[:offset], []byte{'\n'}) + 1, dest})
		offset = min(offset+1, len(source))
		return ast.WalkContinue, nil
	})
	return links
}

func markdownDestination(raw []byte) string {
	return html.UnescapeString(string(util.UnescapePunctuations(raw)))
}

func isMarkdown(file string) bool {
	switch strings.ToLower(path.Ext(file)) {
	case ".md", ".markdown":
		return true
	}
	return false
}

func parseLink(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || raw == "" || u.User != nil || strings.ContainsAny(u.Path, "\\\x00\r\n") {
		return nil, fmt.Errorf("invalid link")
	}
	switch u.Scheme {
	case "http", "https":
		if u.Hostname() == "" {
			return nil, fmt.Errorf("missing host")
		}
	case "":
		if u.Host != "" || strings.HasPrefix(u.Path, "/") || u.RawQuery != "" || (u.Path == "" && u.Fragment == "") {
			return nil, fmt.Errorf("expected a relative project path or an anchor")
		}
	default:
		return nil, fmt.Errorf("unsupported link scheme %q", u.Scheme)
	}
	return u, nil
}

func localTarget(file string, u *url.URL) (string, error) {
	if u.Scheme != "" {
		return "", fmt.Errorf("expected a relative project link")
	}
	if u.Path != "" {
		file = path.Join(path.Dir(file), u.Path)
	}
	if !fs.ValidPath(file) {
		return "", fmt.Errorf("link leaves the project")
	}
	return file, nil
}

var lineAnchor = regexp.MustCompile("^L([0-9]+)(?:-L?([0-9]+))?$")

func lineCount(data []byte) int {
	last := bytes.Count(data, []byte{'\n'})
	if len(data) > 0 && data[len(data)-1] != '\n' {
		last++
	}
	return last
}

func lineRange(anchor string, last int) (int, int, error) {
	m := lineAnchor.FindStringSubmatch(anchor)
	if m == nil {
		return 0, 0, fmt.Errorf("invalid line reference #%s", anchor)
	}
	first, err := strconv.Atoi(m[1])
	end := first
	if err == nil && m[2] != "" {
		end, err = strconv.Atoi(m[2])
	}
	if err != nil || first < 1 || end < first || end > last {
		return 0, 0, fmt.Errorf("invalid line range #%s (%d lines)", anchor, last)
	}
	return first, end, nil
}

// Use the same line and heading selection for checking and for a click in Herdr.
// Bounds are one-based and inclusive. A heading selects its whole section.
func selection(file string, data []byte, anchor string) (int, int, error) {
	last := lineCount(data)
	if anchor == "" {
		return 1, last, nil
	}
	if lineAnchor.MatchString(anchor) {
		return lineRange(anchor, last)
	}
	if isMarkdown(file) {
		doc := goldmark.DefaultParser().Parse(text.NewReader(data))
		seen := map[string]bool{}
		first, level := 0, 0
		for node := doc.FirstChild(); node != nil; node = node.NextSibling() {
			h, ok := node.(*ast.Heading)
			if !ok || h.Lines().Len() == 0 {
				continue
			}
			line := bytes.Count(data[:h.Lines().At(0).Start], []byte{'\n'}) + 1
			if first > 0 {
				if h.Level <= level {
					return first, line - 1, nil
				}
				continue
			}
			title := string(h.Lines().Value(data))
			key := registerHeading(seen, title)
			id, _, named := strings.Cut(title, ". ")
			if strings.EqualFold(key, anchor) || (named && elementID.MatchString(id) && strings.EqualFold(id, anchor)) {
				first, level = line, h.Level
			}
		}
		if first > 0 {
			return first, last, nil
		}
	}
	return 0, 0, fmt.Errorf("missing section #%s", anchor)
}

func checkLinks(project fs.FS, change string, report *Report, probe webProbe) error {
	// Extra Markdown, e.g. research and review notes, is checked for links
	// without feeding its example requirements or tasks into the plan.
	var links []markdownLink
	err := fs.WalkDir(project, change, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !isMarkdown(file) || !entry.Type().IsRegular() {
			return nil
		}
		data, err := fs.ReadFile(project, file)
		if err != nil {
			return err
		}
		name := strings.TrimPrefix(file, change+"/")
		links = append(links, markdownLinks(name, data)...)
		return nil
	})
	if err != nil {
		return err
	}

	last, _ := strconv.Atoi(strings.TrimPrefix(report.LastEvent, "J-"))

	var problems []string
	var urls []webTarget
	remote := map[webTarget][]markdownLink{}
	for _, link := range links {
		u, err := parseLink(link.raw)
		if err != nil {
			problems = append(problems, link.diagnostic(err.Error()))
			continue
		}
		if u.Scheme != "" {
			if probe == nil {
				continue
			}
			key := webDestination(u)
			if remote[key] == nil {
				urls = append(urls, key)
			}
			remote[key] = append(remote[key], link)
			continue
		}
		file, err := localTarget(path.Join(change, link.file), u)
		if err != nil {
			problems = append(problems, link.diagnostic(err.Error()))
			continue
		}
		owner := report.targets[u.Fragment]
		if (u.Path == "" && u.Fragment == "state") || (owner != "" && (u.Path == "" || file == path.Join(change, owner))) {
			continue
		}
		if (u.Path == "" || file == path.Join(change, report.journalFile)) && eventID.MatchString(u.Fragment) {
			n, err := strconv.Atoi(u.Fragment[2:])
			if err != nil || n > last {
				problems = append(problems, link.diagnostic("missing journal event"))
			}
			continue
		}
		if err := checkFile(project, file, u.Fragment); err != nil {
			problems = append(problems, link.diagnostic(err.Error()))
		}
	}

	var results map[webTarget]webResult
	if len(urls) > 0 {
		results = probe(urls)
	}
	for _, key := range urls {
		for _, link := range remote[key] {
			result := results[key]
			if result.err == nil {
				u, _ := parseLink(link.raw)
				switch {
				case u.Fragment == "":
				case key.raw == "":
					result.err = fmt.Errorf("page available, verify fragment #%s separately", u.Fragment)
				case lineAnchor.MatchString(u.Fragment):
					_, _, result.err = lineRange(u.Fragment, result.lines)
					result.broken = result.err != nil
				case !result.headings[strings.ToLower(u.Fragment)]:
					result.err = fmt.Errorf("missing Markdown heading #%s", u.Fragment)
					result.broken = true
				}
			}
			if result.err != nil {
				message := link.diagnostic(result.err.Error())
				if result.broken {
					problems = append(problems, message)
				} else {
					report.LinkWarnings = append(report.LinkWarnings, message)
				}
			}
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("invalid links:\n%s", strings.Join(problems, "\n"))
	}
	return nil
}

func checkFile(project fs.FS, file, fragment string) error {
	if fragment != "" {
		_, err := selectText(project, file, fragment)
		return err
	}
	info, err := fs.Stat(project, file)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("expected a regular file")
	}
	return nil
}

// LinkPreview is returned only for a user-initiated project-file click.
// Ordinary refreshes never follow links or fetch arbitrary file contents.
type LinkPreview struct {
	Path  string `json:"path"`
	First int    `json:"first"`
	Last  int    `json:"last"`
	Text  string `json:"text"`
}

func Preview(file, raw string) (*LinkPreview, error) {
	if err := regularFile(file); err != nil {
		return nil, err
	}
	project, change, err := projectFiles(filepath.Dir(file))
	if err != nil {
		return nil, err
	}
	return preview(project, path.Join(change, "spec.md"), raw)
}

func preview(project fs.FS, origin, raw string) (*LinkPreview, error) {
	u, err := parseLink(raw)
	if err != nil {
		return nil, err
	}
	file, err := localTarget(origin, u)
	if err != nil {
		return nil, err
	}
	return selectText(project, file, u.Fragment)
}

const maxSourceBytes = 4 << 20

func selectText(project fs.FS, file, fragment string) (*LinkPreview, error) {
	info, err := fs.Stat(project, file)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxSourceBytes {
		return nil, fmt.Errorf("expected a regular text file up to 4 MiB")
	}
	data, err := fs.ReadFile(project, file)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return nil, fmt.Errorf("expected UTF-8 text")
	}
	first, last, err := selection(file, data, fragment)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\n")
	return &LinkPreview{file, first, last, strings.Join(lines[first-1:last], "\n")}, nil
}
