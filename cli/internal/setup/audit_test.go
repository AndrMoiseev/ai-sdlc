package setup

import (
	"errors"
	"slices"
	"testing"
)

func TestToolUpdatesRespectInstallationAndScope(t *testing.T) {
	global := object{"scope": "global", "status": "satisfied", "version": "0.13.10", "evidence": object{"provider": "uv"}}
	current := object{"scope": "global", "status": "satisfied", "version": "4.1.0", "evidence": object{"provider": "github:boyter/scc"}}
	missing := object{"scope": "global", "status": "failed", "evidence": object{"provider": "ripgrep-all"}}
	project := object{"scope": "project", "status": "satisfied", "version": "24.0.0", "evidence": object{"provider": "node"}}
	var calls int
	checkToolUpdates([]object{global, current, missing, project}, func(args []string) (string, error) {
		calls++
		switch {
		case slices.Equal(args, []string{"mise", "outdated", "--global", "--bump", "--json", "uv", "github:boyter/scc"}):
			return `{"uv":{"current":"0.13.10","latest":"0.13.12","requested":"0.13.10","bump":"0.13.12"}}`, nil
		case slices.Equal(args, []string{"mise", "outdated", "--no-global", "--bump", "--json", "node"}):
			return "", errors.New("source unavailable")
		default:
			t.Fatalf("unexpected lookup: %v", args)
			return "", nil
		}
	})
	if calls != 2 || global["suggested_version"] != "0.13.12" || global["suggested_request"] != "0.13.12" || current["suggested_version"] != nil ||
		missing["suggested_version"] != nil || project["release_error"] == nil || project["status"] != "satisfied" {
		t.Fatal(global, current, missing, project)
	}
}
