// Package apply coordinates one implementation from its immutable event history.
package apply

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
)

const skill = "sdd-apply"

type object = map[string]any
type failure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *failure) Error() string { return e.Message }
func invalid(msg string, args ...any) error {
	return &failure{"invalid_request", fmt.Sprintf(msg, args...)}
}

func conflict(msg string, args ...any) error { return &failure{"conflict", fmt.Sprintf(msg, args...)} }
func notReady(msg string, args ...any) error { return &failure{"not_ready", fmt.Sprintf(msg, args...)} }
func reconcile(msg string, args ...any) error {
	return &failure{"reconcile", fmt.Sprintf(msg, args...)}
}

func problem(err error) *failure {
	if err == nil {
		return nil
	}
	var f *failure
	if errors.As(err, &f) {
		return f
	}
	return &failure{"external_failed", err.Error()}
}

func blank(v string) bool { return strings.TrimSpace(v) == "" }
func encode(v any) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return data
}

// Inspect keys before unmarshalling: encoding/json otherwise accepts the last
// duplicate, including a different spelling of the same field.
func checkValue(d *json.Decoder, freeKeys bool) error {
	tok, err := d.Token()
	if err != nil {
		return err
	}
	if tok == nil {
		return errors.New("omit absent fields; null is not a value")
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	seen := map[string]bool{}
	for d.More() {
		nextFree := false
		if delim == '{' {
			key, err := d.Token()
			if err != nil {
				return err
			}
			name, ok := key.(string)
			if !ok || blank(name) || seen[name] || !freeKeys && name != strings.ToLower(name) {
				return fmt.Errorf("invalid or duplicate field %q", name)
			}
			seen[name] = true
			nextFree = name == "success"
		}
		if err := checkValue(d, nextFree); err != nil {
			return err
		}
	}
	_, err = d.Token()
	return err
}

func canonical(raw []byte) (json.RawMessage, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '{' || !utf8.Valid(raw) {
		return nil, invalid("expected one UTF-8 JSON object")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := checkValue(d, false); err != nil {
		return nil, invalid("%v", err)
	}
	var fields map[string]any
	d = json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if d.Decode(&fields) != nil || d.Decode(new(any)) != io.EOF {
		return nil, invalid("expected one JSON object")
	}
	for _, name := range []string{"task", "assignment", "action_id", "previous", "role", "lens", "parent_model", "parent_effort"} {
		if value, ok := fields[name]; ok {
			if text, ok := value.(string); !ok || blank(text) {
				return nil, invalid("invalid %s", name)
			}
		}
	}
	return encode(fields), nil
}

type request struct {
	Action     string `json:"action_id"`
	Task       string `json:"task,omitempty"`
	Assignment string `json:"assignment,omitempty"`
}
type input struct {
	request
	Op, Project, Change string
	Raw                 json.RawMessage
}

func decode[T any](raw []byte) (T, error) {
	var v T
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&v); err != nil {
		return v, invalid("%v", err)
	}
	return v, nil
}

func Run(op string, args []string, stdin io.Reader, out, diag io.Writer) int {
	flags := flag.NewFlagSet("sdd skill apply "+op, flag.ContinueOnError)
	flags.SetOutput(diag)
	change := flags.String("change", "", "ID under sdd/changes")
	flags.Usage = func() {
		fmt.Fprintln(diag, "Usage:", flags.Name(), "--change ID < request.json")
		fmt.Fprintln(diag, help[op])
	}
	parseErr := flags.Parse(args)
	if parseErr == flag.ErrHelp {
		return 0
	} else if parseErr != nil || flags.NArg() != 0 || !spec.ValidChange(*change) || help[op] == "" {
		flags.Usage()
		return writeReply(out, diag, nil, nil, invalid("expected valid operation and --change ID"))
	}
	var cmd = input{Op: op, Change: *change}
	var result any
	var ids []int64
	raw, err := io.ReadAll(stdin)
	if err == nil {
		cmd.Raw, err = canonical(raw)
	}
	if err == nil {
		err = json.Unmarshal(cmd.Raw, &cmd.request)
		if err != nil {
			err = invalid("%v", err)
		}
	}
	if err == nil && op != "read" && blank(cmd.Action) {
		err = invalid("action_id required")
	}
	if err == nil {
		cmd.Project, err = os.Getwd()
	}
	if err == nil {
		cmd.Project, err = filepath.EvalSymlinks(cmd.Project)
	}
	if err == nil {
		result, ids, err = cmd.execute()
	}
	return writeReply(out, diag, result, ids, err)
}

func writeReply(out, diag io.Writer, result any, ids []int64, err error) int {
	if ids == nil {
		ids = []int64{}
	}
	reply := object{"ok": err == nil, "event_ids": ids}
	if result != nil {
		reply["result"] = result
	}
	code := 0
	if err != nil {
		f := problem(err)
		reply["error"] = f
		code = 1
		if f.Code == "invalid_request" {
			code = 2
		}
	}
	if err := json.NewEncoder(out).Encode(reply); err != nil {
		fmt.Fprintln(diag, err)
		return 1
	}
	return code
}

var help = map[string]string{
	"start":    "Explicit instruction and action_id. Start a ready plan or resume it in this chat.",
	"read":     "{} for current status or the assigned worker's own instructions and materials. Only the orchestrator may supply {after: event number} to include history.",
	"hold":     "action_id, tasks, reason. Pause affected tasks and descendants.",
	"answer":   "action_id, question, tasks, answer, kind, reason. Clarify, require revision, or authorize another cycle.",
	"sync":     "action_id, assessments. Reconcile a newly checked plan with tasks in the journal.",
	"checks":   "action_id, sources, scope, commands, optional task. Commands may specify report (format: go-json, junit-xml or sdd-json, optional compare). Define full project regression.",
	"prepare":  "action_id, task. Prepare an isolated Git worktree.",
	"assign":   "action_id, task, role, text. Start with sdd-apply.brief-author. For requirements use brief_id, then brief_id and candidate to reuse the approving agent. For tests, assign prepares a separate Git worktree from the candidate.",
	"observe":  "action_id, task, assignment, optional wait_ms or confirmed receipt. Observe the assigned worker.",
	"close":    "action_id, task, assignment, reason. Close a worker. Use lost:true only to revoke an unavailable brief author or requirements reviewer.",
	"report":   "action_id, task, assignment, outcome, text. Submit brief as author, brief_id and findings to review it, candidate and role-specific evidence for implementation. The tests lens reviews missing and newly skipped tests in test_changes, and accounts for mutation outcomes.",
	"run":      "action_id, task, checks, assignment for the executor, optional targets (criterion, command index, suite, test). Run the recorded commands.",
	"mutate":   "Tests reviewer only. action_id, task, assignment, candidate, criterion, command, suite, test, mutation (file, find, replace). Run a control and one mutation in the dedicated review worktree.",
	"confirm":  "action_id, task, run, confirmed, reason, optional evidence. Confirm applicability.",
	"align":    "action_id, task, candidate, optional review_required. After resolving a conflict also supply conflict and reason.",
	"transfer": "action_id, task, candidate, message. Commit checked changes to the local development branch.",
	"accept":   "action_id, commit, results. Assess the final branch against every criterion.",
	"add-task": "action_id, acceptance, reason, addition. Record a correction in the implementation plan.",
	"finish":   "action_id, acceptance. Deliver the checked local branch and results.",
}

func Operations() []string {
	var ops []string
	for op := range help {
		ops = append(ops, op)
	}
	return ops
}
