package architect

import (
	"fmt"
	"testing"
)

func TestInvestigationLimits(t *testing.T) {
	policy, err := loadPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	limits := object(policy["investigation"])
	requireFields(t, limits, record{"candidate_group_limit": 12, "idea_limit": 5})

	var groups []*candidateGroup
	for i := 0; i < 14; i++ {
		groups = append(groups, &candidateGroup{
			identity: fmt.Sprintf("group-%04d", i+1), scope: record{"kind": "boundary"}, score: 2,
		})
	}
	groups[13].score = 4
	queue := investigationQueue(groups, integer(limits["candidate_group_limit"]))
	for i, row := range queue {
		requireFields(t, row, record{"selected": i < 12, "position": i + 1})
	}
	// The queue position, not the spelling of the group ID, drives the next step.
	var history []any
	for i := 0; i < 12; i++ {
		want := fmt.Sprintf("group-%04d", i)
		if i == 0 {
			want = "group-0014"
		}
		progress, err := evaluateInvestigation(queue[:12], history, 5, "analysis")
		if err != nil || progress.NextGroup != want || progress.ExaminedGroups != i {
			t.Fatalf("after %d groups: %+v, %v", i, progress, err)
		}
		history = append(history, record{"group": want, "ideas": []string{}})
	}
	progress, err := evaluateInvestigation(queue[:12], history, 5, "report")
	if err != nil || progress.StopReason != "queue_exhausted" || progress.NextGroup != "" || progress.DistinctIdeas != 0 {
		t.Fatalf("empty findings: %+v, %v", progress, err)
	}

	for _, bad := range []any{0, -1, 1.5, "5"} {
		if _, err := validatePolicy(record{"investigation": record{"idea_limit": bad}}, false); err == nil {
			t.Errorf("invalid idea limit accepted: %v", bad)
		}
	}
}

func TestInvestigationStopsOnDistinctIdeas(t *testing.T) {
	var groups []*candidateGroup
	for _, id := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		groups = append(groups, &candidateGroup{identity: id, scope: record{"kind": "internal"}})
	}
	queue := investigationQueue(groups, len(groups))
	entry := func(id string, ideas ...string) record { return record{"group": id, "ideas": ideas} }
	history := []any{
		entry("a", "tax"), entry("b"), entry("c", "tax"), entry("d", "returns"),
		entry("e", "discounts", "delivery"), entry("f", "refunds"),
	}
	for _, tc := range []struct {
		name    string
		groups  []record
		visited []any
		limit   int
		phase   string
		want    investigationProgress
	}{
		{"empty queue", nil, nil, 5, "report", investigationProgress{StopReason: "queue_exhausted"}},
		{"resume after duplicate", queue, history[:3], 5, "analysis", investigationProgress{3, 1, "d", ""}},
		{"four ideas", queue, history[:5], 5, "analysis", investigationProgress{5, 4, "f", ""}},
		{"early stop", queue, history, 5, "report", investigationProgress{6, 5, "", "idea_limit"}},
		{"custom cap", queue, history[:4], 2, "analysis", investigationProgress{4, 2, "", "idea_limit"}},
		{"short queue", queue[:2], history[:2], 5, "complete", investigationProgress{2, 1, "", "queue_exhausted"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := evaluateInvestigation(tc.groups, tc.visited, tc.limit, tc.phase)
			if err != nil || *got != tc.want {
				t.Fatalf("got %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
	for name, visited := range map[string][]any{
		"skip ahead":                     {entry("b")},
		"repeat group":                   {entry("a"), entry("a")},
		"another group after five ideas": append(history, entry("g")),
		"six ideas in one group":         {entry("a", "one", "two", "three", "four", "five", "six")},
	} {
		if _, err := evaluateInvestigation(queue, visited, 5, "analysis"); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
	if _, err := evaluateInvestigation(queue, history[:5], 5, "report"); err == nil {
		t.Fatal("accepted a premature report")
	}
	if _, err := evaluateInvestigation(queue[:2], history[:3], 5, "analysis"); err == nil {
		t.Fatal("accepted an unselected group")
	}
}
