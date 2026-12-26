package setup

import (
	"errors"
	"slices"
	"testing"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/mise"
)

func TestProjectToolVersionsRequireWorkingBinary(t *testing.T) {
	for _, tc := range []struct {
		provider, request, output string
		pin, satisfied            bool
		use                       []string
	}{
		{"ripgrep", "latest", "ripgrep 16.0.0", false, true, nil},
		{"ripgrep", "16.0.0", "ripgrep 16.0.0", false, false, []string{"--fuzzy", "ripgrep@latest"}},
		{"ripgrep", "latest", " ", false, false, nil},
		{"ripgrep", "latest", "", false, false, nil},
		{"node", "16.0.0", "v16.0.0", true, true, nil},
		{"node", "latest", "v16.0.0", true, false, []string{"--pin", "node@16.0.0"}},
		{"node", "16", "v16.0.0", true, false, []string{"--pin", "node@16.0.0"}},
		{"node", "16.0.0", "v16.1.0", true, false, nil},
	} {
		row := object{"id": tc.provider, "evidence": object{}}
		managed := mise.Binary{Path: "/managed/tool", Provider: tc.provider, Version: "16.0.0", RequestedVersion: tc.request}
		ran := false
		checkProjectVersion(row, "/project", managed, tc.pin, "--version", func(args []string) (string, error) {
			ran = true
			if !slices.Equal(args, []string{"mise", "exec", "--", managed.Path, "--version"}) {
				t.Fatalf("unexpected probe %v", args)
			}
			if tc.output == "" {
				return "", errors.New("cannot execute tool")
			}
			return tc.output, nil
		}, nil)
		if !ran || (row["status"] == "satisfied") != tc.satisfied || row["requested_version"] != tc.request {
			t.Fatalf("%+v: %v", tc, row)
		}
		want := tc.use
		if want != nil {
			want = append([]string{"mise", "use", "--path", "/project"}, want...)
		}
		if !slices.Equal(stringsIn(row["use_command"]), want) {
			t.Fatalf("%+v: %v", tc, row)
		}
	}
}

func TestProjectToolMissingBinary(t *testing.T) {
	for _, tc := range []struct {
		provider, requested string
		pin                 bool
		install, use        []string
	}{
		{"github:boyter/scc", "latest", false, []string{"mise", "install", "github:boyter/scc"}, nil},
		{"node", "22.3.1", true, []string{"mise", "install", "node"}, nil},
		{"node", "", true, nil, nil},
		{"uv", "", false, nil, []string{"mise", "use", "--path", "/project", "--fuzzy", "uv@latest"}},
	} {
		row := object{"evidence": object{}}
		managed := mise.Binary{Provider: tc.provider, RequestedVersion: tc.requested}
		checkProjectVersion(row, "/project", managed, tc.pin, "--version", nil, errors.New("missing"))
		if row["status"] != "failed" || !slices.Equal(stringsIn(row["install_command"]), tc.install) ||
			!slices.Equal(stringsIn(row["use_command"]), tc.use) {
			t.Fatal(tc, row)
		}
	}
}

func TestToolUpdatesRespectInstallationAndScope(t *testing.T) {
	global := object{"scope": "global", "status": "satisfied", "version": "29.0.0", "evidence": object{"provider": "docker-cli"}}
	common := object{"scope": "project", "status": "satisfied", "version": "0.13.10", "requested_version": "latest", "evidence": object{"provider": "uv"}}
	current := object{"scope": "project", "status": "satisfied", "version": "4.1.0", "evidence": object{"provider": "github:boyter/scc"}}
	missing := object{"scope": "project", "status": "failed", "evidence": object{"provider": "ripgrep-all"}}
	node := object{"scope": "project", "status": "satisfied", "version": "24.0.0", "requested_version": "24.0.0", "evidence": object{"provider": "node"}}
	var calls int
	checkToolUpdates([]object{global, common, current, missing, node}, func(args []string) (string, error) {
		calls++
		switch {
		case slices.Equal(args, []string{"mise", "outdated", "--global", "--bump", "--json", "docker-cli"}):
			return "", errors.New("source unavailable")
		case slices.Equal(args, []string{"mise", "outdated", "--no-global", "--bump", "--json", "uv", "github:boyter/scc", "node"}):
			return `{"uv":{"current":"0.13.10","latest":"0.13.12","requested":"latest","bump":"0.13.12"},
				"node":{"current":"24.0.0","latest":"24.1.0","requested":"24.0.0","bump":"24.1.0"}}`, nil
		default:
			t.Fatalf("unexpected lookup: %v", args)
			return "", nil
		}
	})
	if calls != 2 || common["suggested_version"] != "0.13.12" || common["suggested_request"] != nil ||
		current["suggested_version"] != nil || missing["suggested_version"] != nil || node["suggested_request"] != "24.1.0" ||
		global["release_error"] == nil || global["status"] != "satisfied" {
		t.Fatal(global, common, current, missing, node)
	}
}
