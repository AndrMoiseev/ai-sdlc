package apply

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/childprocess"
)

type checkList struct {
	Action   string         `json:"action_id"`
	Task     string         `json:"task,omitempty"`
	Sources  []string       `json:"sources"`
	Scope    string         `json:"scope"`
	Commands []checkCommand `json:"commands"`
}
type checkCommand struct {
	Argv       []string                   `json:"argv"`
	Cwd        string                     `json:"cwd"`
	Conditions []string                   `json:"conditions"`
	Success    map[string]json.RawMessage `json:"success"`
	Report     *testReport                `json:"report,omitempty"`
}

func (list checkList) validate() error {
	if len(list.Sources) == 0 || blank(list.Scope) || len(list.Commands) == 0 {
		return invalid("regression requires sources, scope and commands")
	}
	for _, source := range list.Sources {
		if blank(source) {
			return invalid("empty source")
		}
	}
	for i, cmd := range list.Commands {
		if len(cmd.Argv) == 0 || blank(cmd.Argv[0]) || !filepath.IsLocal(cmd.Cwd) || cmd.Conditions == nil || cmd.Success == nil {
			return invalid("command %d requires argv, local cwd, conditions and success", i)
		}
		if cmd.Report != nil {
			if len(cmd.Success) != 0 {
				return invalid("command %d cannot combine test reports with success predicates", i)
			}
			switch cmd.Report.Format {
			case "go-json", "sdd-json", "junit-xml":
			default:
				return invalid("command %d: unknown test report format %q", i, cmd.Report.Format)
			}
		}
		for _, a := range cmd.Argv {
			if strings.ContainsRune(a, 0) {
				return invalid("NUL in argument")
			}
		}
		for _, cond := range cmd.Conditions {
			if blank(cond) {
				return invalid("empty condition")
			}
		}
		for k, v := range cmd.Success {
			if blank(k) || len(v) == 0 || v[0] == '{' || v[0] == '[' || string(v) == "null" {
				return invalid("expected a scalar value for %q", k)
			}
		}
	}
	return nil
}

func (c *command) defineChecks(t *task) (any, error) {
	list, err := decode[checkList](c.Raw)
	if err != nil {
		return nil, err
	}
	if t != nil && (t.Commit != "" || t.Retired) {
		return nil, conflict("checks apply to unfinished tasks only")
	}
	if err = list.validate(); err != nil {
		return nil, err
	}
	for _, p := range c.actions {
		if !p.Done && (t == nil || t.ID == p.Task) {
			return nil, reconcile("finish pending %s first", p.Op)
		}
	}
	return c.finish("checks_defined", list, nil)
}

func (cmd checkCommand) directory(tree string) (string, error) {
	if !filepath.IsLocal(cmd.Cwd) {
		return "", invalid("non-local directory")
	}
	dir, err := filepath.EvalSymlinks(filepath.Join(tree, cmd.Cwd))
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(tree, dir)
	if err != nil || !filepath.IsLocal(rel) {
		return "", invalid("working directory outside task tree")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", invalid("not a directory")
	}
	return dir, nil
}

type commandResult struct {
	Run         int64        `json:"run"`
	Candidate   int64        `json:"candidate"`
	Index       int          `json:"index"`
	Argv        []string     `json:"argv"`
	Cwd         string       `json:"cwd"`
	Started     time.Time    `json:"started_at"`
	Outcome     string       `json:"outcome,omitempty"`
	Exit        *int         `json:"exit_code,omitempty"`
	Evidence    string       `json:"evidence,omitempty"`
	Conditions  []string     `json:"conditions"`
	Passed      bool         `json:"passed"`
	Tests       []testResult `json:"-"` // In memory only. The journal stores the selected evidence.
	ReportError string       `json:"report_error,omitempty"`
}
type runResult struct {
	Run       int64           `json:"run"`
	Candidate int64           `json:"candidate"`
	Checks    int64           `json:"checks"`
	Commands  []commandResult `json:"commands"`
	Tests     []testSummary   `json:"tests,omitempty"`
	Passed    bool            `json:"passed"`
	finished  bool
}
type confirmation struct {
	Action    string     `json:"action_id"`
	Task      string     `json:"task"`
	Run       int64      `json:"run"`
	Confirmed bool       `json:"confirmed"`
	Reason    string     `json:"reason"`
	Evidence  []evidence `json:"evidence,omitempty"`
}

// For ordinary output keep only a short diagnostic
// tail. Structured predicates and test reports require the complete output.
type capture struct {
	limit     int
	data      []byte
	truncated bool
	complete  bool
}

