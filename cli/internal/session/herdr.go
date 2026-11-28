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
	"strings"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/childprocess"
)

type runner func(timeout time.Duration, argv ...string) ([]byte, error)

func runHerdr(timeout time.Duration, argv ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "herdr", argv...)
	childprocess.Configure(cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("Herdr control command timed out: %w", ctx.Err())
	}
	if err != nil {
		return nil, fmt.Errorf("herdr: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

type occupant struct {
	Name     string `json:"name"`
	Kind     string `json:"agent"`
	Status   string `json:"agent_status"`
	Pane     string `json:"pane_id"`
	Terminal string `json:"terminal_id"`
}

type response struct {
	Type   string     `json:"type"`
	Root   occupant   `json:"root_pane"`
	Agent  occupant   `json:"agent"`
	Agents []occupant `json:"agents"`
	Panes  []occupant `json:"panes"`
	Argv   []string   `json:"argv,omitempty"`
}

func query(run runner, timeout time.Duration, argv ...string) (response, error) {
	var msg struct {
		Result response `json:"result"`
	}
	out, err := run(timeout, argv...)
	if err != nil {
		return response{}, err
	}
	if err = json.Unmarshal(out, &msg); err != nil {
		return response{}, fmt.Errorf("invalid Herdr response: %w", err)
	}
	if msg.Result.Type == "" {
		return response{}, errors.New("missing Herdr result type")
	}
	return msg.Result, nil
}

const commandTimeout = 15 * time.Second

// Probe checks the local executable and the running server without starting a worker.
func Probe() (map[string]string, error) {
	codex, err := exec.LookPath("codex")
	if err != nil {
		return nil, err
	}
	herdr, err := exec.LookPath("herdr")
	if err != nil {
		return nil, err
	}
	reply, err := query(runHerdr, commandTimeout, "agent", "list")
	if err != nil {
		return nil, err
	}
	if reply.Type != "agent_list" || reply.Agents == nil {
		return nil, errors.New("unexpected Herdr agent list")
	}
	return map[string]string{"codex": codex, "herdr": herdr}, nil
}

type herdrAdapter struct{ run runner }

func (h herdrAdapter) start(s *AgentSession, dir string, cliArgs []string) error {
	s.Server = os.Getenv("HERDR_SESSION")
	if s.Server == "" {
		s.Server = "default"
	}
	if err := save(dir, s); err != nil {
		return err
	}
	reply, err := h.query(s, commandTimeout, "workspace", "create", "--cwd", s.Work, "--label", s.Worker, "--no-focus")
	if err != nil {
		return err
	}
	s.Pane, s.Terminal = reply.Root.Pane, reply.Root.Terminal
	if s.Pane == "" || s.Terminal == "" {
		return errors.New("workspace creation did not identify the new pane and terminal; inspect Herdr before retrying")
	}
	args := append([]string{"agent", "start", s.Worker, "--kind", "codex", "--pane", s.Pane, "--"}, cliArgs...)
	s.Arguments = args
	if err = save(dir, s); err != nil {
		return err
	}
	reply, err = h.query(s, 45*time.Second, args...)
	if err != nil {
		return err
	}
	if err = verifyOccupant(s, reply.Agent); err != nil {
		return err
	}
	s.CodexArgv = reply.Argv
	s.Ready = true
	return save(dir, s)
}

func (h herdrAdapter) query(s *AgentSession, timeout time.Duration, argv ...string) (response, error) {
	return query(h.run, timeout, append([]string{"--session", s.Server}, argv...)...)
}

func verifyOccupant(s *AgentSession, a occupant) error {
	if s.Terminal == "" || a.Terminal != s.Terminal || a.Name != s.Worker || !strings.EqualFold(a.Kind, "codex") || a.Pane == "" {
		return errors.New("Herdr occupant differs from the saved Codex launch; reconcile before continuing")
	}
	return nil
}

func (h herdrAdapter) current(s *AgentSession) (occupant, error) {
	reply, err := h.query(s, commandTimeout, "agent", "get", s.Worker)
	if err != nil {
		return occupant{}, err
	}
	return reply.Agent, verifyOccupant(s, reply.Agent)
}

func (h herdrAdapter) inspect(s *AgentSession, current occupant) (string, error) {
	args := []string{"--session", s.Server, "agent", "read", s.Worker, "--source"}
	if current.Status == "idle" || current.Status == "done" {
		args = append(args, "recent-unwrapped", "--lines", "200")
	} else {
		args = append(args, "visible")
	}
	out, err := h.run(commandTimeout, args...)
	return string(out), err
}

func (h herdrAdapter) prompt(s *AgentSession, message string, timeout time.Duration) (occupant, error) {
	reply, err := h.query(s, timeout+commandTimeout, "agent", "prompt", s.Worker, message, "--wait", "--timeout", fmt.Sprint(timeout.Milliseconds()))
	if err != nil {
		return occupant{}, err
	}
	return reply.Agent, verifyOccupant(s, reply.Agent)
}

func (h herdrAdapter) wait(s *AgentSession, timeout time.Duration) (occupant, error) {
	reply, err := h.query(s, timeout+commandTimeout, "agent", "wait", s.Worker, "--timeout", fmt.Sprint(timeout.Milliseconds()))
	if err != nil {
		return occupant{}, err
	}
	return reply.Agent, verifyOccupant(s, reply.Agent)
}

func (h herdrAdapter) interrupt(s *AgentSession) (occupant, error) {
	if _, err := h.query(s, commandTimeout, "agent", "send-keys", s.Worker, "esc"); err != nil {
		return occupant{}, err
	}
	return h.current(s)
}

func (h herdrAdapter) terminalPresent(s *AgentSession) (bool, error) {
	reply, err := h.query(s, commandTimeout, "pane", "list")
	if err != nil {
		return false, err
	}
	if reply.Type != "pane_list" || reply.Panes == nil || s.Terminal == "" {
		return false, errors.New("unable to verify the terminal inventory")
	}
	for _, pane := range reply.Panes {
		if pane.Terminal == "" {
			return false, errors.New("missing terminal identity in pane inventory")
		}
		if pane.Terminal == s.Terminal {
			return true, nil
		}
	}
	return false, nil
}

func (h herdrAdapter) close(s *AgentSession, dir string) error {
	// A prior invocation may have closed the pane and lost its acknowledgement.
	if s.Closing {
		present, err := h.terminalPresent(s)
		if err != nil || !present {
			return err
		}
	}
	current, err := h.current(s)
	if err != nil {
		return err
	}
	s.Closing = true
	if err = save(dir, s); err != nil {
		return err
	}
	if _, err = h.query(s, commandTimeout, "pane", "close", current.Pane); err != nil {
		return err
	}
	present, err := h.terminalPresent(s)
	if err == nil && present {
		return fmt.Errorf("terminal %s is still present", s.Terminal)
	}
	return err
}
