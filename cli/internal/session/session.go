package session

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/agent"
)

type AgentSession struct {
	Worker     string               `json:"worker_id"`
	Server     string               `json:"herdr_session"`
	Pane       string               `json:"pane_id,omitempty"`
	Terminal   string               `json:"terminal_id,omitempty"`
	Project    string               `json:"project_root"`
	Work       string               `json:"work_dir"`
	Profile    agent.SessionProfile `json:"selection"`
	Arguments  []string             `json:"launch_arguments,omitempty"`
	CodexArgv  []string             `json:"reported_codex_argv,omitempty"`
	Ready      bool                 `json:"ready"`
	Closing    bool                 `json:"closing,omitempty"`
	Closed     bool                 `json:"closed"`
	Report     string               `json:"report,omitempty"`
	Phase      string               `json:"phase,omitempty"`
	Kind       string               `json:"assignment_kind,omitempty"`
	WritePaths []string             `json:"write_paths,omitempty"`
}

func canonical(path string) (string, error) {
	p, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(p)
}

func save(dir string, s *AgentSession) error {
	tmp, err := os.CreateTemp(dir, ".session-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(s)
	if err == nil {
		err = tmp.Sync()
	}
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, "session.json"))
}

func openSession(host sessionAdapter, project, dir, request string) (*AgentSession, error) {
	root, err := canonical(project)
	if err != nil {
		return nil, err
	}
	profile, err := agent.SessionSelection(root)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, errors.New("configure the audit explorer with sdd skill setup configure-session first")
	}
	parent, err := canonical(filepath.Dir(dir))
	if err != nil {
		return nil, err
	}
	dir = filepath.Join(parent, filepath.Base(dir))
	d, err := loadDispatch(dir, root, request)
	if err != nil {
		return nil, err
	}
	writes, err := d.writePaths()
	if err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(root, dir)
	if err == nil && (rel == "." || filepath.IsLocal(rel)) {
		return nil, errors.New("session directory must be outside the project")
	}
	var nonce [12]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		return nil, err
	}
	s := &AgentSession{Worker: "sdd-" + hex.EncodeToString(nonce[:]), Project: root, Work: filepath.Join(dir, "work"), Profile: *profile,
		Report: d.request.Report, Phase: d.request.Phase, Kind: d.request.Assignment.Kind, WritePaths: writes}
	cliArgs, err := s.codexArgs()
	if err != nil {
		return nil, err
	}
	if err = os.Mkdir(dir, 0700); err != nil {
		return nil, fmt.Errorf("a fresh session needs a new directory: %w", err)
	}
	if err = os.Mkdir(s.Work, 0700); err != nil {
		return nil, err
	}
	return s, host.start(s, dir, cliArgs)
}

type sessionAdapter interface {
	start(s *AgentSession, dir string, codexArgs []string) error
	current(s *AgentSession) (occupant, error)
	inspect(s *AgentSession, current occupant) (string, error)
	prompt(s *AgentSession, message string, timeout time.Duration) (occupant, error)
	wait(s *AgentSession, timeout time.Duration) (occupant, error)
	interrupt(s *AgentSession) (occupant, error)
	close(s *AgentSession, dir string) error
}
