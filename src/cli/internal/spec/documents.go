package spec

import (
	"bytes"
	"fmt"
	"math"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

const slug = `[a-z][a-z0-9]*(-[a-z0-9]+)*`

var (
	changeID         = regexp.MustCompile(`^` + slug + `$`)
	elementPrefix    = regexp.MustCompile(`^(CON|ASM|REQ|INV|DEC|TASK)-`)
	elementID        = regexp.MustCompile(elementPrefix.String() + slug + `$`)
	localCriterion   = regexp.MustCompile("^`AC-([1-9][0-9]*)`[ \t]+\\S")
	removedCriterion = regexp.MustCompile("^`AC-([1-9][0-9]*)`$")
)

type Report struct {
	Stage          string                  `json:"stage"`
	Documents      []string                `json:"documents"`
	Constraints    map[string]*Condition   `json:"constraints"`
	Assumptions    map[string]*Condition   `json:"assumptions"`
	Requirements   map[string]*Requirement `json:"requirements"`
	NextAcceptance map[string]string       `json:"next_acceptance"`
	Decisions      map[string]*Relations   `json:"decisions"`
	Changes        ChangeOverview          `json:"changes,omitempty"`
	Tasks          []Task                  `json:"tasks"`
	OpenQuestions  map[string]string       `json:"open_questions"`
	ByEvent        map[string][]string     `json:"by_event"`
	BySource       map[string][]string     `json:"by_source,omitempty"`
	LastEvent      string                  `json:"last_event"`
	Review         string                  `json:"review,omitempty"`
	Checks         string                  `json:"checks,omitempty"`
	LinkWarnings   []string                `json:"link_warnings,omitempty"`
	journalFile    string
	targets        map[string]string // Markdown element or criterion ID -> owning file
}

// The brief contains flat lists. Only requirements and decisions can
// refer to these entries. Reverse links are computed for review.
type Condition struct {
	basis
	UsedBy []string `json:"used_by,omitempty"`
}

// Only the Markdown outline determines where a requirement or decision is
// read. Extra dependencies can lead to a review across branches.
type Relations struct {
	Parent      string   `json:"parent,omitempty"`
	Children    []string `json:"children,omitempty"`
	DependsOn   []string `json:"depends_on,omitempty"`
	Dependents  []string `json:"dependents,omitempty"`
	Constraints []string `json:"constraints,omitempty"`
	Assumptions []string `json:"assumptions,omitempty"`
}

type Requirement struct {
	Relations
	Criteria        []string `json:"criteria,omitempty"`
	Counterexamples []string `json:"counterexamples,omitempty"`
	Models          []string `json:"models,omitempty"`
	Decisions       []string `json:"decisions,omitempty"`
}

type basis struct {
	Changes      changes             `yaml:"changes,omitempty" json:"changes,omitempty"`
	Events       []string            `yaml:"events,omitempty" json:"events,omitempty"`
	Sources      []string            `yaml:"sources,omitempty" json:"sources,omitempty"`
	Impact       string              `yaml:"impact,omitempty" json:"impact,omitempty"`
	Verification string              `yaml:"verification,omitempty" json:"verification,omitempty"`
	Constraints  []string            `yaml:"constraints,omitempty" json:"constraints,omitempty"`
	Assumptions  []string            `yaml:"assumptions,omitempty" json:"assumptions,omitempty"`
	Decisions    []string            `yaml:"decisions,omitempty" json:"decisions,omitempty"`
	DependsOn    []string            `yaml:"depends_on,omitempty" json:"depends_on,omitempty"`
	Models       []string            `yaml:"models,omitempty" json:"models,omitempty"`
	Scenarios    map[string][]string `yaml:"scenarios,omitempty" json:"scenarios,omitempty"`
}

type Task struct {
	ID           string         `json:"id" yaml:"-"`
	Title        string         `json:"title" yaml:"-"`
	Covers       []string       `json:"covers" yaml:"covers"`
	DependsOn    []string       `json:"depends_on" yaml:"depends_on"`
	Verification []Verification `json:"verification,omitempty" yaml:"verification,omitempty"`
}

type Verification struct {
	Criteria        []string `json:"criteria" yaml:"criteria"`
	TestDescription string   `json:"test_description" yaml:"test_description"`
}

type documentSet struct {
	*Report
	elements       map[string]string // ID -> source file
	trace          map[string]basis  // explicit links from the owning Markdown section
	obligations    map[string]string // active full name -> requirement
	planReferences map[string]string // inline AC/INV reference -> task or plan file
	inlineEvents   []string          // journal references in the authored prose
}

func heading(title string) (id, name string, err error) {
	if !elementPrefix.MatchString(title) {
		return "", "", nil
	}
	id, name, ok := strings.Cut(title, ". ")
	if !ok || !elementID.MatchString(id) || blank(name) {
		return "", "", fmt.Errorf("expected a heading such as 'REQ-export. Title', got %q", title)
	}
	return id, strings.TrimSpace(name), nil
}

// A deeper descriptive heading stays inside its named section. The reader
// and the checker must agree on where local numbers apply.
type sectionCursor struct {
	sectionHeading
	path     []sectionHeading
	hasTrace bool
}

type sectionHeading struct {
	id    string
	level int
}

func elementKind(id string) string {
	kind, _, _ := strings.Cut(id, "-")
	return kind
}

func isRequirement(id string) bool {
	return strings.HasPrefix(id, "REQ-") || strings.HasPrefix(id, "INV-")
}

func isCondition(id string) bool {
	return strings.HasPrefix(id, "CON-") || strings.HasPrefix(id, "ASM-")
}

func (c *sectionCursor) parent() string {
	if len(c.path) > 1 {
		if id := c.path[len(c.path)-2].id; elementKind(id) == elementKind(c.id) {
			return id
		}
	}
	return ""
}

// Only the opening paragraph belongs in the overview. In particular a list,
// a code example or the first paragraph of a nested heading is not a summary.
func sectionSummary(h *ast.Heading, source []byte) []byte {
	if paragraph, ok := h.NextSibling().(*ast.Paragraph); ok {
		return paragraph.Lines().Value(source)
	}
	return nil
}

func (c *sectionCursor) advance(h *ast.Heading, source []byte) (bool, string, error) {
	text := strings.TrimSpace(string(h.Lines().Value(source)))
	id, name, err := heading(text)
	if err != nil {
		return false, "", err
	}
	if id == "" {
		if c.id != "" && h.Level > c.level {
			return false, "", nil
		}
		name = text
	}
	// Ordinary headings can end a branch but cannot be parents in either
	// tree. Keep only the named sections still enclosing this heading.
	for len(c.path) > 0 && c.path[len(c.path)-1].level >= h.Level {
		c.path = c.path[:len(c.path)-1]
	}
	c.sectionHeading = sectionHeading{id, h.Level}
	c.hasTrace = false
	if id != "" {
		c.path = append(c.path, c.sectionHeading)
	}
	return true, name, nil
}

func criterionID(requirement, number string) string {
	return "AC-" + strings.TrimPrefix(requirement, "REQ-") + "-" + number
}

const counterexampleLabel = "**Контрпримеры**"

// Only the list immediately following the label belongs to the invariant.
// Other lists and quoted examples remain explanatory prose.
func counterexamples(label *ast.Paragraph, source []byte) ([]string, error) {
	list, ok := label.NextSibling().(*ast.List)
	if !ok || list.ChildCount() == 0 {
		return nil, fmt.Errorf("expected a list of counterexamples")
	}
	var examples []string
	for entry := list.FirstChild(); entry != nil; entry = entry.NextSibling() {
		p := entry.FirstChild()
		if entry.ChildCount() != 1 || p.Kind() != ast.KindParagraph && p.Kind() != ast.KindTextBlock {
			return nil, fmt.Errorf("each counterexample must be one nonempty paragraph")
		}
		lines := p.Lines()
		// Join wrapped paragraphs without altering quoted inputs or inline code.
		var fragments []string
		for i := 0; i < lines.Len(); i++ {
			line := lines.At(i)
			fragments = append(fragments, strings.TrimSpace(string(line.Value(source))))
		}
		body := strings.Join(fragments, " ")
		if blank(body) || strings.HasPrefix(body, "`INV-") || strings.HasPrefix(body, "`AC-") || slices.Contains(examples, body) {
			return nil, fmt.Errorf("expected distinct nonempty counterexamples, got %q", body)
		}
		examples = append(examples, body)
	}
	return examples, nil
}

// CheckInvariant verifies the permanent, self-contained project document.
// Trace links stay in the change. The title may evolve independently, but
// the scoped rule and the order of the examples identify the accepted version.
func (p *CheckedPlan) CheckInvariant(id string, source []byte) error {
	root := positionedParser.Parse(text.NewReader(source))
	h, ok := root.FirstChild().(*ast.Heading)
	if !ok || h.Level != 1 || !utf8.Valid(source) {
		return fmt.Errorf("expected UTF-8 Markdown starting with # %s. Title", id)
	}
	name, _, err := heading(strings.TrimSpace(string(h.Lines().Value(source))))
	if err != nil || name != id || len(p.Counterexamples[id]) == 0 {
		return fmt.Errorf("expected invariant %s", id)
	}
	if p.Criteria[id] == "" || string(bytes.TrimSpace(sectionSummary(h, source))) != p.Criteria[id] {
		return fmt.Errorf("rule or scope differs from the plan")
	}
	label, ok := h.NextSibling().NextSibling().(*ast.Paragraph)
	if !ok || strings.TrimSpace(string(label.Lines().Value(source))) != counterexampleLabel || root.ChildCount() != 4 {
		return fmt.Errorf("expected only the heading, scoped rule and **Контрпримеры** with a list")
	}
	examples, err := counterexamples(label, source)
	if err != nil || !slices.Equal(examples, p.Counterexamples[id]) {
		return fmt.Errorf("counterexamples differ from the plan")
	}
	return nil
}

// Quoted examples are independent of the plan. Explicit links have their
// own destinations, checked by checkLinks, regardless of the label.
func inlineReference(code ast.Node, source []byte) string {
	for parent := code.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Kind() {
		case ast.KindBlockquote, ast.KindLink, ast.KindImage:
			return ""
		}
	}
	return string(code.Text(source))
}

