package architect

import (
	"strings"
	"testing"
	"time"
)

func TestHistoryTracksRenamesAcrossCommits(t *testing.T) {
	old, current := "src/Old.kt", "src/New\tname.kt"
	log := strings.Join([]string{"", "new", "2026-11-28", "\nR100", old, current, "M", "info/picture:100%20.png",
		"", "empty", "2026-11-27", "", "first", "2026-11-26", "\nA", old, ""}, "\x00")
	data, err := historyReport([]byte(log), time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	for format, text := range map[string]string{"git-history": string(data), "git-log": log} {
		commits, err := parseHistory(text, record{"format": format})
		if err != nil || len(commits) != 3 {
			t.Fatalf("invalid %s: %v %v", format, commits, err)
		}
		requireFields(t, commits[0], record{"files": []string{"info/picture:100%20.png", current}})
		requireFields(t, commits[1], record{"files": []string{}})
		requireFields(t, commits[2], record{"files": []string{current}})
	}
	if _, err := gitChanges(strings.TrimSuffix(log, "\x00")); err == nil {
		t.Fatal("accepted truncated history")
	}
}

func TestCoChangeUsesWholeCommitAndDistinctOwners(t *testing.T) {
	sources := map[string]record{
		"a": {"package": "shop.orders"}, "b": {"package": "shop.orders"}, "c": {"package": "shop.pricing"},
	}
	owners := map[string][]string{"a": {"orders"}, "b": {"orders"}, "c": {"pricing"}}
	analysis := measurementAnalysis{
		rows: map[string][]record{}, outcomes: map[string]record{"source-files/file": {"status": "complete"}},
		classEdges: edgeWeights{{"A", "C"}: 1},
		commits: []record{
			{"files": []string{"a", "b", "c", "docs"}}, // Too big even though only three files are in scope.
			{"files": []string{"a", "b", "c"}},
			{"files": []string{"b", "c"}},
			{"files": []string{"a"}},
		},
	}
	analysis.emitHistory(sources, map[string]string{"A": "a", "C": "c"}, owners, 1, 3, true)
	pairs := analysis.rows["coupling/module-pair"]
	if len(pairs) != 1 {
		t.Fatal(pairs)
	}
	requireFields(t, pairs[0], record{"left": "orders", "right": "pricing", "shared": 2,
		"left_frequency": 3, "right_frequency": 2, "value": 80})
	pairs = analysis.rows["implicit-coupling/file-pair"]
	if len(pairs) != 2 {
		t.Fatalf("direct edge must exclude a/c: %v", pairs)
	}
	for _, pair := range pairs {
		requireFields(t, pair, record{"status": "measured_subset", "mapping_complete": false})
	}
}
