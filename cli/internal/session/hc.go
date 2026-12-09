// Package session runs independent Codex sessions for the SDD orchestrator.
package session

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/childprocess"
)

const commandTimeout = 15 * time.Second

type hcAdapter struct {
	run func(s *AgentSession, timeout time.Duration, args ...string) ([]byte, error)
}

func runHC(s *AgentSession, timeout time.Duration, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "hc", args...)
	if s != nil {
		cmd.Env = append(os.Environ(), "HC_SESSION="+s.CoreSession, "HC_SOCKET="+s.Socket)
	}
	childprocess.Configure(cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("hc command timed out: %w", ctx.Err())
	}
	if err != nil {
		return nil, fmt.Errorf("hc: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// Probe runs only the version command, which also works with the core stopped.
func Probe() (map[string]string, error) { return (hcAdapter{runHC}).probe() }

func (h hcAdapter) probe() (map[string]string, error) {
	out, err := h.run(nil, commandTimeout, "--version")
	if err != nil {
		return nil, err
	}
	return map[string]string{"hc": strings.TrimSpace(string(out))}, nil
}

func (h hcAdapter) query(s *AgentSession, result any, timeout time.Duration, args ...string) error {
	out, err := h.run(s, timeout, append([]string{"--json"}, args...)...)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(out, result); err != nil {
		return fmt.Errorf("invalid hc %s response: %w", args[0], err)
	}
	return nil
}

// hc run returns a summary. hc get and hc kill return the full terminal.
type terminal struct {
	Address  string         `json:"address"`
	Name     string         `json:"name"`
	State    string         `json:"state"`
	Argv     []string       `json:"argv"`
	Status   *programStatus `json:"status"`
	ExitCode *int           `json:"exit_code,omitempty"`
	Reason   string         `json:"reason,omitempty"`
}

type programStatus struct {
	State string `json:"state"`
}

func (t terminal) programState() string {
	if t.Status == nil {
		return ""
	}
	return t.Status.State
}

func (h hcAdapter) start(s *AgentSession, dir, parentTerminal string, cliArgs []string) error {
	// An absolute executable also bypasses hc's lookup of user-defined templates.
	codex, err := exec.LookPath("codex")
	if err != nil {
		return err
	}
	s.CoreSession, s.Socket = os.Getenv("HC_SESSION"), os.Getenv("HC_SOCKET")
	s.Arguments = append([]string{"--json", "run", "--bg", "--parent", parentTerminal, "--name", s.Worker, "--cwd", s.Work, "--", codex}, cliArgs...)
	if err := save(dir, s); err != nil {
		return err
	}
	out, err := h.run(s, 45*time.Second, s.Arguments...)
	if err != nil {
		return err
	}
	var launch struct{ Address, Name string }
	if err := json.Unmarshal(out, &launch); err != nil || launch.Address == "" || launch.Name != s.Worker {
		return fmt.Errorf("hc run did not confirm the new terminal; inspect worker %s before retrying", s.Worker)
	}
	s.Address = launch.Address
	if err := save(dir, s); err != nil {
		return err
	}
	t, err := h.current(s)
	if err != nil {
		return err
	}
	if t.State != "live" {
		return fmt.Errorf("Codex exited at startup in terminal %s (%s); inspect its screen", t.Address, t.Reason)
	}
	return save(dir, s)
}

func (s *AgentSession) verify(t terminal) error {
	separator := slices.Index(s.Arguments, "--")
	if t.Address == "" || (s.Address != "" && t.Address != s.Address) || t.Name != s.Worker ||
		separator < 0 || len(t.Argv) == 0 || !slices.Equal(t.Argv, s.Arguments[separator+1:]) ||
		(t.State != "live" && t.State != "finished") {
		return errors.New("hc terminal differs from the recorded Codex launch; inspect before continuing")
	}
	return nil
}

func (h hcAdapter) current(s *AgentSession) (terminal, error) {
	var t terminal
	target := s.Address
	if target == "" {
		target = s.Worker // Recover the address if the launch acknowledgement was lost.
	}
	if err := h.query(s, &t, commandTimeout, "get", target); err != nil {
		return t, err
	}
	if err := s.verify(t); err != nil {
		return t, err
	}
	s.Address = t.Address
	if t.State == "live" {
		s.CodexArgv, s.Ready = t.Argv, true
	}
	return t, nil
}

func (h hcAdapter) inspect(s *AgentSession, t terminal) (string, error) {
	lines := "0"
	if slices.Contains([]string{"done", "idle"}, t.programState()) || t.State == "finished" {
		lines = "200"
	}
	out, err := h.run(s, commandTimeout, "read", "--lines", lines, t.Address)
	return string(out), err
}

type waitResult struct {
	Terminal string `json:"terminal"`
	Reason   string `json:"reason"`
	Ended    bool   `json:"ended"`
	Status   string `json:"status,omitempty"`
}

func (w waitResult) check(address string) error {
	if w.Terminal != address || w.Reason == "" {
		return errors.New("hc did not identify the wait outcome for this terminal")
	}
	if !w.Ended {
		return fmt.Errorf("hc wait on %s returned %s; inspect before continuing", address, w.Reason)
	}
	return nil
}

func (h hcAdapter) prompt(s *AgentSession, message string, timeout time.Duration) (waitResult, error) {
	var reply struct{ Wait waitResult }
	err := h.query(s, &reply, timeout+commandTimeout, "send", "--wait", "--timeout",
		strconv.FormatFloat(timeout.Seconds(), 'f', -1, 64), s.Address, message)
	if err != nil {
		return reply.Wait, err
	}
	return reply.Wait, reply.Wait.check(s.Address)
}

func (h hcAdapter) wait(s *AgentSession, timeout time.Duration) (waitResult, error) {
	var reply waitResult
	err := h.query(s, &reply, timeout+commandTimeout, "wait", "--timeout",
		strconv.FormatFloat(timeout.Seconds(), 'f', -1, 64), s.Address)
	if err != nil {
		return reply, err
	}
	return reply, reply.check(s.Address)
}

func (h hcAdapter) interrupt(s *AgentSession) (any, error) {
	var reply struct {
		Outcome string `json:"outcome"`
		Key     string `json:"key"`
	}
	if err := h.query(s, &reply, commandTimeout, "interrupt", s.Address); err != nil {
		return nil, err
	}
	if reply.Outcome != "stopped" && reply.Outcome != "exited" {
		return reply, fmt.Errorf("hc could not confirm interruption of %s (outcome %q); inspect the terminal", s.Address, reply.Outcome)
	}
	return reply, nil
}

func (h hcAdapter) close(s *AgentSession, dir string) error {
	t, err := h.current(s)
	if err != nil {
		var exit *exec.ExitError
		// hc retains finished terminals for a limited time. Only accept not_found
		// after a previously verified kill was attempted against this address.
		if s.Closing && s.Address != "" && errors.As(err, &exit) && exit.ExitCode() == 3 {
			return nil
		}
		return err
	}
	if t.State == "finished" {
		return nil
	}
	s.Closing = true
	if err := save(dir, s); err != nil {
		return err
	}
	var killed terminal
	if err := h.query(s, &killed, commandTimeout, "kill", t.Address); err != nil {
		return err
	}
	if err := s.verify(killed); err != nil {
		return err
	}
	if killed.State != "finished" {
		return fmt.Errorf("hc terminal %s is still live", t.Address)
	}
	return nil
}