// Only a labelled top-level quote is separate from the article.
func illustrationLabel(quote *ast.Blockquote, source []byte) (text.Segment, string) {
	p, ok := quote.FirstChild().(*ast.Paragraph)
	if quote.Parent().Kind() != ast.KindDocument || !ok || p.Lines().Len() == 0 {
		return text.Segment{}, ""
	}
	line := p.Lines().At(0)
	label := strings.TrimSpace(string(line.Value(source)))
	if !strings.HasPrefix(label, "**Иллюстративный пример ") || !strings.HasSuffix(label, "**") {
		return text.Segment{}, ""
	}
	return line, label[2 : len(label)-2]
}

var proseEvent = regexp.MustCompile(`\bJ-[1-9][0-9]*\b`)

// Text nodes cover inline code and captions. Check link destinations separately
// so a descriptive caption cannot hide a journal reference.
func (d *documentSet) checkProse(file string, root ast.Node, source []byte) {
	record := func(offset int, id string) {
		line := bytes.Count(source[:offset], []byte{'\n'}) + 1
		d.inlineEvents = append(d.inlineEvents, fmt.Sprintf("%s:%d: %s", file, line, id))
	}
	ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := node.(type) {
		case *ast.Blockquote:
			if _, label := illustrationLabel(n, source); label != "" {
				return ast.WalkSkipChildren, nil
			}
		case *ast.Link:
			raw := markdownDestination(n.Destination)
			u, err := parseLink(raw)
			if err != nil || u.Scheme != "" {
				break
			}
			journal := path.Clean(u.Path) == d.journalFile
			if (u.Path == "" || journal) && eventID.MatchString(u.Fragment) {
				raw = u.Fragment
			} else if !journal {
				break
			}
			record(linkSpan(n).Start, raw)
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			for _, id := range proseEvent.FindAll(n.Segment.Value(source), -1) {
				record(n.Segment.Start, string(id))
			}
		}
		return ast.WalkContinue, nil
	})
}

