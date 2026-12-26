package spec

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// Spec is a reading view, including drafts. Only Check decides completeness.
type Spec struct {
	Sections       []section         `json:"sections"`
	Changes        ChangeOverview    `json:"changes,omitempty"`
	State          *state            `json:"state,omitempty"`
	EventCount     int               `json:"event_count,omitempty"`
	EventSummaries map[string]string `json:"event_summaries,omitempty"`
	QuestionEvents map[string]string `json:"question_events,omitempty"`
	History        []*decisionEvent  `json:"history,omitempty"`
	Warnings       []string          `json:"warnings,omitempty"`
}

type section struct {
	File          string         `json:"file"`
	ID            string         `json:"id,omitempty"`
	Title         string         `json:"title"`
	Level         int            `json:"level"`
	Summary       string         `json:"summary,omitempty"`
	SummaryBlocks []readingBlock `json:"summary_blocks,omitempty"`
	Anchors       []string       `json:"anchors,omitempty"`
	Parts         []part         `json:"parts"`
	Basis         *basis         `json:"basis,omitempty"`
	Task          *Task          `json:"task,omitempty"`
}

type part struct {
	Markdown   string         `json:"markdown"`
	Blocks     []readingBlock `json:"blocks,omitempty"`
	Acceptance string         `json:"acceptance,omitempty"`
	Example    string         `json:"example,omitempty"`
}

// Read only opens known files beside spec.md. Markdown destinations and
// sources from trace are never interpreted as paths to read.
func Read(file, event string) (*Spec, error) {
	if filepath.Base(file) != "spec.md" {
		return nil, fmt.Errorf("expected a path to spec.md")
	}
	if event != "" && !eventID.MatchString(event) {
		return nil, fmt.Errorf("expected an event ID such as J-1")
	}
	root := filepath.Dir(file)
	if err := directory(root); err != nil {
		if os.IsNotExist(err) {
			return readSpec(nil, event)
		}
		return nil, err
	}
	content, err := readBundle(root, false)
	if err != nil {
		return nil, err
	}
	return readSpec(content, event)
}

func readSpec(content map[string][]byte, event string) (*Spec, error) {
	// A tab may open before the change directory exists. Show available
	// sections, state and decisions as the author creates them in any order.
	spec := &Spec{Sections: []section{}}
	refs := make(map[string][]parser.Reference)
	for _, name := range documents {
		source := content[name]
		if len(bytes.TrimSpace(source)) == 0 {
			continue
		}
		ctx := parser.NewContext()
		if err := spec.document(name, source, parser.WithContext(ctx)); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		refs[name] = ctx.References()
	}
	// Assemble the index from the final readable sections, including when
	// only the Markdown is available. Never publish contradictory totals.
	spec.Changes = ChangeOverview{}
	for _, section := range spec.Sections {
		if section.Basis == nil {
			continue
		}
		if err := spec.Changes.add(section.ID, section.Basis.Changes); err != nil {
			spec.Warnings = append(spec.Warnings, err.Error())
			spec.Changes = nil
			break
		}
	}
	// A snapshot can lag behind the journal while the author is working.
	// Never show an incomplete history as if its decisions were current.
	if data, ok := content[statePath]; ok {
		s, err := readState(data)
		if err != nil {
			spec.Warnings = append(spec.Warnings, statePath+": "+err.Error())
		} else {
			spec.State = s
		}
	}
	if data, ok := content[journalPath]; ok {
		// Keep one short caption per referenced decision. Full answers and
		// discussion history are loaded only when the reader opens an event.
		linked := make(map[string]bool)
		for _, section := range spec.Sections {
			if section.Basis != nil {
				for _, id := range section.Basis.Events {
					linked[id] = true
				}
			}
		}
		summaries := make(map[string]string)
		var events []*decisionEvent
		questions := make(map[string]string)
		count := 0
		journal, err := scanJournal(data, func(e *decisionEvent) {
			count++
			if linked[e.ID] && e.Decision != "" {
				summaries[e.ID] = decisionSummary(e.Decision)
			}
			if event != "" {
				events = append(events, e)
			}
			if spec.State != nil && len(spec.State.OpenQuestions) > 0 {
				for _, q := range e.questions() {
					if _, open := spec.State.OpenQuestions[q]; open {
						questions[q] = e.ID
					}
				}
			}
		})
		if err != nil {
			spec.Warnings = append(spec.Warnings, journalPath+": "+err.Error())
		} else {
			spec.EventCount, spec.QuestionEvents, spec.EventSummaries = count, questions, summaries
			if event != "" {
				spec.History = eventHistory(events, event)
			}
			if spec.State != nil && spec.State.LastEvent != journal.last {
				spec.Warnings = append(spec.Warnings, "Состояние и журнал расходятся по последнему событию ("+spec.State.LastEvent+" и "+journal.last+").")
			}
		}
	} else if spec.State != nil {
		spec.Warnings = append(spec.Warnings, "Нет "+journalPath)
	}
	spec.linkReferences(refs)
	return spec, nil
}

func decisionSummary(decision string) string {
	s := strings.Join(strings.Fields(decision), " ")
	if first, _, ok := strings.Cut(s, ". "); ok {
		s = first + "."
	}
	const limit = 160
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	prefix := string([]rune(s)[:limit-1])
	if space := strings.LastIndexByte(prefix, ' '); space > 0 {
		prefix = prefix[:space]
	}
	return prefix + "…"
}

