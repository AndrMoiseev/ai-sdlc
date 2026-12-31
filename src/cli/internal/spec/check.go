// Package spec manages specification preparation and reads the authored Markdown.
package spec

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

const (
	statePath            = "state/state.yaml"
	admissionJournalPath = "state/journal.jsonl"
	journalPath          = "decisions.jsonl"
)

var documents = []string{"spec.md", "design.md", "tasks.md", "context.md"}

// HasPlan is for discovery only. A task heading is enough to find a candidate,
// including one with errors which must be explained by Check.
func HasPlan(root string) bool {
	for _, file := range []string{"tasks.md", "spec.md"} {
		source, err := readFile(root, file)
		if err != nil {
			continue
		}
		doc := goldmark.DefaultParser().Parse(text.NewReader(source))
		for node := doc.FirstChild(); node != nil; node = node.NextSibling() {
			if h, ok := node.(*ast.Heading); ok && strings.HasPrefix(strings.TrimSpace(string(h.Lines().Value(source))), "TASK-") {
				return true
			}
		}
	}
	return false
}

func readFile(root, name string) ([]byte, error) {
	path := filepath.Join(root, name)
	if err := regularFile(path); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// Check is the existing offline admission check used by the frozen executor.
func Check(root, stage string) (*Report, error) {
	if err := directory(filepath.Join(root, "state")); err != nil {
		return nil, err
	}
	content, err := readDocuments(root, true)
	if err != nil {
		return nil, err
	}
	raw, err := readFile(root, statePath)
	if err != nil {
		return nil, err
	}
	s, err := readState(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", statePath, err)
	}
	raw, err = readFile(root, admissionJournalPath)
	if err != nil {
		return nil, err
	}
	journal, err := readJournal(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", admissionJournalPath, err)
	}
	if stage == "" {
		stage = s.Stage
	}
	report, err := checkDocuments(content, stage, journal, admissionJournalPath)
	if err != nil {
		return nil, err
	}
	if journal.last != s.LastEvent {
		return nil, fmt.Errorf("state last_event %s differs from journal %q: reconcile new events", s.LastEvent, journal.last)
	}
	report.OpenQuestions, report.Review, report.Checks = s.OpenQuestions, s.Review, s.Checks
	return report, verifyLinks(root, report, nil)
}

func verifyLinks(root string, report *Report, probe webProbe) error {
	project, change, err := projectFiles(root)
	if err != nil {
		return err
	}
	return checkLinks(project, change, report, probe)
}

func readDocuments(root string, required bool) (map[string][]byte, error) {
	content := make(map[string][]byte)
	for _, name := range documents {
		raw, err := readFile(root, name)
		if os.IsNotExist(err) && (!required || name != "spec.md") {
			continue
		}
		if err != nil {
			return nil, err
		}
		content[name] = raw
	}
	return content, nil
}

func checkBundle(content map[string][]byte, stage string) (*Report, error) {
	journal, _, err := parseProjection(content[journalPath])
	if err != nil {
		return nil, err
	}
	return checkDocuments(content, stage, journal, journalPath)
}

func checkDocuments(content map[string][]byte, stage string, journal *decisionJournal, journalFile string) (*Report, error) {
	if !slices.Contains(stages, stage) {
		return nil, fmt.Errorf("stage must be one of %v", stages)
	}
	report := &Report{
		Stage: stage, Documents: []string{"spec.md"}, Requirements: map[string]*Requirement{}, NextAcceptance: map[string]string{},
		Constraints: map[string]*Condition{}, Assumptions: map[string]*Condition{}, BySource: map[string][]string{},
		Decisions: map[string]*Relations{}, Changes: ChangeOverview{}, Tasks: []Task{}, ByEvent: map[string][]string{},
		LastEvent: journal.last, journalFile: journalFile,
	}
	for _, name := range documents[1:] {
		if _, ok := content[name]; ok {
			report.Documents = append(report.Documents, name)
		}
	}
	d := documentSet{
		Report: report, elements: map[string]string{}, trace: map[string]basis{},
		obligations: map[string]string{}, planReferences: map[string]string{},
	}
	for _, name := range report.Documents {
		if name == "context.md" {
			continue
		}
		if err := d.parse(name, content[name]); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	if len(d.inlineEvents) > 0 {
		return nil, fmt.Errorf("move journal references from prose to events in the relevant yaml trace, keeping the decision and rationale in the text:\n%s", strings.Join(d.inlineEvents, "\n"))
	}
	if err := d.checkTrace(journal); err != nil {
		return nil, err
	}
	if err := d.checkContextSources(content["context.md"]); err != nil {
		return nil, err
	}
	if err := d.checkPlan(); err != nil {
		return nil, err
	}
	report.targets = d.elements
	for ac, requirement := range d.obligations {
		report.targets[ac] = d.elements[requirement]
	}
	return report, nil
}

func (d *documentSet) atLeast(stage string) bool {
	return slices.Index(stages, d.Stage) >= slices.Index(stages, stage)
}

func (d *documentSet) checkTrace(journal *decisionJournal) error {
	for id, links := range d.trace {
		for _, src := range links.Sources {
			d.BySource[src] = append(d.BySource[src], id)
		}
		for _, event := range links.Events {
			if !journal.decisions[event] {
				return fmt.Errorf("%s: missing decision %s", id, event)
			}
			if newer := journal.superseded[event]; newer != "" {
				return fmt.Errorf("%s: decision %s superseded by %s", id, event, newer)
			}
			d.ByEvent[event] = append(d.ByEvent[event], id)
		}
		for _, decision := range links.Decisions {
			if d.Decisions[decision] == nil {
				return fmt.Errorf("%s: invalid decision link %s", id, decision)
			}
		}
		if req := d.Requirements[id]; req != nil {
			req.Decisions, req.Models = links.Decisions, links.Models
		}
		for scenario, criteria := range links.Scenarios {
			if blank(scenario) {
				return fmt.Errorf("%s: expected named scenarios for a requirement", id)
			}
			for _, criterion := range criteria {
				if d.obligations[criterion] != id {
					return fmt.Errorf("%s: %q refers to invalid criterion %s", id, scenario, criterion)
				}
			}
			if d.atLeast("acceptance") && len(criteria) == 0 {
				return fmt.Errorf("%s: scenario %q has no AC", id, scenario)
			}
		}
	}
	for _, ids := range d.ByEvent {
		slices.Sort(ids)
	}
	for src, ids := range d.BySource {
		slices.Sort(ids)
		d.BySource[src] = slices.Compact(ids)
	}
	if err := d.checkConditions(); err != nil {
		return err
	}
	if d.atLeast("requirements") && len(d.Requirements) == 0 {
		return fmt.Errorf("spec.md: no REQ- or INV- headings")
	}
	if d.atLeast("design") && len(d.Decisions) == 0 {
		return fmt.Errorf("missing design (DEC- heading)")
	}
	for id := range d.elements {
		req := d.Requirements[id]
		if (req != nil && d.atLeast("requirements")) || (d.Decisions[id] != nil && d.atLeast("design")) {
			links := d.trace[id]
			if len(links.Events)+len(links.Sources)+len(links.Constraints) == 0 {
				return fmt.Errorf("%s: missing basis in yaml trace (events, sources or constraints)", id)
			}
			if d.Decisions[id] != nil && len(links.Changes) == 0 {
				return fmt.Errorf("%s: missing changes in yaml trace", id)
			}
		}
		if req != nil && d.atLeast("acceptance") {
			if elementKind(id) == "INV" {
				if len(req.Counterexamples) == 0 {
					return fmt.Errorf("%s: missing counterexamples under **Контрпримеры**", id)
				}
			} else if len(req.Criteria) == 0 {
				return fmt.Errorf("%s: no active AC", id)
			}
		}
	}
	return d.checkRelations()
}

func (d *documentSet) checkConditions() error {
	for id, links := range d.trace {
		relations := d.relations(id)
		if relations == nil {
			continue
		}
		relations.Constraints, relations.Assumptions = links.Constraints, links.Assumptions
		for _, ref := range links.Constraints {
			c := d.Constraints[ref]
			if c == nil {
				return fmt.Errorf("%s: missing constraint %s", id, ref)
			}
			c.UsedBy = append(c.UsedBy, id)
		}
		for _, ref := range links.Assumptions {
			a := d.Assumptions[ref]
			if a == nil {
				return fmt.Errorf("%s: missing assumption %s", id, ref)
			}
			a.UsedBy = append(a.UsedBy, id)
		}
	}
	for id, constraint := range d.Constraints {
		constraint.basis = d.trace[id]
		if len(constraint.Events)+len(constraint.Sources) == 0 {
			return fmt.Errorf("%s: missing basis in yaml trace (events or sources)", id)
		}
		slices.Sort(constraint.UsedBy)
	}
	for id, assumption := range d.Assumptions {
		assumption.basis = d.trace[id]
		if blank(assumption.Impact) || blank(assumption.Verification) {
			return fmt.Errorf("%s: expected impact and verification in yaml trace", id)
		}
		slices.Sort(assumption.UsedBy)
	}
	return nil
}

// Match the viewer's file-local heading anchors, including repeated titles.
var anchorPunctuation = regexp.MustCompile(`[^\p{L}\p{N}_\s\p{Z}-]`)

func registerHeading(targets map[string]bool, title string) string {
	name := anchorPunctuation.ReplaceAllString(strings.ToLower(title), "")
	base := strings.Join(strings.Fields(name), "-")
	key := base
	for i := 1; targets[key]; i++ {
		key = fmt.Sprintf("%s-%d", base, i)
	}
	targets[key] = true
	return key
}

func contextAnchors(data []byte) (map[string]bool, error) {
	var context Spec
	if err := context.document("context.md", data); err != nil {
		return nil, fmt.Errorf("context.md: %w", err)
	}
	targets := map[string]bool{}
	for _, section := range context.Sections {
		registerHeading(targets, section.Title)
	}
	return targets, nil
}

func (d *documentSet) checkContextSources(data []byte) error {
	var targets map[string]bool
	for src, ids := range d.BySource {
		path, fragment, linked := strings.Cut(strings.TrimPrefix(src, "./"), "#")
		if path != "context.md" {
			continue
		}
		if targets == nil {
			var err error
			targets, err = contextAnchors(data)
			if err != nil {
				return err
			}
		}
		anchor, err := url.PathUnescape(fragment)
		if len(targets) == 0 || linked && (err != nil || anchor == "" || !targets[strings.ToLower(anchor)]) {
			return fmt.Errorf("%s: missing research source %q", strings.Join(ids, ", "), src)
		}
	}
	return nil
}

func (d *documentSet) checkRelations() error {
	// For each tree, check refinement and explicit dependencies together.
	// Reviewing a parent's promise after a change is not a reverse edge.
	graph := make(map[string][]string)
	for id := range d.elements {
		links := d.relations(id)
		if links == nil {
			continue
		}
		if links.Parent != "" {
			graph[id] = append(graph[id], links.Parent)
		}
		links.DependsOn = d.trace[id].DependsOn
		for _, ref := range links.DependsOn {
			target := d.relations(ref)
			if target == nil {
				return fmt.Errorf("%s: missing depends_on target %s", id, ref)
			}
			if ref == links.Parent {
				return fmt.Errorf("%s: repeated parent in depends_on: %s", id, ref)
			}
			target.Dependents = append(target.Dependents, id)
			graph[id] = append(graph[id], ref)
		}
	}
	for id := range d.elements {
		if links := d.relations(id); links != nil {
			slices.Sort(links.Dependents)
		}
	}
	return checkDependencies(graph)
}

func (d *documentSet) checkPlan() error {
	ready := d.Stage == "plan"
	if ready && len(d.Tasks) == 0 {
		return fmt.Errorf("missing plan (TASK- heading)")
	}
	dependencies := make(map[string][]string)
	covered := make(map[string]bool)
	for ref, location := range d.planReferences {
		if d.obligations[ref] == "" {
			return fmt.Errorf("%s: invalid reference %s, use the full name of an active AC or INV", location, ref)
		}
	}
	for _, task := range d.Tasks {
		if ready && (len(task.Covers) == 0 || task.DependsOn == nil) {
			return fmt.Errorf("%s: expected covers and depends_on", task.ID)
		}
		for _, dependency := range task.DependsOn {
			if !strings.HasPrefix(dependency, "TASK-") || d.elements[dependency] == "" || slices.Contains(dependencies[task.ID], dependency) {
				return fmt.Errorf("%s: invalid or duplicate dependency %s", task.ID, dependency)
			}
			dependencies[task.ID] = append(dependencies[task.ID], dependency)
		}
		for _, v := range task.Verification {
			if len(v.Criteria) == 0 || blank(v.TestDescription) {
				return fmt.Errorf("%s: verification requires criteria and test_description", task.ID)
			}
			for _, id := range v.Criteria {
				if !slices.Contains(task.Covers, id) {
					return fmt.Errorf("%s: verification for %s outside covers", task.ID, id)
				}
			}
		}
		for i, id := range task.Covers {
			if d.obligations[id] == "" || slices.Contains(task.Covers[:i], id) {
				return fmt.Errorf("%s: expected unique full references to active AC or INV, got %s", task.ID, id)
			}
			covered[id] = true
		}
	}
	for id := range d.obligations {
		if ready && !covered[id] {
			return fmt.Errorf("no task covers %s", id)
		}
	}
	return checkDependencies(dependencies)
}

func checkDependencies(graph map[string][]string) error {
	visiting, done := map[string]bool{}, map[string]bool{}
	var visit func(string) error
	visit = func(id string) error {
		if visiting[id] {
			return fmt.Errorf("dependency cycle at %s", id)
		}
		if done[id] {
			return nil
		}
		visiting[id] = true
		for _, next := range graph[id] {
			if err := visit(next); err != nil {
				return err
			}
		}
		visiting[id], done[id] = false, true
		return nil
	}
	for id := range graph {
		if err := visit(id); err != nil {
			return err
		}
	}
	return nil
}