// Only a marked fence defines links. Plain YAML outside a task is often
// a configuration example and stays in the article.
func traceBlock(block *ast.FencedCodeBlock, source []byte) bool {
	return block.Info != nil && slices.Equal(strings.Fields(string(block.Info.Value(source))), []string{"yaml", "trace"})
}

func (c *sectionCursor) readTrace(block *ast.FencedCodeBlock, source []byte) (*basis, error) {
	if !traceBlock(block, source) {
		return nil, nil
	}
	kind := elementKind(c.id)
	if !isRequirement(c.id) && kind != "DEC" && !isCondition(c.id) {
		return nil, fmt.Errorf("place yaml trace under a CON-, ASM-, REQ-, INV- or DEC- heading")
	}
	if c.hasTrace {
		return nil, fmt.Errorf("%s: duplicate yaml trace block", c.id)
	}
	c.hasTrace = true
	var links basis
	if err := decodeYAML(block.Lines().Value(source), &links); err != nil {
		return nil, fmt.Errorf("%s: yaml trace: %w", c.id, err)
	}
	if links.Changes != nil {
		if kind != "DEC" {
			return nil, fmt.Errorf("%s: changes belong to decisions", c.id)
		}
		if err := links.Changes.validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", c.id, err)
		}
	}
	if !isRequirement(c.id) && (links.Decisions != nil || links.Scenarios != nil) {
		return nil, fmt.Errorf("%s: decisions and scenarios belong to requirements", c.id)
	}
	if links.Models != nil && kind != "INV" {
		return nil, fmt.Errorf("%s: models belong to invariants", c.id)
	}
	for i, name := range links.Models {
		if !modelName.MatchString(name) || slices.Contains(links.Models[:i], name) {
			return nil, fmt.Errorf("%s: invalid or duplicate model %q", c.id, name)
		}
	}
	if kind == "INV" && links.Scenarios != nil {
		return nil, fmt.Errorf("%s: use counterexamples for an invariant, scenarios belong to REQ", c.id)
	}
	if kind != "ASM" && (links.Impact != "" || links.Verification != "") {
		return nil, fmt.Errorf("%s: impact and verification belong to assumptions", c.id)
	}
	if isCondition(c.id) && (links.DependsOn != nil || links.Constraints != nil || links.Assumptions != nil) {
		return nil, fmt.Errorf("%s: only requirements and decisions can specify dependencies in yaml trace", c.id)
	}
	for _, event := range links.Events {
		if !eventID.MatchString(event) {
			return nil, fmt.Errorf("%s: invalid event %q", c.id, event)
		}
	}
	for _, src := range links.Sources {
		if blank(src) {
			return nil, fmt.Errorf("%s: empty source", c.id)
		}
	}
	for _, group := range []struct {
		kind string
		refs []string
	}{{kind, links.DependsOn}, {"CON", links.Constraints}, {"ASM", links.Assumptions}} {
		for i, ref := range group.refs {
			sameKind := elementKind(ref) == group.kind || group.kind == kind && isRequirement(c.id) && isRequirement(ref)
			if !elementID.MatchString(ref) || !sameKind || ref == c.id || slices.Contains(group.refs[:i], ref) {
				return nil, fmt.Errorf("%s: invalid or duplicate %s dependency %q", c.id, group.kind, ref)
			}
		}
	}
	return &links, nil
}