func (b *capture) Write(p []byte) (int, error) {
	n := len(p)
	if b.complete && (b.truncated || n > b.limit-len(b.data)) {
		b.truncated = true
		return n, nil
	}
	if n >= b.limit {
		b.truncated = b.truncated || n > b.limit || len(b.data) > 0
		b.data = append(b.data[:0], p[n-b.limit:]...)
		return n, nil
	}
	if extra := len(b.data) + n - b.limit; extra > 0 {
		b.data = b.data[extra:]
		b.truncated = true
	}
	b.data = append(b.data, p...)
	return n, nil
}

func (cmd checkCommand) match(stdout capture) (string, error) {
	if len(cmd.Success) == 0 {
		return string(stdout.data), nil
	}
	if stdout.truncated {
		return "", errors.New("structured output too large to verify")
	}
	raw, err := canonicalOutput(stdout.data)
	if err != nil {
		return "", err
	}
	seen := map[string]json.RawMessage{}
	for key, expected := range cmd.Success {
		got, ok := raw[key]
		if !ok || !bytes.Equal(got, expected) {
			return "", fmt.Errorf("field %q: expected %s, observed %s", key, expected, got)
		}
		seen[key] = got
	}
	return string(encode(seen)), nil
}

func canonicalOutput(data []byte) (map[string]json.RawMessage, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	tok, err := d.Token()
	if err != nil || tok != json.Delim('{') {
		return nil, errors.New("expected JSON object on stdout")
	}
	fields := map[string]json.RawMessage{}
	for d.More() {
		key, err := d.Token()
		name, ok := key.(string)
		if err != nil || !ok || fields[name] != nil {
			return nil, errors.New("duplicate or malformed JSON output field")
		}
		var value any
		if err = d.Decode(&value); err != nil {
			return nil, err
		}
		fields[name] = encode(value)
	}
	if _, err = d.Token(); err != nil || len(bytes.TrimSpace(data[d.InputOffset():])) != 0 {
		return nil, errors.New("expected one JSON object")
	}
	return fields, nil
}

func (cmd checkCommand) execute(ctx context.Context, r *commandResult, root string) {
	var stdout, stderr capture
	stdout.limit, stderr.limit = 2048, 2048
	if len(cmd.Success) > 0 || cmd.Report != nil && cmd.Report.Format != "junit-xml" {
		stdout.limit, stdout.complete = checkOutputLimit, true
	}
	p := exec.CommandContext(ctx, cmd.Argv[0], cmd.Argv[1:]...)
	p.Dir = r.Cwd
	if cmd.Report != nil {
		p.Env = withoutGitEnvironment(p.Environ())
		stderr.limit = 512
	}
	var reports reportDirectory
	if cmd.Report != nil && cmd.Report.Format == "junit-xml" {
		var err error
		reports, err = prepareReports(p, root)
		if err != nil {
			r.Outcome = "failed_to_start"
			r.ReportError, r.Evidence = err.Error(), err.Error()
			return
		}
		defer func() {
			if err := os.RemoveAll(reports.path); err != nil {
				r.Passed = false
				r.ReportError = fmt.Sprintf("remove test reports: %.450s", err)
			}
		}()
	}
	p.Stdout, p.Stderr = &stdout, &stderr
	childprocess.Configure(p)
	p.WaitDelay = 2 * time.Second
	err := p.Run()
	if ctx.Err() != nil {
		r.Outcome = "interrupted"
		r.Evidence = ctx.Err().Error()
		return
	}
	if p.ProcessState == nil {
		r.Outcome = "failed_to_start"
		r.Evidence = err.Error()
		return
	}
	if !p.ProcessState.Exited() {
		r.Outcome = "interrupted"
		r.Evidence = p.ProcessState.String()
		return
	}
	code := p.ProcessState.ExitCode()
	r.Exit = &code
	r.Outcome = "exited"
	var observed string
	var matchErr error
	if cmd.Report == nil {
		observed, matchErr = cmd.match(stdout)
	} else {
		tests, reportErr := cmd.Report.read(ctx, stdout, reports)
		matchErr = r.recordTests(tests, reportErr)
	}
	r.Passed = err == nil && code == 0 && matchErr == nil
	if cmd.Report != nil && r.Passed {
		return // A successful test report only contributes to the run summary.
	}
	if issue := errors.Join(err, matchErr); issue != nil {
		observed = issue.Error() + "\n" + observed
	}
	r.Evidence = strings.TrimSpace(observed + "\n" + string(stderr.data))
	if len(r.Evidence) > 4096 {
		r.Evidence = r.Evidence[:4096]
	}
}