func (e *decisionEvent) questions() []string {
	if e.QuestionID == "" {
		return e.Delegates
	}
	return append([]string{e.QuestionID}, e.Delegates...)
}

// Follow relations in both directions. A shared question is one node, so
// a discussion with many replies needs no pairwise links between replies.
func eventHistory(events []*decisionEvent, start string) []*decisionEvent {
	edges := make(map[string][]string)
	connect := func(a, b string) {
		edges[a] = append(edges[a], b)
		edges[b] = append(edges[b], a)
	}
	for _, e := range events {
		if e.Supersedes != "" {
			connect(e.ID, e.Supersedes)
		}
		for _, q := range e.questions() {
			connect(e.ID, q)
		}
	}
	seen := map[string]bool{start: true}
	queue := []string{start}
	for i := 0; i < len(queue); i++ {
		for _, next := range edges[queue[i]] {
			if !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	var history []*decisionEvent
	for _, e := range events {
		if seen[e.ID] {
			history = append(history, e)
		}
	}
	return history
}

func afterLine(source []byte, pos int) int {
	if n := bytes.IndexByte(source[pos:], '\n'); n >= 0 {
		return pos + n + 1
	}
	return len(source)
}

// Use Markdown source offsets, not a search for matching text: examples can
// contain identical headers, YAML fences and acceptance numbers.
func (s *Spec) document(file string, source []byte, opts ...parser.ParseOption) error {
	if !utf8.Valid(source) {
		return fmt.Errorf("expected UTF-8 Markdown")
	}
	root := goldmark.DefaultParser().Parse(text.NewReader(source), opts...)
	lineStart := func(pos int) int { return bytes.LastIndexByte(source[:pos], '\n') + 1 }
	var cursor sectionCursor
	current := section{File: file}
	offset := 0
	flush := func(end int) {
		if raw := bytes.Trim(source[offset:end], "\r\n"); len(bytes.TrimSpace(raw)) > 0 {
			current.Parts = append(current.Parts, part{Markdown: string(raw)})
		}
	}
	finish := func(end int) {
		flush(end)
		if current.Title != "" || len(current.Parts) > 0 {
			s.Sections = append(s.Sections, current)
		}
	}
	for node := root.FirstChild(); node != nil; node = node.NextSibling() {
		switch n := node.(type) {
		case *ast.Heading:
			lines := n.Lines()
			if lines.Len() == 0 {
				continue
			}
			title := string(lines.Value(source))
			if file != "context.md" {
				start, name, err := cursor.advance(n, source)
				if err != nil {
					return err
				}
				if !start {
					current.Anchors = append(current.Anchors, title)
					continue
				}
				title = name
			}
			start := lineStart(lines.At(0).Start)
			finish(start)
			current = section{File: file, ID: cursor.id, Title: title, Level: n.Level}
			if strings.HasPrefix(current.ID, "REQ-") || strings.HasPrefix(current.ID, "DEC-") || isCondition(current.ID) {
				current.Summary = string(bytes.TrimSpace(sectionSummary(n, source)))
			}
			offset = afterLine(source, lines.At(lines.Len()-1).Start)
			if !bytes.HasPrefix(bytes.TrimSpace(source[start:offset]), []byte("#")) {
				offset = afterLine(source, offset) // Setext underline
			}
		case *ast.Blockquote:
			line, label := illustrationLabel(n, source)
			if label == "" {
				continue
			}
			flush(lineStart(line.Start))
			offset = afterLine(source, line.Start)
			var body strings.Builder
			for offset < len(source) {
				end := afterLine(source, offset)
				row := bytes.TrimLeft(source[offset:end], " ")
				if !bytes.HasPrefix(row, []byte(">")) {
					break
				}
				body.Write(bytes.TrimPrefix(row[1:], []byte(" ")))
				offset = end
			}
			current.Parts = append(current.Parts, part{
				Example: label, Markdown: strings.Trim(body.String(), "\r\n"),
			})
		case *ast.List:
			if !strings.HasPrefix(current.ID, "REQ-") {
				continue
			}
			for item := n.FirstChild(); item != nil; item = item.NextSibling() {
				first := item.FirstChild()
				if first == nil {
					continue
				}
				lines := first.Lines()
				body := strings.TrimSpace(string(lines.Value(source)))
				match := localAcceptance.FindStringSubmatch(body)
				if match == nil {
					continue
				}
				flush(lineStart(lines.At(0).Start))
				body = strings.TrimSpace(strings.TrimPrefix(body, "`AC-"+match[1]+"`"))
				current.Parts = append(current.Parts, part{
					Acceptance: acceptanceID(current.ID, match[1]), Markdown: body,
				})
				offset = lines.At(lines.Len() - 1).Stop
			}
		case *ast.FencedCodeBlock:
			if file == "context.md" {
				continue
			}
			lines := n.Lines()
			links, err := cursor.readTrace(n, source)
			switch {
			case err != nil:
				// Keep a draft readable while its links are being edited.
				current.Basis = nil
				s.Warnings = append(s.Warnings, file+": "+err.Error())
				continue
			case links != nil:
				current.Basis = links
			case taskBlock(current.ID, n, source):
				if current.Task == nil {
					current.Task = &Task{ID: current.ID, Title: current.Title}
				}
				if err := current.Task.readBlock(lines.Value(source)); err != nil {
					return err
				}
			default:
				continue
			}
			flush(lineStart(n.Info.Segment.Start))
			offset = afterLine(source, lines.At(lines.Len()-1).Stop) // closing fence
		}
	}
	finish(len(source))
	return nil
}
