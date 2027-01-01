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
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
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
	if err != nil && cmd.Process == nil {
		return nil, fmt.Errorf("%w: %w", errHCNotStarted, err)
	}
	if ctx.Err() != nil {
		return nil, fmt.Errorf("hc timed out: %w", ctx.Err())
	}
	if err != nil {
		if len(args) >= 2 && args[1] == "send" && (refused(out) || refused(diagnostics.Bytes())) {
			err = errors.Join(errSendRefused, err)
		}
		return nil, fmt.Errorf("hc: %w: %s %s", err, strings.TrimSpace(diagnostics.String()), strings.TrimSpace(string(out)))
	}
	return out, nil
}

var (
	errHCNotStarted = errors.New("hc did not start")
	errSendRefused  = errors.New("hc refused delivery")
)

func refused(raw []byte) bool {
	var response struct {
		Error struct{ Kind string } `json:"error"`
	}
	if json.Unmarshal(raw, &response) != nil {
		return false
	}
	switch response.Error.Kind {
	case "status_mismatch", "blocked", "not_found", "machine_unknown", "invalid_params":
		return true
	}
	return false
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
	Work     string            `json:"cwd,omitempty"`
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

func (t terminal) checkLive() error {
	if t.State != "live" {
		return errors.New("agent terminal is not live")
	}
	return nil
}

var workerName = regexp.MustCompile(`^sdd-[a-f0-9]{24}$`)

const (
	launchLabel = "sdd-launch"
	ownerLabel  = "sdd-owner"
)

// The terminal carries its launch identity across separate SDD CLI invocations.
func launchDigest(worker string, argv []string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(worker+"\x00"+strings.Join(argv, "\x00"))))
}

func (h hcAdapter) current(address string) (terminal, error) {
	return h.lookup(address, "")
}

