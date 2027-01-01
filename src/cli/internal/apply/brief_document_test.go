package apply

import (
	"strings"
	"testing"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
)

func TestBriefTraceAndObligations(t *testing.T) {
	criteria := map[string]string{"AC-export-1": "Export all rows", "AC-format-1": "Preserve dates"}
	index := &spec.PlanSources{
		Requirements:    map[string]string{"REQ-export": "Export", "REQ-format": "Formats"},
		Decisions:       map[string]string{"DEC-file": "Use a file"},
		CriterionOwners: map[string]string{"AC-export-1": "REQ-export", "AC-format-1": "REQ-format"},
	}
	makeBrief := func() *taskBrief {
		return &taskBrief{
			Goal: "Export", Context: "CSV", Scope: "Writer", Exclusions: "Menu", Impact: "Existing exports",
			Requirements: []string{"REQ-export", "REQ-format"}, Decisions: []string{"DEC-file"},
			Evidence: []briefEvidence{
				{"AC-export-1", []string{"automated-test", "observation"}, "Rows in output"},
				{"AC-format-1", []string{"observation"}, "Date column"},
			},
		}
	}
	check := func(b *taskBrief) error { return b.validate([]string{"AC-export-1"}, criteria, index, true) }
	b := makeBrief()
	if err := check(b); err != nil {
		t.Fatal(err)
	}
	const rule = "INV-export-access"
	criteria[rule] = "Only accessible orders"
	index.Requirements[rule], index.CriterionOwners[rule] = "Export access", rule
	withRule := makeBrief()
	withRule.Evidence = append(withRule.Evidence, briefEvidence{rule, []string{"observation"}, "No private rows"})
	if err := check(withRule); err == nil || !strings.Contains(err.Error(), rule) {
		t.Fatal("REQ is not a substitute for INV", err)
	}
	withRule.Requirements = append(withRule.Requirements, rule)
	if err := check(withRule); err != nil {
		t.Fatal(err)
	}
	b.Decisions = []string{}
	b.Evidence[0].Required = []string{"mutation"}
	if err := check(b); err == nil {
		t.Fatal("author prescribed the reviewer experiment")
	}
	for _, mode := range []string{"observation", "mutation", "automated-test"} {
		b.Evidence[0].Required = []string{mode}
		if err := b.validate([]string{"AC-export-1"}, criteria, index, false); (err == nil) != (mode == "observation") {
			t.Fatalf("no report commands, mode %s: %v", mode, err)
		}
	}
	for name, edit := range map[string]func(*taskBrief){
		"blank section":          func(b *taskBrief) { b.Scope = "  " },
		"missing owner":          func(b *taskBrief) { b.Requirements = []string{"REQ-format"} },
		"extra criterion owner":  func(b *taskBrief) { b.Requirements = []string{"REQ-export"} },
		"unknown requirement":    func(b *taskBrief) { b.Requirements = append(b.Requirements, "REQ-old") },
		"repeated requirement":   func(b *taskBrief) { b.Requirements = append(b.Requirements, "REQ-export") },
		"missing decisions":      func(b *taskBrief) { b.Decisions = nil },
		"unknown decision":       func(b *taskBrief) { b.Decisions[0] = "DEC-old" },
		"repeated decision":      func(b *taskBrief) { b.Decisions = append(b.Decisions, "DEC-file") },
		"missing covered case":   func(b *taskBrief) { b.Evidence = b.Evidence[1:] },
		"retired criterion":      func(b *taskBrief) { b.Evidence[1].Criterion = "AC-export-2" },
		"repeated criterion":     func(b *taskBrief) { b.Evidence[1].Criterion = "AC-export-1" },
		"missing observation":    func(b *taskBrief) { b.Evidence[0].Observation = "" },
		"missing evidence mode":  func(b *taskBrief) { b.Evidence[0].Required = nil },
		"unknown evidence mode":  func(b *taskBrief) { b.Evidence[0].Required[1] = "skip" },
		"repeated evidence mode": func(b *taskBrief) { b.Evidence[0].Required[1] = "automated-test" },
	} {
		b := makeBrief()
		edit(b)
		if err := check(b); err == nil {
			t.Error("accepted", name)
		}
	}
}

func TestBriefArtifactIdentity(t *testing.T) {
	b := &taskBrief{Goal: "Export all rows"}
	digest := briefDigest(b)
	if got, err := verifyBrief(digest, encode(b)); err != nil || got.Goal != b.Goal {
		t.Fatalf("failed to recover brief: %+v, %v", got, err)
	}
	b.Goal = "Export the first row"
	if _, err := verifyBrief(digest, encode(b)); err == nil {
		t.Fatal("accepted a changed document")
	}
	for _, id := range []string{"", "../" + strings.Repeat("a", 61), strings.Repeat("a", 40), strings.Repeat("x", 64)} {
		if _, err := briefPath(id); err == nil {
			t.Fatalf("accepted unsafe artifact name %q", id)
		}
	}
}
