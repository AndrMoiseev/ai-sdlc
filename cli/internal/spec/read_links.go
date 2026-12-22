package spec

import (
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// Resolve only after all documents and the journal have been read. In a
// draft, a future task or a deleted criterion is still ordinary inline code.
func (s *Spec) linkReferences(refs map[string][]parser.Reference) {
	targets := make(map[string]bool)
	for _, section := range s.Sections {
		if section.ID != "" {
			targets[section.ID] = true
		}
		for _, part := range section.Parts {
			if part.Acceptance != "" {
				targets[part.Acceptance] = true
			}
		}
	}
	exists := func(id string) bool {
		if eventID.MatchString(id) {
			n, err := strconv.Atoi(id[2:])
			return err == nil && n <= s.EventCount
		}
		return targets[id]
	}
	for i := range s.Sections {
		section := &s.Sections[i]
		section.Summary = displayMarkdown(section.Summary, refs[section.File], exists)
		for j := range section.Parts {
			part := &section.Parts[j]
			resolve := exists
			if part.Example != "" {
				resolve = nil
			}
			part.Markdown = displayMarkdown(part.Markdown, refs[section.File], resolve)
		}
	}
}

// Goldmark exposes the destination but not the closing bracket of a link.
// Record the parser's offsets so nested formatting, escaped brackets and
// identical text in code samples are never rewritten by a text search.
type positionedLink struct{ parser.InlineParser }

func (p positionedLink) Parse(parent ast.Node, r text.Reader, ctx parser.Context) ast.Node {
	_, start := r.Position()
	node := p.InlineParser.Parse(parent, r, ctx)
	switch node.(type) {
	case *ast.Link, *ast.AutoLink:
		_, end := r.Position()
		node.SetAttributeString("span", text.NewSegment(start.Start, end.Start))
	}
	return node
}

func (p positionedLink) CloseBlock(parent ast.Node, r text.Reader, ctx parser.Context) {
	if closer, ok := p.InlineParser.(parser.CloseBlocker); ok {
		closer.CloseBlock(parent, r, ctx)
	}
}

var displayParser = func() parser.Parser {
	inline := parser.DefaultInlineParsers()
	for i, p := range inline {
		if p.Value == parser.NewLinkParser() || p.Value == parser.NewAutoLinkParser() {
			inline[i].Value = positionedLink{p.Value.(parser.InlineParser)}
		}
	}
	return parser.NewParser(parser.WithBlockParsers(parser.DefaultBlockParsers()...),
		parser.WithInlineParsers(inline...), parser.WithParagraphTransformers(parser.DefaultParagraphTransformers()...))
}()

func externalSource(raw string) string {
	u, err := parseLink(raw)
	if err != nil || u.Path == "" && u.Scheme == "" {
		return ""
	}
	if u.Scheme != "" {
		return u.Host
	}
	name := path.Clean(u.Path)
	if slices.Contains(documents, name) || name == journalPath && eventID.MatchString(u.Fragment) {
		return ""
	}
	return strings.TrimPrefix(name, "../../../")
}

func displayMarkdown(raw string, refs []parser.Reference, exists func(string) bool) string {
	if !strings.ContainsAny(raw, "`[<") {
		return raw
	}
	source := []byte(raw)
	ctx := parser.NewContext()
	for _, ref := range refs {
		ctx.AddReference(ref)
	}
	root := displayParser.Parse(text.NewReader(source), parser.WithContext(ctx))
	var out strings.Builder
	offset := 0
	replace := func(start, end int, value string) {
		out.Write(source[offset:start])
		out.WriteString(value)
		offset = end
	}
	ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := node.(type) {
		case *ast.Image:
			return ast.WalkSkipChildren, nil
		case *ast.Link:
			pos, _ := n.AttributeString("span")
			span := pos.(text.Segment)
			if name := externalSource(markdownDestination(n.Destination)); name != "" {
				// Use literal text for the source, even if a path includes Markdown.
				name = strings.NewReplacer("`", "%60", "|", "%7C").Replace(name)
				replace(span.Start, span.Start, " ↗ `"+name+"`")
			}
			// Each part renders independently. Its reference definition can
			// be in another section, so include the resolved destination.
			if !strings.HasPrefix(raw[span.Start:], "](") {
				dest := strings.NewReplacer("<", "%3C", ">", "%3E").Replace(string(n.Destination))
				replace(span.Start, span.Stop, "](<"+dest+">)")
			}
			return ast.WalkSkipChildren, nil
		case *ast.AutoLink:
			if n.AutoLinkType == ast.AutoLinkURL && externalSource(string(n.URL(source))) != "" {
				pos, _ := n.AttributeString("span")
				start := pos.(text.Segment).Start
				replace(start, start, "↗ ")
			}
		case *ast.CodeSpan:
			id := inlineReference(n, source)
			if exists == nil || !exists(id) {
				break
			}
			first, ok := n.FirstChild().(*ast.Text)
			if !ok {
				break
			}
			start, end := first.Segment.Start-1, first.Segment.Stop+1
			if start >= offset && end <= len(raw) && raw[start:end] == "`"+id+"`" {
				replace(start, end, "["+id+"](#"+id+")")
			}
		}
		return ast.WalkContinue, nil
	})
	if offset == 0 && out.Len() == 0 {
		return raw
	}
	out.Write(source[offset:])
	return out.String()
}
