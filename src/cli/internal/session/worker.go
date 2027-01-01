package session

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
)

// Worker binds Herdr operations to the identity recorded by the assigning
// workflow. The workflow owns the message, report route and journal.
type Worker struct {
	ID             string `json:"worker_id"`
	Address        string `json:"address,omitempty"`
	ProcessSession string `json:"process_session_id"`
	host           *hcAdapter
}

func (w Worker) adapter() hcAdapter {
	if w.host != nil {
		return *w.host
	}
	return hcAdapter{runHC}
}

// ErrLaunchUnknown means the worker may exist even without a returned address.
// Recover it by observing its original ID before considering another launch.
var ErrLaunchUnknown = errors.New("worker launch needs reconciliation")

func (w Worker) validate() error {
	if !workerName.MatchString(w.ID) || strings.TrimSpace(w.ProcessSession) == "" || strings.ContainsRune(w.ProcessSession, 0) {
		return errors.New("worker ID and process session are required")
	}
	return nil
}

// Open launches the profile already resolved in project, in the worker's cwd.
// Record the returned address before sending even the first message.
func (w Worker) Open(project, cwd string, profile agent.Profile) (string, error) {
	if err := w.validate(); err != nil {
		return "", err
	}
	if w.Address != "" || !filepath.IsAbs(project) || !filepath.IsAbs(cwd) {
		return "", errors.New("open requires a new worker and absolute project and working directories")
	}
	s, err := prepareLaunch(project, cwd, w.ID, profile)
	if err != nil {
		return "", err
	}
	if err := s.start(w.adapter(), w.ProcessSession, true); err != nil {
		if s.Address == "" && errors.Is(err, errHCNotStarted) {
			return "", err
		}
		return s.Address, fmt.Errorf("%w: %w", ErrLaunchUnknown, err)
	}
	return s.Address, nil
}

func (w Worker) terminal() (terminal, error) {
	if err := w.validate(); err != nil {
		return terminal{}, err
	}
	t, err := w.adapter().lookup(w.Address, w.ID)
	if err != nil {
		return terminal{}, err
	}
	process, _ := t.process()
	if process != w.ProcessSession || t.Labels[ownerLabel] != "workflow" {
		return terminal{}, fmt.Errorf("terminal %s does not belong to the assigned process", t.Address)
	}
	return t, nil
}

func (w Worker) addressed() (terminal, error) {
	if w.Address == "" {
		return terminal{}, errors.New("observe the worker and record its address first")
	}
	return w.terminal()
}

func (w Worker) CheckLive() error {
	t, err := w.addressed()
	if err != nil {
		return err
	}
	return t.checkLive()
}

type Delivery string

const (
	NotSent         Delivery = "not_sent"
	Delivered       Delivery = "delivered"
	DeliveryUnknown Delivery = "unknown"
)

// Send waits for readiness and a delivery receipt only. A lost receipt
// requires reconciliation with the original terminal and the worker's report.
func (w Worker) Send(text string, timeout time.Duration) (Delivery, error) {
	if timeout < time.Millisecond || timeout > 24*time.Hour || strings.TrimSpace(text) == "" || strings.ContainsRune(text, 0) {
		return NotSent, errors.New("send requires assignment text and a timeout between 1ms and 24h")
	}
	t, err := w.addressed()
	if err != nil {
		return NotSent, err
	}
	_, delivery, err := w.adapter().send(t, text, timeout, false)
	return delivery, err
}

type Observation struct {
	Address string `json:"address"`
	State   string `json:"state"`
	Status  string `json:"status,omitempty"`
	Screen  string `json:"screen,omitempty"`
}

// Observe can locate a partially opened worker by name. Subsequent operations
// use its confirmed address. A wait interval expiring is a normal observation.
func (w Worker) Observe(wait time.Duration) (Observation, error) {
	if wait < 0 || wait > 24*time.Hour {
		return Observation{}, errors.New("invalid observation interval")
	}
	t, err := w.terminal()
	if err != nil {
		return Observation{}, err
	}
	w.Address = t.Address
	if wait > 0 && t.State == "live" {
		if _, err := w.adapter().wait(t.Address, wait, true); err != nil {
			return Observation{Address: t.Address}, err
		}
		t, err = w.terminal()
		if err != nil {
			return Observation{}, err
		}
	}
	screen, err := w.adapter().read(t.Address, "200")
	return Observation{Address: t.Address, State: t.State, Status: t.programState(), Screen: screen}, err
}

func (w Worker) Interrupt() error {
	return w.operate("interrupt-session")
}

func (w Worker) Close() error {
	return w.operate("close-session")
}

func (w Worker) operate(op string) error {
	t, err := w.addressed()
	if err != nil {
		return err
	}
	_, err = w.adapter().operateTerminal(t, op, "", 0)
	return err
}
