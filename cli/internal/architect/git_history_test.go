package architect

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestHistoryTracksRenamesAcrossCommits(t *testing.T) {
	// A -z numstat puts the old and new paths in separate fields, even with tabs in the name.
	old, current := "src/Old.kt", "src/New\tname.kt"
	log := strings.Join([]string{"", "new", "2026-11-28", "\n1\t0\t", old, current, "-\t-\ticon.png",
		"", "empty", "2026-11-27", "", "first", "2026-11-26", "\n5\t0\t" + old, ""}, "\x00")
	config := record{"source_roots": []any{"src"}}
	data, err := historyReport([]byte(log), config, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Commits []struct {
			Changes map[string]struct {
				Added  *int
				Binary bool
			}
			ProductionFiles int `json:"production_files"`
		}
	}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Commits) != 3 {
		t.Fatalf("wrong commit count: %s", data)
	}
	newest, empty, first := result.Commits[0], result.Commits[1], result.Commits[2]
	change := first.Changes[current]
	if change.Added == nil || *change.Added != 5 || first.ProductionFiles != 1 ||
		newest.ProductionFiles != 1 || !newest.Changes["icon.png"].Binary ||
		len(empty.Changes) != 0 {
		t.Fatalf("unexpected history: %s", data)
	}
}