func (h hcAdapter) lookup(address, worker string) (terminal, error) {
	var t terminal
	target := address
	if target == "" {
		target = worker
	}
	if target == "" {
		return t, errors.New("missing terminal address")
	}
	if err := h.query(&t, commandTimeout, "get", "--", target); err != nil {
		return t, err
	}
	if t.Address == "" || address != "" && t.Address != address || worker != "" && t.Name != worker ||
		!workerName.MatchString(t.Name) || len(t.Argv) == 0 ||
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

func (h hcAdapter) wait(address string, timeout time.Duration, observe bool) (waitResult, error) {
	var w waitResult
	seconds := strconv.FormatFloat(timeout.Seconds(), 'f', -1, 64)
	if err := h.query(&w, timeout+commandTimeout, "wait", "--timeout", seconds, "--", address); err != nil {
		return w, err
	}
	if observe && w.Terminal == address && w.Reason == "timeout" {
		return w, nil
	}
	return w, w.check(address)
}

// WorkerAt verifies live terminal identity even when no Codex hook is enabled.
func WorkerAt(address string) (string, error) {
	t, err := (hcAdapter{runHC}).current(address)
	if err != nil {
		return "", err
	}
	if err := t.checkLive(); err != nil {
		return "", err
	}
	return t.Name, nil
}

func (t terminal) process() (string, []string) {
	if len(t.Argv) >= 4 && t.Argv[0] == "/usr/bin/env" && strings.HasPrefix(t.Argv[1], "SDD_PROCESS_SESSION_ID=") && t.Argv[2] == "SDD_WORKER_ID="+t.Name {
		return strings.TrimPrefix(t.Argv[1], "SDD_PROCESS_SESSION_ID="), t.Argv[3:]
	}
	return "", t.Argv
}

func (h hcAdapter) operate(op, address, message string, timeout time.Duration, call *spec.AgentAction) (any, error) {
	t, err := h.current(address)
	if err != nil {
		return nil, err
	}
	if t.Labels[ownerLabel] == "workflow" {
		return nil, errors.New("use the assigning workflow to manage this worker")
	}
	process, _ := t.process()
	if process == "" || op == "inspect-session" || op == "read-session-result" {
		if call != nil && call.Previous != "" {
			return nil, errors.New("--previous requires an assigned specification worker")
		}
		return h.operateTerminal(t, op, message, timeout)
	}
	if err := call.Before(op, t.Name, address, process, message); err != nil {
		return nil, err
	}
	if op == "send-assignment" {
		message = fmt.Sprintf("SDD %s · %s · %s\n%s\nПередай результат через mise exec -- sdd skill spec report --change %s --assignment %s (JSON в stdin).", call.Change, call.Role, call.Assignment, message, call.Change, call.Assignment)
	}
	start := time.Now()
	result, err := h.operateTerminal(t, op, message, timeout)
	data := map[string]any{"terminal_address": address}
	var kind string
	switch op {
	case "wait-session":
		kind = "wait_finished"
		data["duration_ms"], data["result"], data["ok"] = time.Since(start).Milliseconds(), result, err == nil
	case "send-assignment":
		kind = "assignment_delivered"
	case "interrupt-session":
		kind = "worker_interrupted"
	case "close-session":
		kind = "worker_closed"
	}
	if err == nil || op == "wait-session" {
		if logErr := call.Observed(kind, data); logErr != nil {
			return result, errors.Join(err, fmt.Errorf("recording %s after hc: %w", kind, logErr))
		}
	}
	return result, err
}

func (h hcAdapter) send(t terminal, message string, timeout time.Duration, wait bool) (waitResult, Delivery, error) {
	address := t.Address
	status := t.programState()
	if t.State == "live" && status == "" {
		_, argv := t.process()
		if filepath.Base(argv[0]) != agent.CodexCLI {
			// Other interactive programs may never publish Herdr status.
			wait = false
		} else {
			// A freshly started Codex TUI may not yet accept pasted input.
			deadline := time.Now().Add(timeout)
			ready, err := h.wait(address, timeout, false)
			if err != nil {
				return ready, NotSent, fmt.Errorf("waiting for readiness before delivery: %w", err)
			}
			current, err := h.lookup(address, t.Name)
			if err != nil {
				return ready, NotSent, err
			}
			if !slices.Equal(current.Argv, t.Argv) || current.Labels[ownerLabel] != t.Labels[ownerLabel] {
				return ready, NotSent, errors.New("process changed while waiting for readiness")
			}
			t = current
			status = t.programState()
			if status == "" {
				status = ready.Status
			}
			if status == "" {
				return ready, NotSent, fmt.Errorf("terminal %s did not confirm readiness", address)
			}
			timeout = time.Until(deadline)
			if timeout <= 0 {
				return ready, NotSent, errors.New("readiness wait used the delivery timeout before sending")
			}
		}
	}
	if t.State != "live" || !slices.Contains([]string{"", "idle", "done"}, status) {
		return waitResult{}, NotSent, fmt.Errorf("terminal %s is %s (status %q)", address, t.State, status)
	}
	args := []string{"send"}
	if wait {
		seconds := strconv.FormatFloat(timeout.Seconds(), 'f', -1, 64)
		args = append(args, "--wait", "--timeout", seconds)
		timeout += commandTimeout
	}
	if status == "idle" {
		args = append(args, "--if", "idle")
	}
	var reply struct {
		Turn *uint64    `json:"turn"`
		Wait waitResult `json:"wait"`
	}
	if err := h.query(&reply, timeout, append(args, "--", address, message)...); err != nil {
		if errors.Is(err, errSendRefused) || errors.Is(err, errHCNotStarted) {
			return waitResult{}, NotSent, err
		}
		return waitResult{}, DeliveryUnknown, fmt.Errorf("inspect %s before resending: %w", address, err)
	}
	if wait {
		return reply.Wait, Delivered, reply.Wait.check(address)
	}
	// terminal.send acknowledges the turn that received the text. Whether
	// the program has started working on that turn is a separate observation.
	if reply.Turn == nil {
		return waitResult{}, DeliveryUnknown, fmt.Errorf("hc did not confirm delivery to %s", address)
	}
	return waitResult{Terminal: address, Reason: "sent"}, Delivered, nil
}

func (h hcAdapter) operateTerminal(t terminal, op, message string, timeout time.Duration) (any, error) {
	var err error
	address := t.Address
	status := t.programState()
	switch op {
	case "send-assignment":
		result, _, err := h.send(t, message, timeout, true)
		return result, err
	case "wait-session":
		return h.wait(address, timeout, false)
	case "inspect-session", "read-session-result":
		lines := "200"
		if op == "read-session-result" {
			if status == "working" || status == "blocked" {
				return nil, fmt.Errorf("terminal %s is %s", address, status)
			}
			lines = "10000"
		}
		screen, err := h.read(address, lines)
		return map[string]any{"agent": t, "screen": screen}, err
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

func (h hcAdapter) read(address, lines string) (string, error) {
	out, err := h.run(commandTimeout, "read", "--lines", lines, "--", address)
	return string(out), err
}
