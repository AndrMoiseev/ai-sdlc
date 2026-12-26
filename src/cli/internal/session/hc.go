package session

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/childprocess"
)

const commandTimeout = 15 * time.Second

type hcAdapter struct {
	run func(timeout time.Duration, args ...string) ([]byte, error)
}

func runHC(timeout time.Duration, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "hc", args...)
	childprocess.Configure(cmd)
	var diagnostics bytes.Buffer
	cmd.Stderr = &diagnostics
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("hc timed out: %w", ctx.Err())
	}
	if err != nil {
		return nil, fmt.Errorf("hc: %w: %s %s", err, strings.TrimSpace(diagnostics.String()), strings.TrimSpace(string(out)))
	}
	return out, nil
}

func (h hcAdapter) query(result any, timeout time.Duration, args ...string) error {
	out, err := h.run(timeout, append([]string{"--json"}, args...)...)
	if err != nil {
		return err
	}
	if err = json.Unmarshal(out, result); err != nil {
		return fmt.Errorf("invalid hc %s response: %w", args[0], err)
	}
	return nil
}

type terminal struct {
	Address  string            `json:"address"`
	Name     string            `json:"name"`
	State    string            `json:"state"`
	Argv     []string          `json:"argv"`
	Labels   map[string]string `json:"labels"`
	Status   *programStatus    `json:"status"`
	ExitCode *int              `json:"exit_code,omitempty"`
	Reason   string            `json:"reason,omitempty"`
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

var workerName = regexp.MustCompile(`^sdd-[a-f0-9]{24}$`)

const launchLabel = "sdd-launch"

// The terminal carries its launch identity across separate SDD CLI invocations.
func launchDigest(worker string, argv []string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(worker+"\x00"+strings.Join(argv, "\x00"))))
}

func (h hcAdapter) current(address string) (terminal, error) {
	var t terminal
	if err := h.query(&t, commandTimeout, "get", "--", address); err != nil {
		return t, err
	}
	if t.Address != address || !workerName.MatchString(t.Name) || len(t.Argv) == 0 ||
		t.Labels[launchLabel] != launchDigest(t.Name, t.Argv) ||
		(t.State != "live" && t.State != "finished") {
		return t, errors.New("address does not identify the launched SDD terminal")
	}
	return t, nil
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

func (h hcAdapter) wait(address string, timeout time.Duration) (waitResult, error) {
	var w waitResult
	seconds := strconv.FormatFloat(timeout.Seconds(), 'f', -1, 64)
	if err := h.query(&w, timeout+commandTimeout, "wait", "--timeout", seconds, "--", address); err != nil {
		return w, err
	}
	return w, w.check(address)
}

func (h hcAdapter) operate(op, address, message string, timeout time.Duration) (any, error) {
	t, err := h.current(address)
	if err != nil {
		return nil, err
	}
	status := t.programState()
	switch op {
	case "send-assignment":
		if t.State == "live" && status == "" {
			if filepath.Base(t.Argv[0]) != agent.CodexCLI {
				// An interactive CLI may never publish Herdr status. A successful send
				// acknowledges delivery; the workflow can inspect its assigned output.
				var receipt json.RawMessage
				if err := h.query(&receipt, timeout, "send", "--", address, message); err != nil {
					return nil, fmt.Errorf("inspect %s before resending: %w", address, err)
				}
				return waitResult{Terminal: address, Reason: "sent"}, nil
			}
			// A freshly started Codex TUI may not yet accept pasted input.
			deadline := time.Now().Add(timeout)
			ready, err := h.wait(address, timeout)
			if err != nil {
				return ready, fmt.Errorf("waiting for readiness before delivery: %w", err)
			}
			t, err = h.current(address)
			if err != nil {
				return nil, err
			}
			status = t.programState()
			if status == "" {
				status = ready.Status
			}
			timeout = time.Until(deadline)
			if timeout <= 0 {
				return ready, errors.New("readiness wait used the delivery timeout before sending")
			}
		}
		if t.State != "live" || !slices.Contains([]string{"", "idle", "done"}, status) {
			return nil, fmt.Errorf("terminal %s is %s (status %q)", address, t.State, status)
		}
		seconds := strconv.FormatFloat(timeout.Seconds(), 'f', -1, 64)
		args := []string{"send", "--wait", "--timeout", seconds}
		if status == "idle" {
			args = append(args, "--if", "idle")
		}
		var reply struct {
			Wait waitResult `json:"wait"`
		}
		if err = h.query(&reply, timeout+commandTimeout, append(args, "--", address, message)...); err != nil {
			return nil, fmt.Errorf("inspect %s before resending: %w", address, err)
		}
		return reply.Wait, reply.Wait.check(address)
	case "wait-session":
		return h.wait(address, timeout)
	case "inspect-session", "read-session-result":
		lines := "200"
		if op == "read-session-result" {
			if status == "working" || status == "blocked" {
				return nil, fmt.Errorf("terminal %s is %s", address, status)
			}
			lines = "10000"
		}
		out, err := h.run(commandTimeout, "read", "--lines", lines, "--", address)
		return map[string]any{"agent": t, "screen": string(out)}, err
	case "interrupt-session":
		if t.State != "live" || (status != "" && status != "working") {
			return nil, fmt.Errorf("cannot interrupt %s (status %q)", t.State, status)
		}
		var reply struct {
			Outcome string `json:"outcome"`
			Key     string `json:"key"`
		}
		if err = h.query(&reply, commandTimeout, "interrupt", "--", address); err != nil {
			return nil, err
		}
		if reply.Outcome != "stopped" && reply.Outcome != "exited" {
			return reply, fmt.Errorf("unconfirmed interrupt: %s", reply.Outcome)
		}
		return reply, nil
	case "close-session":
		if t.State == "finished" {
			return t, nil
		}
		var killed terminal
		if err = h.query(&killed, commandTimeout, "kill", "--", address); err != nil {
			return nil, err
		}
		if killed.Address != address || killed.Name != t.Name || !slices.Equal(killed.Argv, t.Argv) || killed.State != "finished" {
			return nil, fmt.Errorf("hc did not confirm closure of %s", address)
		}
		return killed, nil
	}
	return nil, errors.New("unknown session operation")
}
