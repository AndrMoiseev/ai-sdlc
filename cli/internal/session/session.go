package session

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/agent"
)

type AgentSession struct {
	Worker      string               `json:"worker_id"`
	CoreSession string               `json:"hc_session,omitempty"`
	Socket      string               `json:"hc_socket,omitempty"`
	Address     string               `json:"terminal_address,omitempty"`
	Project     string               `json:"project_root"`
	Work        string               `json:"work_dir"`
	Profile     agent.SessionProfile `json:"selection"`
	Arguments   []string             `json:"launch_arguments,omitempty"`
	CodexArgv   []string             `json:"reported_codex_argv,omitempty"`
	Ready       bool                 `json:"ready"`
	Closing     bool                 `json:"closing,omitempty"`
	Closed      bool                 `json:"closed"`
	Report      string               `json:"report,omitempty"`
	Phase       string               `json:"phase,omitempty"`
	Kind        string               `json:"assignment_kind,omitempty"`
	WritePaths  []string             `json:"write_paths,omitempty"`
	LastResult  string               `json:"last_assignment_result,omitempty"`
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

func openSession(host hcAdapter, workingDirectory, dir, request string) (*AgentSession, error) {
	workingDirectory, err := canonical(workingDirectory)
	if err != nil {
		return nil, err
	}
	root, profile, err := agent.SessionSelection(workingDirectory)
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
	s := &AgentSession{Worker: "sdd-" + hex.EncodeToString(nonce[:]), Project: root, Work: workingDirectory, Profile: *profile,
		Report: d.request.Report, Phase: d.request.Phase, Kind: d.request.Assignment.Kind, WritePaths: writes}
	resultsDir := filepath.Join(dir, "work")
	cliArgs, err := s.codexArgs(resultsDir)
	if err != nil {
		return nil, err
	}
	parentTerminal := os.Getenv("HC_TERMINAL_ID")
	if parentTerminal == "" {
		return nil, errors.New("run open-session from the orchestrator's hc terminal (HC_TERMINAL_ID is required)")
	}
	if err = os.Mkdir(dir, 0700); err != nil {
		return nil, fmt.Errorf("a fresh session needs a new directory: %w", err)
	}
	if err = os.Mkdir(resultsDir, 0700); err != nil {
		return nil, err
	}
	return s, host.start(s, dir, parentTerminal, cliArgs)
}