func taskBlock(id string, block *ast.FencedCodeBlock, source []byte) bool {
	return strings.HasPrefix(id, "TASK-") && string(block.Language(source)) == "yaml"
}

func (task *Task) readBlock(data []byte) error {
	if task.Covers != nil {
		return fmt.Errorf("%s: duplicate task block", task.ID)
	}
	if err := decodeYAML(data, task); err != nil {
		return fmt.Errorf("%s: %w", task.ID, err)
	}
	if task.Covers == nil {
		return fmt.Errorf("%s: missing covers", task.ID)
	}
	return nil
}

func (d *documentSet) planFile() string {
	if slices.Contains(d.Documents, "tasks.md") {
		return "tasks.md"
	}
	return "spec.md"
}

func (d *documentSet) relations(id string) *Relations {
	if req := d.Requirements[id]; req != nil {
		return &req.Relations
	}
	return d.Decisions[id]
}

func (d *documentSet) addSection(file, id, title, parent string) error {
	if first, exists := d.elements[id]; exists {
		return fmt.Errorf("duplicate %s (first in %s)", id, first)
	}
	d.elements[id] = file
	expected := "spec.md"
	switch elementKind(id) {
	case "CON":
		d.Constraints[id] = &Condition{}
	case "ASM":
		d.Assumptions[id] = &Condition{}
	case "REQ":
		d.Requirements[id] = &Requirement{Criteria: []string{}}
		d.NextAcceptance[id] = "AC-1"
	case "INV":
		d.Requirements[id] = &Requirement{}
		d.obligations[id] = id
	case "DEC":
		if slices.Contains(d.Documents, "design.md") {
			expected = "design.md"
		}
		d.Decisions[id] = &Relations{}
	case "TASK":
		expected = d.planFile()
		d.Tasks = append(d.Tasks, Task{ID: id, Title: title})
	}
	if file != expected {
		return fmt.Errorf("place %s in %s", id, expected)
	}
	if links := d.relations(id); links != nil && parent != "" {
		links.Parent = parent
		enclosing := d.relations(parent)
		enclosing.Children = append(enclosing.Children, id)
	}
	return nil
}

