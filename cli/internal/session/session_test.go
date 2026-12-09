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

func TestProbeOnlyRunsHCVersion(t *testing.T) {
	t.Setenv("PATH", "")
	var calls int
	host := hcAdapter{func(_ *AgentSession, _ time.Duration, args ...string) ([]byte, error) {
		calls++
		if !slices.Equal(args, []string{"--version"}) {
			t.Fatal(args)
		}
		return []byte("hc 0.1.22\n"), nil
	}}
	result, err := host.probe()
	if err != nil || calls != 1 || len(result) != 1 || result["hc"] != "hc 0.1.22" {
		t.Fatal(result, calls, err)
	}
}

func TestCodexPermissions(t *testing.T) {
	const resultsDir = "/scratch/work"
	s := AgentSession{Worker: "sdd-example", Project: "/project", Work: "/project",
		Profile: agent.SessionProfile{Model: "selected-model", Effort: "high"}, WritePaths: []string{"/project/audit/raw"}}
	const profile = `permissions.sdd-example={filesystem={":root"="read","/scratch/work"="write","/project/audit/raw"="write"},network={enabled=false}}`
	for _, tc := range []struct {
		mode string
		args []string
	}{
		{"workspace-write", []string{"--ask-for-approval", "never", "--strict-config", "-c", profile, "-c", `default_permissions="sdd-example"`}},
		{"approve-for-me", []string{"--approve-for-me", "--add-dir", resultsDir}},
		{"danger-full-access", []string{"--ask-for-approval", "never", "--sandbox", "danger-full-access"}},
	} {
		s.Profile.Sandbox = tc.mode
		args, err := s.codexArgs(resultsDir)
		want := append([]string{"--no-daemon", "--cd", s.Work}, tc.args...)
		want = append(want, "--model", "selected-model", "-c", `model_reasoning_effort="high"`)
		if err != nil || !slices.Equal(args, want) {
			t.Fatalf("%s launch: %q %v", tc.mode, args, err)
		}
	}
	s.Profile.Sandbox = "read-only"
	if _, err := s.codexArgs(resultsDir); err == nil {
		t.Fatal("read-only assignment accepted primary writes")
	}
	s.Profile.Model = ""
	s.Profile.Effort = ""
	s.WritePaths = nil
	args, err := s.codexArgs(resultsDir)
	if err != nil || !slices.Equal(args, []string{"--no-daemon", "--cd", s.Work, "--ask-for-approval", "never", "--sandbox", "read-only"}) {
		t.Fatal(args, err)
	}
	s.Profile.Sandbox = ""
	if _, err := s.codexArgs(resultsDir); err == nil {
		t.Fatal("accepted a missing sandbox mode")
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
// All hc traffic is simulated; no model or terminal process is launched.
func TestExplorerSession(t *testing.T) {
	base, err := canonical(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, "repo")
	dir := filepath.Join(base, "run")
	put(t, filepath.Join(root, ".sdd", "settings.json"), map[string]any{"schema_version": 1, "agent_session": map[string]string{"adapter": "hc", "sandbox": "approve-for-me"}})
	exe := "codex"
	if err := os.WriteFile(filepath.Join(base, exe), nil, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", base)
	audit := filepath.Join(root, "memory", "tech-debt", "audits", "audit1")
	scope := map[string]any{"project": "project", "work": "audit1", "task": nil}
	basis := map[string]any{"source_paths": []string{root}}
	request := func(id, phase string) string {
		path := filepath.Join(audit, "assignments", id, "request.json")
		put(t, path, map[string]any{"role": "sdd-spec.explorer", "report": "audit1", "phase": phase, "assignment": map[string]any{"kind": "research", "id": id, "scope": scope, "basis": basis, "read_scope": []string{root}, "outputs": []string{filepath.Join(filepath.Dir(path), "result.json")}, "limits": map[string]any{"seconds": 30}, "question": "Where is the owner?"}})
		return path
	}
	first := request("one", "configuration")
	workingDirectory := filepath.Join(root, "memory")
	var worker terminal
	prompts := 0
	closes := 0
	fake := func(s *AgentSession, _ time.Duration, args ...string) ([]byte, error) {
		if slices.Equal(args, []string{"read", "--lines", "0", "t7"}) {
			return []byte("current screen"), nil
		}
		if len(args) < 3 || args[0] != "--json" {
			t.Fatal(args)
		}
		switch args[1] {
		case "run":
			want := []string{"--json", "run", "--bg", "--parent", "t3", "--name", s.Worker, "--cwd", workingDirectory,
				"--", filepath.Join(base, exe), "--no-daemon", "--cd", workingDirectory, "--approve-for-me",
				"--add-dir", filepath.Join(dir, "work"), "--add-dir", root}
			if !slices.Equal(args, want) {
				t.Fatal(args)
			}
			argv := args[slices.Index(args, "--")+1:]
			worker = terminal{Name: s.Worker, Address: "t7", State: "live", Argv: argv}
			return json.Marshal(map[string]string{"name": worker.Name, "address": "t7", "state": "live"})
		case "get":
			if args[2] != "t7" {
				t.Fatal(args)
			}
			return json.Marshal(worker)
		case "wait":
			if !slices.Equal(args[2:], []string{"--timeout", "0.025", "t7"}) {
				t.Fatal(args)
			}
			return []byte(`{"terminal":"t7","ended":true,"reason":"status","status":"idle"}`), nil
		case "send":
			if len(args) != 7 || !slices.Equal(args[2:6], []string{"--wait", "--timeout", "0.025", "t7"}) || !strings.Contains(args[6], "Saved assignment:") {
				t.Fatal(args)
			}
			prompts++
			if prompts == 1 {
				return []byte(`{"turn":0,"wait":{"terminal":"t7","ended":false,"reason":"timeout"}}`), nil
			}
			return []byte(`{"turn":1,"wait":{"terminal":"t7","ended":true,"reason":"status","status":"done"}}`), nil
		case "interrupt":
			if !slices.Equal(args[2:], []string{"t7"}) {
				t.Fatal(args)
			}
			worker.Status.State = "idle"
			return []byte(`{"key":"esc","outcome":"stopped"}`), nil
		case "kill":
			if !slices.Equal(args[2:], []string{"t7"}) {
				t.Fatal(args)
			}
			closes++
			worker.State = "finished"
			return nil, errors.New("lost connection after kill")
		}
		t.Fatalf("unexpected hc arguments: %q", args)
		return nil, nil
	}
	host := hcAdapter{fake}
	t.Setenv("HC_TERMINAL_ID", "")
	if _, err := openSession(host, workingDirectory, dir, first); err == nil || !strings.Contains(err.Error(), "HC_TERMINAL_ID") {
		t.Fatalf("opening a session without a parent: %v", err)
	}
	t.Setenv("HC_TERMINAL_ID", "t3")
	s, err := openSession(host, workingDirectory, dir, first)
	if err != nil || !s.Ready || s.Work != workingDirectory || s.Project != root {
		t.Fatal(s, err)
	}
	op := func(action, path string) (any, error) { return operate(host, action, dir, path, 25*time.Millisecond) }
	if _, err = op("send-assignment", first); err == nil {
		t.Fatal("lost acknowledgement treated as success")
	}
	if _, err = op("send-assignment", first); err == nil || prompts != 1 {
		t.Fatal("duplicate submission", err)
	}
	if _, err = op("send-assignment", request("two", "configuration")); err == nil || prompts != 1 {
		t.Fatal("submitted new work to an unreported worker with an outstanding assignment", err)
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
	worker.Status = &programStatus{State: "done"}
	if _, err = op("send-assignment", request("three", "evidence")); err == nil {
		t.Fatal("reused worker across phases")
	}
	worker.Status.State = "working"
	for _, action := range []string{"inspect-session", "interrupt-session", "wait-session"} {
		if _, err = op(action, ""); err != nil {
			t.Fatal(action, err)
		}
	}
	worker.Name = "other"
	if _, err = op("close-session", ""); err == nil {
		t.Fatal("closed replaced occupant")
	}
	worker.Name = s.Worker
	if _, err = op("close-session", ""); err == nil {
		t.Fatal("assumed closure without confirmation")
	}
	if _, err = op("close-session", ""); err != nil || closes != 1 {
		t.Fatal(err)
	}
	if _, err = op("inspect-session", ""); err == nil {
		t.Fatal("used closed worker")
	}
	put(t, filepath.Join(workingDirectory, ".sdd", "settings.json"), map[string]int{"schema_version": 1})
	if project, profile, err := agent.SessionSelection(workingDirectory); err != nil || project != workingDirectory || profile != nil {
		t.Fatalf("nested project without a session: %q %+v %v", project, profile, err)
	}
}
