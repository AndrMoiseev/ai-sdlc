package session

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/agent"
)

func TestCodexPermissions(t *testing.T) {
	s := AgentSession{Worker: "sdd-example", Work: "/scratch/work", Profile: agent.SessionProfile{Sandbox: "workspace-write", Model: "selected-model", Effort: "high"}, WritePaths: []string{"/project/audit/raw"}}
	args, err := s.codexArgs()
	if err != nil || !slices.Contains(args, "selected-model") || !slices.Contains(args, `model_reasoning_effort="high"`) || !strings.Contains(strings.Join(args, " "), `"/project/audit/raw"="write"`) {
		t.Fatalf("unexpected Codex launch: %q %v", args, err)
	}
	s.Profile.Sandbox = "read-only"
	if _, err = s.codexArgs(); err == nil {
		t.Fatal("read-only assignment accepted primary writes")
	}
	s.Profile.Model = ""
	s.Profile.Effort = ""
	s.WritePaths = nil
	args, err = s.codexArgs()
	if err != nil || !slices.Equal(args, []string{"--cd", s.Work, "--ask-for-approval", "never", "--sandbox", "read-only"}) {
		t.Fatal(args, err)
	}
}

func put(t *testing.T, path string, value any) {
	t.Helper()
	b, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
}

// A dropped acknowledgement spans CLI processes: reopening real reservations
// and publishing without overwriting an existing file are the behavior under test.
// All Herdr traffic is simulated; no model or terminal process is launched.
func TestExplorerSession(t *testing.T) {
	base, err := canonical(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, "repo")
	dir := filepath.Join(base, "run")
	put(t, filepath.Join(root, ".sdd", "settings.json"), map[string]any{"schema_version": 1, "agent_session": map[string]string{"adapter": "herdr", "sandbox": "workspace-write"}})
	audit := filepath.Join(root, "memory", "tech-debt", "audits", "audit1")
	scope := map[string]any{"project": "project", "work": "audit1", "task": nil}
	basis := map[string]any{"source_paths": []string{root}}
	request := func(id, phase string) string {
		path := filepath.Join(audit, "assignments", id, "request.json")
		put(t, path, map[string]any{"role": "sdd-spec.explorer", "report": "audit1", "phase": phase, "assignment": map[string]any{"kind": "research", "id": id, "scope": scope, "basis": basis, "read_scope": []string{root}, "outputs": []string{filepath.Join(filepath.Dir(path), "result.json")}, "limits": map[string]any{"seconds": 30}, "question": "Where is the owner?"}})
		return path
	}
	first := request("one", "configuration")
	var worker occupant
	prompts := 0
	closes := 0
	inventories := 0
	fake := func(_ time.Duration, args ...string) ([]byte, error) {
		if len(args) < 4 || args[0] != "--session" {
			t.Fatal(args)
		}
		args = args[2:]
		reply := response{}
		switch args[0] + " " + args[1] {
		case "workspace create":
			reply.Type = "workspace_created"
			reply.Root = occupant{Pane: "w1:p1", Terminal: "term1"}
		case "agent start":
			worker = occupant{Name: args[2], Pane: "w1:p1", Terminal: "term1", Kind: "Codex", Status: "idle"}
			reply.Type = "agent_started"
			reply.Agent = worker
		case "agent get", "agent wait":
			reply.Type = "agent_info"
			reply.Agent = worker
		case "agent read":
			return []byte("current screen"), nil
		case "agent prompt":
			prompts++
			if prompts == 1 {
				return nil, errors.New("timeout")
			}
			reply.Type = "agent_prompted"
			reply.Agent = worker
		case "agent send-keys":
			reply.Type = "ok"
			worker.Status = "idle"
		case "pane close":
			closes++
			reply.Type = "ok"
		case "pane list":
			inventories++
			if inventories == 1 {
				return nil, errors.New("lost connection after close")
			}
			reply.Type = "pane_list"
			reply.Panes = []occupant{}
		default:
			t.Fatal(args)
		}
		return json.Marshal(map[string]any{"result": reply})
	}
	host := herdrAdapter{fake}
	s, err := openSession(host, root, dir, first)
	if err != nil || !s.Ready {
		t.Fatal(s, err)
	}
	op := func(action, path string) (any, error) { return operate(host, action, dir, path, time.Second) }
	if _, err = op("send-assignment", first); err == nil {
		t.Fatal("lost acknowledgement treated as success")
	}
	if _, err = op("send-assignment", first); err == nil || prompts != 1 {
		t.Fatal("duplicate submission", err)
	}
	d, err := loadDispatch(dir, root, first)
	if err != nil {
		t.Fatal(err)
	}
	resultPath := filepath.Join(filepath.Dir(first), "result.json")
	for _, invalid := range []string{".", "state.json", "assignments/two", "../other", root} {
		d.request.Assignment.Outputs = []string{resultPath, invalid}
		if _, err := d.writePaths(); err == nil {
			t.Fatalf("granted unauthorized write to %s", invalid)
		}
	}
	d.request.Assignment.Outputs = []string{"raw"}
	if _, err := d.writePaths(); err == nil {
		t.Fatal("omitted authoritative result path")
	}
	result := map[string]any{"assignment_id": "wrong", "role": "sdd-spec.explorer", "report": "audit1", "phase": "configuration", "kind": "research", "scope": scope, "basis": basis, "status": "partial"}
	put(t, d.candidate, result)
	if _, err = op("read-session-result", first); err == nil {
		t.Fatal("accepted stale result")
	}
	result["assignment_id"] = "one"
	put(t, d.candidate, result)
	for i := 0; i < 2; i++ {
		if _, err = op("read-session-result", first); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = op("send-assignment", request("two", "configuration")); err != nil {
		t.Fatal(err)
	}
	if _, err = op("send-assignment", request("three", "evidence")); err == nil {
		t.Fatal("reused worker across phases")
	}
	worker.Status = "working"
	for _, action := range []string{"inspect-session", "interrupt-session", "wait-session"} {
		if _, err = op(action, ""); err != nil {
			t.Fatal(action, err)
		}
	}
	worker.Terminal = "other"
	if _, err = op("close-session", ""); err == nil {
		t.Fatal("closed replaced occupant")
	}
	worker.Terminal = "term1"
	if _, err = op("close-session", ""); err == nil {
		t.Fatal("assumed closure before confirming terminal absence")
	}
	if _, err = op("close-session", ""); err != nil || closes != 1 {
		t.Fatal(err)
	}
	if _, err = op("inspect-session", ""); err == nil {
		t.Fatal("used closed worker")
	}
}
