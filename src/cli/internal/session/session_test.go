package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
)

// Only profile precedence and opening in another working directory need real
// filesystem paths. All Herdr commands and terminal transitions use this fake.
func TestProfileLaunchAndAddressedLifecycle(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	t.Setenv("HOME", home)
	work := filepath.Join(home, "work")
	if err := os.Mkdir(work, 0700); err != nil {
		t.Fatal(err)
	}
	writeProfile := func(root, profile string) {
		t.Helper()
		path := filepath.Join(root, agent.SettingsPath)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		settings := `{"schema_version":1,"subagents":{"profiles":{"sdd-reviewer":` + profile + `}}}`
		if err := os.WriteFile(path, []byte(settings), 0600); err != nil {
			t.Fatal(err)
		}
	}
	writeProfile(project, `{"cli":"codex","model":null,"effort":null}`)
	writeProfile(home, `{"cli":"codex","model":"selected","effort":"high"}`)
	if root, err := agent.ProjectRoot(work); err != nil || root != work {
		t.Fatal("personal settings mistaken for a project", root, err)
	}
	if err := os.WriteFile(filepath.Join(project, "codex"), nil, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", project)
	t.Setenv("HC_TERMINAL_ID", "t1")
	const role = "sdd-apply-legacy.reviewer"
	opts := map[string]any{"parent_model": "parent", "parent_effort": "low"}
	selection, err := agent.Resolve(project, role, opts)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(selection)
	if err != nil {
		t.Fatal(err)
	}
	var recorded map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&recorded); err != nil {
		t.Fatal(err)
	}
	if err := agent.ValidateSelection(recorded, project, role, "herdr"); err != nil {
		t.Fatal(err)
	}
	var worker terminal
	msg := "--read the assignment\nfrom 'file with spaces'"
	calls := map[string]int{}
	wantArgv := []string{filepath.Join(project, "codex"), "--no-daemon", "--no-alt-screen", "--cd", work, "--approve-for-me", "--model", "selected", "-c", `model_reasoning_effort="high"`}
	reportsStatus := true
	host := hcAdapter{func(_ time.Duration, args ...string) ([]byte, error) {
		if args[0] == "read" {
			return []byte("worker reply"), nil
		}
		if args[0] != "--json" {
			t.Fatal(args)
		}
		calls[args[1]]++
		switch args[1] {
		case "run":
			argv := args[slices.Index(args, "--")+1:]
			if !slices.Equal(argv, wantArgv) || args[slices.Index(args, "--parent")+1] != "t1" || args[slices.Index(args, "--cwd")+1] != work {
				t.Fatal(args)
			}
			key, value, _ := strings.Cut(args[slices.Index(args, "--label")+1], "=")
			worker = terminal{Name: args[slices.Index(args, "--name")+1], Address: "t7", Argv: argv, State: "live",
				Labels: map[string]string{key: value}}
		case "get":
		case "send":
			if !reportsStatus {
				if !slices.Equal(args[1:], []string{"send", "--", "t7", msg}) {
					t.Fatal(args)
				}
				return []byte(`{"turn":0}`), nil
			}
			if args[len(args)-1] != msg || !slices.Contains(args, "--if") {
				t.Fatal(args)
			}
			return []byte(`{"wait":{"terminal":"t7","reason":"done","ended":true}}`), nil
		case "wait":
			if reportsStatus && worker.State == "live" {
				worker.Status = &programStatus{State: "idle"}
				return []byte(`{"terminal":"t7","reason":"idle","ended":true}`), nil
			}
			return []byte(`{"terminal":"t7","reason":"timeout","ended":false}`), nil
		case "interrupt":
			return []byte(`{"outcome":"stopped"}`), nil
		case "kill":
			worker.State = "finished"
		default:
			t.Fatal(args)
		}
		return json.Marshal(worker)
	}}
	selected := selection["launch"].(agent.Profile)
	s, err := openSession(host, project, work, selected.Name, "parent", "low", nil)
	if err != nil || s.Address != "t7" || s.Profile.Sandbox != "approve-for-me" || s.Definition["source"] != "user" || !reflect.DeepEqual(s.Definition, selection["definition"]) {
		t.Fatal(s, err)
	}
	for _, op := range []string{"send-assignment", "inspect-session", "read-session-result", "interrupt-session", "close-session", "close-session"} {
		if op == "interrupt-session" {
			worker.Status = &programStatus{State: "working"}
		}
		if _, err := host.operate(op, s.Address, msg, time.Second, nil); err != nil {
			t.Fatal(op, err)
		}
	}
	if _, err := host.operate("wait-session", s.Address, "", time.Second, nil); err == nil {
		t.Fatal("timeout reported success")
	}
	if !reflect.DeepEqual(selected, s.Profile) || calls["send"] != 1 || calls["kill"] != 1 {
		t.Fatal(selected, s.Profile, calls)
	}
	entries, err := os.ReadDir(work)
	if err != nil || len(entries) != 0 {
		t.Fatal("unexpected session files", entries, err)
	}
	worker.Name = "someone-else"
	if _, err := host.operate("close-session", s.Address, "", time.Second, nil); err == nil {
		t.Fatal("closed an unrelated terminal")
	}
	if _, _, err := agent.ReadProfile(project, "unknown", "", ""); err == nil {
		t.Fatal("missing profile")
	}
	// Reuse the profile and the two physical directories above. Simulate
	// a lost launch receipt without launching a real terminal.
	t.Run("recover managed worker by name before dispatch", func(t *testing.T) {
		w := Worker{ID: NewWorkerID(), ProcessSession: "process-1"}
		lostID := w.ID
		var launched terminal
		var sent int
		w.host = &hcAdapter{func(_ time.Duration, args ...string) ([]byte, error) {
			if args[0] == "read" {
				return []byte("ready"), nil
			}
			switch args[1] {
			case "run":
				launched = terminal{State: "live", Address: "t8", Name: args[slices.Index(args, "--name")+1],
					Work: args[slices.Index(args, "--cwd")+1], Argv: args[slices.Index(args, "--")+1:], Labels: map[string]string{}}
				for i, arg := range args {
					if arg == "--label" {
						k, v, _ := strings.Cut(args[i+1], "=")
						launched.Labels[k] = v
					}
				}
				process, argv := launched.process()
				if launched.Name != w.ID || launched.Work != work || process != w.ProcessSession || !slices.Equal(argv, wantArgv) {
					t.Fatal(args)
				}
				if w.ID == lostID {
					return nil, errors.New("lost launch receipt")
				}
				return json.Marshal(launched)
			case "get":
				if args[3] != w.ID && args[3] != launched.Address {
					t.Fatal(args)
				}
				return json.Marshal(launched)
			case "wait":
				launched.Status = &programStatus{State: "idle"}
				return []byte(`{"terminal":"t8","reason":"status","status":"idle","ended":true}`), nil
			case "send":
				sent++
				if !slices.Equal(args, []string{"--json", "send", "--if", "idle", "--", "t8", msg}) {
					t.Fatal("altered assignment or unexpected wait", args)
				}
				return []byte(`{"turn":0,"started":false}`), nil
			}
			t.Fatal(args)
			return nil, nil
		}}
		if _, err := w.Open(project, work, selected); !errors.Is(err, ErrLaunchUnknown) {
			t.Fatal(err)
		}
		if delivery, err := w.Send(msg, time.Second); err == nil || delivery != NotSent {
			t.Fatal("sent without a confirmed address", delivery, err)
		}
		observed, err := w.Observe(0)
		if err != nil || observed.Address != "t8" || observed.Screen != "ready" {
			t.Fatal(observed, err)
		}
		w.Address = observed.Address
		if _, err := w.host.operate("send-assignment", w.Address, msg, time.Second, nil); err == nil {
			t.Fatal("generic command bypassed the owning workflow")
		}
		if delivery, err := w.Send(msg, time.Second); err != nil || delivery != Delivered || sent != 1 {
			t.Fatal(delivery, err, sent)
		}
		w.ID, w.Address = NewWorkerID(), ""
		if address, err := w.Open(project, work, selected); err != nil || address != launched.Address {
			t.Fatal(address, err)
		}
		if _, err := w.Open(project, work, agent.Profile{CLI: "missing"}); err == nil || errors.Is(err, ErrLaunchUnknown) {
			t.Fatal("preparation failure treated as a launch", err)
		}
	})
	// A recorded dispatch must survive an unknown delivery outcome between
	// CLI calls. Reuse the actual test HOME and simulate the hc boundary only.
	t.Run("specification delivery timeout", func(t *testing.T) {
		cwd, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chdir(project); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Chdir(cwd); err != nil {
				t.Error(err)
			}
		})
		t.Setenv("SDD_PROCESS_SESSION_ID", "")
		t.Setenv("SDD_WORKER_ID", "")
		t.Setenv("CODEX_SESSION_ID", "author")
		var out bytes.Buffer
		if spec.Run("start", "dev", []string{"--change", "orders"}, strings.NewReader(`{"assignment":"Prepare the plan."}`), &out, &out, nil) != 0 {
			t.Fatal(out.String())
		}
		root, err := filepath.EvalSymlinks(project)
		if err != nil {
			t.Fatal(err)
		}
		var agentTerminal terminal
		sends := 0
		stub := hcAdapter{func(_ time.Duration, args ...string) ([]byte, error) {
			switch args[1] {
			case "run":
				key, value, _ := strings.Cut(args[slices.Index(args, "--label")+1], "=")
				agentTerminal = terminal{State: "live", Address: "t2", Name: args[slices.Index(args, "--name")+1],
					Argv: args[slices.Index(args, "--")+1:], Labels: map[string]string{key: value}}
			case "get":
			case "wait":
				agentTerminal.Status = &programStatus{State: "idle"}
				return []byte(`{"terminal":"t2","reason":"idle","ended":true}`), nil
			case "send":
				sends++
				if !slices.Contains(args, "--if") || !strings.Contains(args[len(args)-1], "report --change orders --assignment A-1") {
					t.Fatal("missing readiness check or assignment", args)
				}
				return []byte(`{"wait":{"terminal":"t2","reason":"timeout","ended":false}}`), nil
			default:
				t.Fatal(args)
			}
			return json.Marshal(agentTerminal)
		}}
		call := &spec.AgentAction{Role: "sdd-spec.explorer"}
		s, err := openSession(stub, root, root, "sdd-explorer", "parent", "low", call)
		if err != nil {
			t.Fatal(err)
		}
		if session, argv := agentTerminal.process(); session == "" || session != call.Session || filepath.Base(argv[0]) != "codex" {
			t.Fatal(agentTerminal)
		}
		send := &spec.AgentAction{}
		if _, err := stub.operate("send-assignment", s.Address, msg, time.Second, send); err == nil || send.Assignment != "A-1" || send.Delivered || len(send.EventIDs()) != 1 {
			t.Fatal(send, err)
		}
		if _, err := stub.operate("send-assignment", s.Address, msg, time.Second, &spec.AgentAction{}); err == nil || sends != 1 || !strings.Contains(err.Error(), "A-1") {
			t.Fatal("second send despite unknown delivery", sends, err)
		}
	})
	if err := os.Remove(filepath.Join(home, agent.SettingsPath)); err != nil {
		t.Fatal(err)
	}
	if err := agent.ValidateSelection(recorded, project, role, "herdr"); err == nil {
		t.Fatal("accepted stale settings after losing the user profile")
	}
	p, _, err := agent.ReadProfile(project, "sdd-reviewer", "parent", "low")
	if err != nil || p.Model != "parent" || p.Effort != "low" {
		t.Fatal(p, err)
	}
	if _, _, err := agent.ReadProfile(project, "sdd-reviewer", "", ""); err == nil {
		t.Fatal("used an unobserved parent model")
	}

	// Exercise the same launch, PATH lookup and addressed operations for a CLI
	// that publishes no status. The Herdr adapter never starts a real process.
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	wantArgv = []string{filepath.Join(bin, "custom-agent"), "chat", "--label", "team review", "", "*.md"}
	if err := os.WriteFile(wantArgv[0], nil, 0700); err != nil {
		t.Fatal(err)
	}
	writeProfile(project, `{"cli":"custom-agent","args":["chat","--label","team review","","*.md"]}`)
	reportsStatus = false
	s, err = openSession(host, project, work, "sdd-reviewer", "", "", nil)
	if err != nil || s.Profile.CLI != "custom-agent" || !slices.Equal(s.Profile.Args, wantArgv[1:]) || s.Profile.Model != "" || s.Profile.Effort != "" || s.Profile.Sandbox != "" {
		t.Fatal(s, err)
	}
	waits := calls["wait"]
	delivered, err := host.operate("send-assignment", s.Address, msg, time.Second, nil)
	if err != nil || delivered != (waitResult{Terminal: s.Address, Reason: "sent"}) || calls["wait"] != waits {
		t.Fatal(delivered, err)
	}
	if _, err = host.operate("wait-session", s.Address, "", time.Second, nil); err == nil {
		t.Fatal("unobserved completion")
	}
	for _, op := range []string{"inspect-session", "read-session-result", "interrupt-session"} {
		if _, err = host.operate(op, s.Address, "", time.Second, nil); err != nil {
			t.Fatal(op, err)
		}
	}
	worker.Argv = []string{"unrelated"}
	if _, err = host.operate("close-session", s.Address, "", time.Second, nil); err == nil || calls["kill"] != 1 {
		t.Fatal("killed a replaced process")
	}
	worker.Argv = wantArgv
	if _, err = host.operate("close-session", s.Address, "", time.Second, nil); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err = openSession(host, project, work, "sdd-reviewer", "", "", nil); err == nil || !strings.Contains(err.Error(), "custom-agent") || calls["run"] != 2 {
		t.Fatal("missing CLI did not stop launch", err)
	}
}
func TestCustomExecutableWithSpaces(t *testing.T) {
	const exe = "/opt/my tools/agent"
	profile := agent.Profile{CLI: "agent"}
	if got := launchArguments(profile, exe, "/project"); !slices.Equal(got, []string{"/usr/bin/env", exe}) {
		t.Fatal(got)
	}
	profile.Args = []string{"--title", "a b", "", "$label", "*.md"}
	if got := launchArguments(profile, exe, "/project"); !slices.Equal(got, append([]string{exe}, profile.Args...)) {
		t.Fatal(got)
	}
}

