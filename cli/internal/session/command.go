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

func Run(op string, args []string, stdout, stderr io.Writer) int {
	usage := "Usage: sdd skill architect " + op + " --session-dir DIR"
	flags := flag.NewFlagSet("sdd skill architect "+op, flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("session-dir", "", "Dedicated external session directory (new for open-session)")
	var request string
	timeout := 30 * time.Second
	switch op {
	case "open-session":
		flags.StringVar(&request, "request", "", "Saved initial audit assignment")
	case "send-assignment", "read-session-result":
		flags.StringVar(&request, "request", "", "Saved audit assignment")
	case "wait-session", "inspect-session", "interrupt-session", "close-session":
	default:
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if op == "send-assignment" || op == "wait-session" {
		flags.DurationVar(&timeout, "timeout", timeout, "hc wait interval")
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || *dir == "" || (flags.Lookup("request") != nil && request == "") || timeout < time.Millisecond || timeout > 24*time.Hour {
		flags.Usage()
		return 2
	}
	path, err := filepath.Abs(*dir)
	var result any
	if err == nil {
		if op == "open-session" {
			result, err = openSession(hcAdapter{runHC}, ".", path, request)
		} else {
			result, err = operate(hcAdapter{runHC}, op, path, request, timeout)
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

func operate(host hcAdapter, op, dir, request string, timeout time.Duration) (any, error) {
	dir, err := canonical(dir)
	if err != nil {
		return nil, err
	}
	if op == "send-assignment" || op == "close-session" {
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
	if s.Worker == "" || !filepath.IsAbs(s.Project) || !filepath.IsAbs(s.Work) || s.Profile.Adapter != "hc" {
		return nil, errors.New("invalid session record")
	}
	var d dispatch
	if op == "send-assignment" || op == "read-session-result" {
		d, err = loadDispatch(dir, s.Project, request)
		if err != nil {
			return nil, err
		}
		if op == "read-session-result" {
			return d.result()
		}
	}
	if s.Closed {
		if op == "close-session" {
			return s, nil
		}
		return nil, errors.New("session already closed")
	}
	if op == "close-session" {
		if err := host.close(&s, dir); err != nil {
			return nil, err
		}
		s.Closing, s.Closed = false, true
		return s, save(dir, &s)
	}
	if s.Closing && op != "inspect-session" {
		return nil, errors.New("session closure is pending; reconcile with close")
	}
	current, err := host.current(&s)
	if err != nil {
		return nil, err
	}
	status := current.programState()
	switch op {
	case "inspect-session":
		out, err := host.inspect(&s, current)
		return map[string]any{"agent": current, "screen": out}, err
	case "send-assignment":
		if current.State != "live" || !slices.Contains([]string{"", "idle", "done"}, status) {
			return nil, fmt.Errorf("worker is %s (status %q); inspect before assigning work", current.State, status)
		}
		if status == "" && s.LastResult != "" {
			info, err := os.Lstat(s.LastResult)
			if err != nil || !info.Mode().IsRegular() {
				return nil, fmt.Errorf("worker reports no status; confirm the previous assignment result at %s", s.LastResult)
			}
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
		return d.send(host, &s, dir, timeout)
	case "wait-session":
		return host.wait(&s, timeout)
	case "interrupt-session":
		if current.State != "live" || (status != "" && status != "working") {
			return nil, fmt.Errorf("cannot interrupt a %s terminal with status %q", current.State, status)
		}
		return host.interrupt(&s)
	}
	return nil, errors.New("unknown session operation")
}
