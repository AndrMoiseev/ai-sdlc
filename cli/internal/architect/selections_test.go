package architect

import (
	"slices"
	"strings"
	"testing"
)

func TestInvestigationQueueUsesOnlyDependenciesAndCochange(t *testing.T) {
	policy, err := loadPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	object(policy["investigation"])["candidate_group_limit"] = 1
	analysis := measurementAnalysis{rows: map[string][]record{
		"source-files/file": {
			{"file": "A.kt", "package": "a"}, {"file": "B.kt", "package": "b"}, {"file": "C.kt", "package": "c"},
		},
		"cyclomatic-complexity/function": {{"file": "A.kt", "declaration": "f", "region": "1", "value": 100}},
		"parameter-list/declaration":     {{"file": "C.kt", "declaration": "g", "region": "2", "value": 20}},
		"distance/package":               {{"package": "a", "value": 1}},
		"hotspot-in-frequency/file":      {{"file": "C.kt", "value": 100, "activity": 30, "visibility": 1}},
		"change-frequency/file":          {{"file": "A.kt", "value": 30}},
		"line-coverage/file":             {{"file": "A.kt", "value": 0}},
		"crap-file/file":                 {{"file": "C.kt", "value": 100}},
	}, outcomes: map[string]record{}}
	selectCandidates := func() map[string][]record {
		for name := range analysis.rows {
			analysis.outcomes[name] = record{"status": "complete"}
		}
		return prepareSelections(&analysis, nil, policy)
	}
	diagnostics := selectCandidates()
	if len(diagnostics["candidate-groups"]) != 0 || len(diagnostics["investigation-queue"]) != 0 {
		t.Fatalf("report diagnostics created candidates: %v", diagnostics["candidate-groups"])
	}
	diagnosticFamilies := map[string]bool{}
	for _, signal := range diagnostics["signals"] {
		diagnosticFamilies[str(signal["family"])] = true
	}
	if !slices.Equal(keys(diagnosticFamilies), []string{"boundary", "complexity", "coverage", "crap", "hotspot", "shape"}) || len(diagnostics["rankings"]) == 0 {
		t.Fatalf("missing report diagnostics: %v", diagnosticFamilies)
	}

	analysis.rows["dependencies/package"] = []record{
		{"from": "a", "to": "b", "value": 1}, {"from": "a", "to": "c", "value": 3}, {"from": "c", "to": "a", "value": 1},
	}
	analysis.rows["cyclic-components/package"] = []record{{"members": []string{"a", "c"}}}
	pair := func(left, right string) record {
		return record{"left": left, "right": right, "value": 80, "shared": 8, "average_frequency": 10, "cross_package": true}
	}
	analysis.rows["coupling/file-pair"] = []record{pair("A.kt", "B.kt"), pair("B.kt", "C.kt")}
	analysis.rows["implicit-coupling/file-pair"] = []record{pair("B.kt", "C.kt")}
	selected := selectCandidates()
	groups := selected["candidate-groups"]
	queue := selected["investigation-queue"]
	if len(groups) != 3 || len(queue) != 3 {
		t.Fatalf("expected three distinct scopes: groups=%v queue=%v", groups, queue)
	}
	wantFamilies := map[string][]string{
		"A.kt,B.kt": {"change_patterns", "dependency_structure"},
		"A.kt,C.kt": {"dependency_structure"}, "B.kt,C.kt": {"change_patterns"},
	}
	for _, group := range groups {
		files := strings.Join(stringsOf(object(group["scope"])["files"]), ",")
		want := wantFamilies[files]
		if len(want) == 0 || !slices.Equal(keys(object(group["evidence_families"])), want) {
			t.Fatalf("unexpected families or scope: %v", group)
		}
		points := integer(object(object(policy["investigation"])["family_points"])["usable"])
		if group["investigation_score"] != points*len(want) {
			t.Fatalf("expected one contribution per family: %v", group)
		}
		if len(want) == 2 && object(object(queue[0]["candidate_group"])["key"])["group"] != group["group"] {
			t.Fatalf("expected the group with both families first: %v", queue)
		}
	}
	if queue[0]["selected"] != true || queue[1]["selected"] != false || queue[2]["selected"] != false {
		t.Fatalf("unexpected selection for a one-group budget: %v", queue)
	}
}