func (d *documentSet) parse(file string, source []byte) error {
	if !utf8.Valid(source) || blank(string(source)) {
		return fmt.Errorf("expected nonempty UTF-8 Markdown")
	}
	root := positionedParser.Parse(text.NewReader(source))
	d.checkProse(file, root, source)
	isPlanFile := file == d.planFile()
	var section sectionCursor
	var used map[string]bool
	var highest int
	reserve := func(match []string, active bool) error {
		id := section.id
		if match == nil || !strings.HasPrefix(id, "REQ-") {
			return fmt.Errorf("%s: expected a local AC-number under REQ, use a separate INV- heading for an invariant", id)
		}
		digits := match[1]
		number, err := strconv.Atoi(digits)
		if err != nil || number == math.MaxInt || used[digits] {
			return fmt.Errorf("%s: duplicate or invalid AC-%s", id, digits)
		}
		used[digits] = true
		highest = max(highest, number)
		d.NextAcceptance[id] = fmt.Sprintf("AC-%d", highest+1)
		if active {
			full := criterionID(id, digits)
			req := d.Requirements[id]
			req.Criteria = append(req.Criteria, full)
			d.obligations[full] = id
		}
		return nil
	}
	// Only top-level blocks count. Quoted examples and fenced Markdown do
	// not define requirements, criteria or tasks.
	for node := root.FirstChild(); node != nil; node = node.NextSibling() {
		if n, ok := node.(*ast.Heading); ok {
			start, title, err := section.advance(n, source)
			if err != nil {
				return err
			}
			if start && section.id != "" {
				parent := section.parent()
				if n := len(section.path); n > 1 && (isCondition(section.id) || isCondition(section.path[n-2].id)) {
					return fmt.Errorf("%s: keep constraints and assumptions separate from other named sections", section.id)
				}
				if depth := len(section.path); depth > 1 && (elementKind(section.id) == "INV" || elementKind(section.path[depth-2].id) == "INV") {
					return fmt.Errorf("%s: keep invariants separate from other named sections", section.id)
				}
				if err := d.addSection(file, section.id, title, parent); err != nil {
					return err
				}
				rootRequirement := d.Requirements[section.id] != nil && parent == "" && d.atLeast("requirements")
				decision := d.Decisions[section.id] != nil && d.atLeast("design")
				summary := strings.TrimSpace(string(sectionSummary(n, source)))
				if (rootRequirement || decision || isCondition(section.id)) && (summary == "" || summary == counterexampleLabel) {
					return fmt.Errorf("%s: start the section with a summary paragraph", section.id)
				}
				highest, used = 0, map[string]bool{}
			}
		}
		id := section.id
		// The overview has no required heading. Only requirements can use
		// local numbers. Coverage still comes exclusively from task YAML.
		if isPlanFile && !isRequirement(id) {
			location := file
			if strings.HasPrefix(id, "TASK-") {
				location = id
			}
			ast.Walk(node, func(child ast.Node, entering bool) (ast.WalkStatus, error) {
				if entering && child.Kind() == ast.KindCodeSpan {
					ref := inlineReference(child, source)
					if strings.HasPrefix(ref, "AC-") || strings.HasPrefix(ref, "INV-") {
						d.planReferences[ref] = location
					}
				}
				return ast.WalkContinue, nil
			})
		}
		switch n := node.(type) {
		case *ast.List:
			if !isRequirement(id) {
				continue
			}
			for item := n.FirstChild(); item != nil; item = item.NextSibling() {
				first := item.FirstChild()
				if first == nil {
					continue
				}
				line := strings.TrimSpace(string(first.Lines().Value(source)))
				if strings.HasPrefix(line, "`AC-") || strings.HasPrefix(line, "`INV-") {
					if err := reserve(localCriterion.FindStringSubmatch(line), true); err != nil {
						return err
					}
				}
			}
		case *ast.Paragraph:
			line := strings.TrimSpace(string(n.Lines().Value(source)))
			if line == counterexampleLabel && elementKind(id) == "INV" {
				req := d.Requirements[id]
				if req.Counterexamples != nil {
					return fmt.Errorf("%s: duplicate counterexamples", id)
				}
				examples, err := counterexamples(n, source)
				if err != nil {
					return fmt.Errorf("%s: %w", id, err)
				}
				req.Counterexamples = examples
			}
			if strings.HasPrefix(line, "Удалённые критерии") {
				rest, ok := strings.CutPrefix(line, "Удалённые критерии — ")
				if !ok {
					return fmt.Errorf("%s: expected 'Удалённые критерии — `AC-2`.'", id)
				}
				for _, local := range strings.Split(strings.TrimSuffix(rest, "."), ",") {
					if err := reserve(removedCriterion.FindStringSubmatch(strings.TrimSpace(local)), false); err != nil {
						return err
					}
				}
			}
		case *ast.FencedCodeBlock:
			links, err := section.readTrace(n, source)
			if err != nil {
				return err
			}
			if links != nil {
				if err := d.Changes.add(id, links.Changes); err != nil {
					return err
				}
				d.trace[id] = *links
				continue
			}
			if !taskBlock(id, n, source) {
				continue
			}
			task := &d.Tasks[len(d.Tasks)-1]
			if err := task.readBlock(n.Lines().Value(source)); err != nil {
				return err
			}
		}
	}
	return nil
}
