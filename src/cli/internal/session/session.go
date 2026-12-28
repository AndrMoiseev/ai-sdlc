// Package session manages workers by their Herdr terminal address.
package session

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
)

type launch struct {
	Worker     string         `json:"worker_id"`
	Address    string         `json:"terminal_address,omitempty"`
	Project    string         `json:"project_root"`
	Work       string         `json:"work_dir"`
	Profile    agent.Profile  `json:"selection"`
	Definition map[string]any `json:"definition"`
	Arguments  []string       `json:"launch_arguments"`
}

var plainExecutablePath = regexp.MustCompile(`^[/a-zA-Z0-9_.+-]+$`)

func launchArguments(profile agent.Profile, exe, work string) []string {
	if profile.CLI != agent.CodexCLI {
		if len(profile.Args) > 0 || plainExecutablePath.MatchString(exe) {
			return append([]string{exe}, profile.Args...)
		}
		// Herdr parses a single argument containing shell syntax as a command
		// line. env takes the literal path as argv[1] and execs it with no args.
		return []string{"/usr/bin/env", exe}
	}
	argv := []string{exe, "--no-daemon", "--no-alt-screen", "--cd", work, "--" + profile.Sandbox, "--model", profile.Model}
	if profile.Effort != "" {
		argv = append(argv, "-c", "model_reasoning_effort="+strconv.Quote(profile.Effort))
	}
	return argv
}

func openSession(host hcAdapter, project, cwd, name, parentModel, parentEffort string, call *spec.AgentAction) (*launch, error) {
	profile, definition, err := agent.ReadProfile(project, name, parentModel, parentEffort)
	if err != nil {
		return nil, err
	}
	work, err := filepath.Abs(cwd)
	if err != nil {
		return nil, err
	}
	work, err = filepath.EvalSymlinks(work)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(work)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("working directory required: %s", work)
	}
	parent := os.Getenv("HC_TERMINAL_ID")
	if parent == "" {
		return nil, errors.New("open-session requires the orchestrator's hc terminal (HC_TERMINAL_ID)")
	}
	exe, err := exec.LookPath(profile.CLI)
	if err != nil {
		return nil, fmt.Errorf("profile %q requires %q on PATH: %w", name, profile.CLI, err)
	}
	exe, err = filepath.Abs(exe)
	if err != nil {
		return nil, err
	}
	var nonce [12]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		return nil, err
	}
	s := &launch{Worker: "sdd-" + hex.EncodeToString(nonce[:]), Project: project, Work: work, Profile: profile, Definition: definition}
	argv := launchArguments(profile, exe, work)
	if call != nil && call.Role != "" {
		if err := call.Request(project, s.Worker, profile); err != nil {
			return nil, err
		}
		argv = append([]string{"/usr/bin/env", "SDD_PROCESS_SESSION_ID=" + call.Session, "SDD_WORKER_ID=" + s.Worker}, argv...)
	}
	runArgs := append([]string{"run", "--bg", "--parent", parent, "--name", s.Worker, "--cwd", work,
		"--label", launchLabel + "=" + launchDigest(s.Worker, argv), "--"}, argv...)
	s.Arguments = append([]string{"--json"}, runArgs...)
	var started terminal
	if err = host.query(&started, 45*time.Second, runArgs...); err != nil {
		return s, fmt.Errorf("inspect worker %s before retrying: %w", s.Worker, err)
	}
	if started.Address == "" || started.Name != s.Worker {
		return s, fmt.Errorf("hc did not confirm launch; inspect worker %s before retrying", s.Worker)
	}
	s.Address = started.Address
	t, err := host.current(s.Address)
	if err != nil {
		return s, err
	}
	if t.State != "live" || t.Name != s.Worker || !slices.Equal(t.Argv, argv) {
		return s, fmt.Errorf("unexpected process at %s; inspect before continuing", s.Address)
	}
	if call != nil && call.Role != "" {
		if err := call.Started(s.Address); err != nil {
			return s, fmt.Errorf("worker launched at %s but recording failed: %w", s.Address, err)
		}
	}
	return s, nil
}
