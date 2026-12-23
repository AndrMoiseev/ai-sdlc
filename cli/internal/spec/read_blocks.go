package spec

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	ext "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// Herdr can color a text element but not a range of a Markdown view. Send
// visible text with its inline styles, keeping colors out of the document.
type readingBlock struct {
	Markdown string        `json:"markdown,omitempty"`
	Code     *codeBlock    `json:"code,omitempty"`
	Runs     []textRun     `json:"runs,omitempty"`
	Marker   string        `json:"marker,omitempty"`
	Rows     [][][]textRun `json:"rows,omitempty"`
}

type codeBlock struct {
	Language string `json:"language"`
	Text     string `json:"text"`
}

type textRun struct {
	Text   string `json:"text"`
	Strong bool   `json:"strong,omitempty"`
	Code   bool   `json:"code,omitempty"`
	Italic bool   `json:"italic,omitempty"`
	Strike bool   `json:"strike,omitempty"`
	Link   string `json:"link,omitempty"`
}

var readingParser = goldmark.New(goldmark.WithExtensions(extension.Table, extension.Strikethrough, extension.Linkify)).Parser()

// Parse the final Markdown, including resolved references and external link
// captions. Native Markdown retains unlabelled fences, quotes and complex lists.
func readingBlocks(raw string) []readingBlock {
	if !strings.Contains(raw, "`") && !strings.Contains(raw, "~~~") && !strings.Contains(raw, "**") && !strings.Contains(raw, "__") {
		return nil
	}
	source := []byte(raw)
	root := readingParser.Parse(text.NewReader(source))
	var blocks []readingBlock
	var accented bool
	collect := func(n ast.Node) []textRun {
		runs := inlineRuns(n, source)
		for _, r := range runs {
			if r.Link == "" && (r.Strong || r.Code) {
				accented = true
			}
		}
		return runs
	}
	native := func(s string) {
		if s = strings.Trim(s, "\r\n"); strings.TrimSpace(s) != "" {
			blocks = append(blocks, readingBlock{Markdown: s})
		}
	}
	offset := 0
	for node := root.FirstChild(); node != nil; node = node.NextSibling() {
		var part []readingBlock
		var start, end int
		switch n := node.(type) {
		case *ast.FencedCodeBlock:
			language := n.Language(source)
			lines := n.Lines()
			if len(language) == 0 || lines.Len() == 0 {
				continue
			}
			start = n.Info.Segment.Start
			// Goldmark has already matched the fence, including its length
			// and indentation. A draft may end before the closing line.
			end = afterLine(source, lines.At(lines.Len()-1).Stop)
			value := strings.ReplaceAll(string(lines.Value(source)), "\r\n", "\n")
			part = append(part, readingBlock{Code: &codeBlock{
				Language: string(language), Text: strings.TrimSuffix(value, "\n"),
			}})
			accented = true
		case *ast.Paragraph:
			start = n.Lines().At(0).Start
			end = n.Lines().At(n.Lines().Len() - 1).Stop
			part = append(part, readingBlock{Runs: collect(n)})
		case *ast.List:
			if !simpleList(n) {
				continue
			}
			start = n.FirstChild().FirstChild().Lines().At(0).Start
			last := n.LastChild().FirstChild().Lines()
			end = last.At(last.Len() - 1).Stop
			index := n.Start
			for item := n.FirstChild(); item != nil; item = item.NextSibling() {
				marker := "•"
				if n.IsOrdered() {
					marker = strconv.Itoa(index) + string(n.Marker)
					index++
				}
				part = append(part, readingBlock{Marker: marker, Runs: collect(item.FirstChild())})
			}
		case *ext.Table:
			// The parser retains source positions on cells only. Count the
			// delimiter row as well, even if the last row has empty cells.
			first := n.FirstChild().FirstChild()
			if first == nil || first.Lines().Len() == 0 {
				continue
			}
			start = first.Lines().At(0).Start
			end = start
			var rows [][][]textRun
			for row := n.FirstChild(); row != nil; row = row.NextSibling() {
				var cells [][]textRun
				for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
					cells = append(cells, collect(cell))
				}
				rows = append(rows, cells)
			}
			for i := 0; i <= len(rows); i++ {
				end = afterLine(source, end)
			}
			part = append(part, readingBlock{Rows: rows})
		default:
			continue
		}
		native(raw[offset : bytes.LastIndexByte(source[:start], '\n')+1])
		blocks = append(blocks, part...)
		offset = end
	}
	if !accented {
		return nil
	}
	native(raw[offset:])
	return blocks
}

func simpleList(list *ast.List) bool {
	for item := list.FirstChild(); item != nil; item = item.NextSibling() {
		if item.ChildCount() != 1 {
			return false
		}
		switch item.FirstChild().(type) {
		case *ast.Paragraph, *ast.TextBlock:
			if item.FirstChild().Lines().Len() == 0 {
				return false
			}
		default:
			return false
		}
	}
	return list.HasChildren()
}

func inlineRuns(parent ast.Node, source []byte) []textRun {
	var runs []textRun
	var visit func(ast.Node, textRun)
	visit = func(node ast.Node, run textRun) {
		switch n := node.(type) {
		case *ast.Text:
			value := n.Segment.Value(source)
			if run.Code {
				run.Text = strings.ReplaceAll(strings.ReplaceAll(string(value), "\r\n", " "), "\n", " ")
			} else {
				run.Text = markdownDestination(value)
				if n.HardLineBreak() {
					run.Text += "\n"
				} else if n.SoftLineBreak() {
					run.Text += " "
				}
			}
		case *ast.String:
			run.Text = string(n.Value)
		case *ast.RawHTML:
			run.Text = string(n.Segments.Value(source))
		case *ast.Emphasis:
			run.Strong = run.Strong || n.Level == 2
			run.Italic = run.Italic || n.Level == 1
		case *ext.Strikethrough:
			run.Strike = true
		case *ast.CodeSpan:
			run.Code = true
		case *ast.Link:
			run.Link = markdownDestination(n.Destination)
		case *ast.Image:
			// Match the native view's escaped image opener. Never fetch it.
			runs = append(runs, textRun{Text: "!"})
			run.Link = markdownDestination(n.Destination)
		case *ast.AutoLink:
			run.Text = string(n.Label(source))
			run.Link = string(n.URL(source))
		}
		if run.Text != "" {
			runs = append(runs, run)
		}
		for child := node.FirstChild(); child != nil; child = child.NextSibling() {
			visit(child, run)
		}
	}
	visit(parent, textRun{})
	return runs
}
