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

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/agent"
)

// Only profile precedence and opening in another working directory need real
// filesystem paths. All Herdr commands and terminal transitions use this fake.
func TestProfileLaunchAndAddressedLifecycle(t *testing.T) {
	project := t.TempDir()
	work := t.TempDir()
	dir := filepath.Join(project, ".codex", "agents")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	profile := []byte("name='review'\ndescription='reviewer'\ndeveloper_instructions=''\nmodel='selected'\nmodel_reasoning_effort='high'\nsandbox_mode='danger-full-access'\n")
	if err := os.WriteFile(filepath.Join(dir, "example.toml"), profile, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "codex"), nil, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", project)
	codexHome := t.TempDir()
	t.Setenv("CODEX_HOME", codexHome)
	t.Setenv("HC_TERMINAL_ID", "t1")
	userDir := filepath.Join(codexHome, "agents")
	if err := os.Mkdir(userDir, 0700); err != nil {
		t.Fatal(err)
	}
	const inherited = "name='review'\ndescription='user profile'\ndeveloper_instructions=''\n"
	if err := os.WriteFile(filepath.Join(userDir, "review.toml"), []byte(inherited), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(project, ".sdd"), 0700); err != nil {
		t.Fatal(err)
	}
	settings := `{"schema_version":1,"subagents":{"roles":{"sdd-apply.reviewer":"review"}}}`
	if err := os.WriteFile(filepath.Join(project, ".sdd", "settings.json"), []byte(settings), 0600); err != nil {
		t.Fatal(err)
	}
	const role = "sdd-apply.reviewer"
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
				return []byte(`{"sent":true}`), nil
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
	s, err := openSession(host, project, work, selected.Name, "parent", "low")
	if err != nil || s.Address != "t7" || s.Profile.Sandbox != "approve-for-me" {
		t.Fatal(s, err)
	}
	for _, op := range []string{"send-assignment", "inspect-session", "read-session-result", "interrupt-session", "close-session", "close-session"} {
		if op == "interrupt-session" {
			worker.Status = &programStatus{State: "working"}
		}
		if _, err := host.operate(op, s.Address, msg, time.Second); err != nil {
			t.Fatal(op, err)
		}
	}
	if _, err := host.operate("wait-session", s.Address, "", time.Second); err == nil {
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
	if _, err := host.operate("close-session", s.Address, "", time.Second); err == nil {
		t.Fatal("closed an unrelated terminal")
	}
	if _, _, err := agent.ReadProfile(project, "unknown", "", ""); err == nil {
		t.Fatal("missing profile")
	}
	if err := os.Remove(filepath.Join(dir, "example.toml")); err != nil {
		t.Fatal(err)
	}
	if err := agent.ValidateSelection(recorded, project, role, "herdr"); err == nil {
		t.Fatal("accepted stale settings after losing the project profile")
	}
	p, _, err := agent.ReadProfile(project, "review", "parent", "low")
	if err != nil || p.Model != "parent" || p.Effort != "low" {
		t.Fatal(p, err)
	}
	if _, _, err := agent.ReadProfile(project, "review", "", ""); err == nil {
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
	settings = `{"schema_version":1,"subagents":{"roles":{"sdd-apply.reviewer":"review"},"profiles":{"review":{"cli":"custom-agent","args":["chat","--label","team review","","*.md"]}}}}`
	if err := os.WriteFile(filepath.Join(project, ".sdd", "settings.json"), []byte(settings), 0600); err != nil {
		t.Fatal(err)
	}
	reportsStatus = false
	s, err = openSession(host, project, work, "review", "", "")
	if err != nil || s.Profile.CLI != "custom-agent" || !slices.Equal(s.Profile.Args, wantArgv[1:]) || s.Profile.Model != "" || s.Profile.Effort != "" || s.Profile.Sandbox != "" {
		t.Fatal(s, err)
	}
	waits := calls["wait"]
	delivered, err := host.operate("send-assignment", s.Address, msg, time.Second)
	if err != nil || delivered != (waitResult{Terminal: s.Address, Reason: "sent"}) || calls["wait"] != waits {
		t.Fatal(delivered, err)
	}
	if _, err = host.operate("wait-session", s.Address, "", time.Second); err == nil {
		t.Fatal("unobserved completion")
	}
	for _, op := range []string{"inspect-session", "read-session-result", "interrupt-session"} {
		if _, err = host.operate(op, s.Address, "", time.Second); err != nil {
			t.Fatal(op, err)
		}
	}
	worker.Argv = []string{"unrelated"}
	if _, err = host.operate("close-session", s.Address, "", time.Second); err == nil || calls["kill"] != 1 {
		t.Fatal("killed a replaced process")
	}
	worker.Argv = wantArgv
	if _, err = host.operate("close-session", s.Address, "", time.Second); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err = openSession(host, project, work, "review", "", ""); err == nil || !strings.Contains(err.Error(), "custom-agent") || calls["run"] != 2 {
		t.Fatal("missing CLI did not stop launch", err)
	}
}
func TestCustomExecutableWithSpaces(t *testing.T) {
	const exe = "/opt/my tools/agent"
	profile := agent.Profile{Command: agent.Command{CLI: "agent"}}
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
	if _, err := host.operate("send-assignment", "t7", "msg", time.Second); err == nil || !strings.Contains(err.Error(), "disconnected") {
		t.Fatal(err)
	}
}
