package session

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"
)

const usage = "sdd session open|send|wait|inspect|interrupt|close|result --session-dir DIR [--project-root DIR] [--request FILE] [--timeout DURATION]"

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprintln(stdout, usage)
		if len(args) == 0 {
			return 2
		}
		return 0
	}
	op := args[0]
	flags := flag.NewFlagSet("session "+op, flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("session-dir", "", "Dedicated external session directory (new for open)")
	var project, request string
	timeout := 30 * time.Second
	switch op {
	case "open":
		flags.StringVar(&project, "project-root", "", "Original project root")
		flags.StringVar(&request, "request", "", "Saved initial audit assignment")
	case "send", "result":
		flags.StringVar(&request, "request", "", "Saved audit assignment")
	case "wait", "inspect", "interrupt", "close":
	default:
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if op == "send" || op == "wait" {
		flags.DurationVar(&timeout, "timeout", timeout, "Herdr wait interval")
	}
	if err := flags.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || *dir == "" || (op == "open" && project == "") || ((op == "open" || op == "send" || op == "result") && request == "") || timeout < time.Millisecond || timeout > 24*time.Hour {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	path, err := filepath.Abs(*dir)
	var result any
	if err == nil {
		if op == "open" {
			result, err = openSession(herdrAdapter{runHerdr}, project, path, request)
		} else {
			result, err = operate(herdrAdapter{runHerdr}, op, path, request, timeout)
		}
	}
	msg := map[string]any{"ok": err == nil, "result": result}
	if err != nil {
		msg["message"] = err.Error()
	}
	if e := json.NewEncoder(stdout).Encode(msg); e != nil {
		fmt.Fprintln(stderr, e)
		return 1
	}
	if err != nil {
		return 1
	}
	return 0
}

func operate(host sessionAdapter, op, dir, request string, timeout time.Duration) (any, error) {
	dir, err := canonical(dir)
	if err != nil {
		return nil, err
	}
	if op == "send" || op == "close" {
		lock := filepath.Join(dir, "dispatch.lock")
		if err := exclusive(lock, []byte(fmt.Sprint(os.Getpid()))); err != nil {
			return nil, fmt.Errorf("session control is reserved; inspect the owner before recovery: %w", err)
		}
		defer os.Remove(lock)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "session.json"))
	if err != nil {
		return nil, err
	}
	var s AgentSession
	if err = json.Unmarshal(raw, &s); err != nil {
		return nil, err
	}
	if s.Worker == "" || s.Server == "" || s.Work != filepath.Join(dir, "work") || s.Profile.Adapter != "herdr" {
		return nil, errors.New("invalid session record")
	}
	var d dispatch
	if op == "send" || op == "result" {
		d, err = loadDispatch(dir, s.Project, request)
		if err != nil {
			return nil, err
		}
		if op == "result" {
			return d.result()
		}
	}
	if s.Closed {
		if op == "close" {
			return s, nil
		}
		return nil, errors.New("session already closed")
	}
	if op == "close" {
		if err := host.close(&s, dir); err != nil {
			return nil, err
		}
		s.Closing, s.Closed = false, true
		return s, save(dir, &s)
	}
	if s.Closing && op != "inspect" {
		return nil, errors.New("session closure is pending; reconcile with close")
	}
	current, err := host.current(&s)
	if err != nil {
		return nil, err
	}
	switch op {
	case "inspect":
		out, err := host.inspect(&s, current)
		return map[string]any{"agent": current, "screen": out}, err
	case "send":
		if !slices.Contains([]string{"idle", "done"}, current.Status) {
			return nil, fmt.Errorf("worker is %s; inspect before assigning work", current.Status)
		}
		a := d.request
		if s.Report != "" && (s.Report != a.Report || s.Kind != a.Assignment.Kind || s.Phase != a.Phase) {
			return nil, errors.New("a different report, phase or assignment kind requires a fresh session")
		}
		writes, err := d.writePaths()
		if err != nil {
			return nil, err
		}
		if !slices.Equal(writes, s.WritePaths) {
			return nil, errors.New("changed writable outputs require a fresh session")
		}
		s.Report, s.Phase, s.Kind, s.Ready = a.Report, a.Phase, a.Assignment.Kind, true
		if err = save(dir, &s); err != nil {
			return nil, err
		}
		return d.send(host, &s, timeout)
	case "wait":
		return host.wait(&s, timeout)
	case "interrupt":
		if current.Status != "working" {
			return nil, fmt.Errorf("interrupt requires a working Codex session; got %s", current.Status)
		}
		return host.interrupt(&s)

	}
	return nil, errors.New("unknown session operation")
}