func TestInvalidSessionArguments(t *testing.T) {
	for _, tc := range []struct {
		op   string
		args []string
	}{
		{"open-session", []string{}}, {"open-session", []string{"--profile", "review", "--sandbox", "read-only"}},
		{"open-session", []string{"--profile", "review", "--model", "override"}},
		{"open-session", []string{"--profile", "review", "--effort", "high"}},
		{"open-session", []string{"--profile", "review", "--adapter", "other"}},
		{"send-assignment", []string{"t1", " "}}, {"send-assignment", []string{"t1", "two", "args"}},
		{"close-session", []string{"--session-dir", "/tmp"}},
	} {
		var out, diag bytes.Buffer
		if code := Run(tc.op, tc.args, &out, &diag); code != 2 {
			t.Fatalf("%s %v: %d", tc.op, tc.args, code)
		}
	}
}
func TestSessionLookupFailureStopsDelivery(t *testing.T) {
	host := hcAdapter{func(_ time.Duration, args ...string) ([]byte, error) {
		if !slices.Equal(args, []string{"--json", "get", "--", "t7"}) {
			t.Fatal(args)
		}
		return nil, errors.New("hc disconnected")
	}}
	if _, err := host.operate("send-assignment", "t7", "msg", time.Second, nil); err == nil || !strings.Contains(err.Error(), "disconnected") {
		t.Fatal(err)
	}
}
