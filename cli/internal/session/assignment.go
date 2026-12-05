package session

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/explorer"
)

type assignment struct {
	Role       string `json:"role"`
	Report     string `json:"report"`
	Phase      string `json:"phase"`
	Assignment struct {
		ID      string         `json:"id"`
		Kind    string         `json:"kind"`
		Scope   map[string]any `json:"scope"`
		Basis   map[string]any `json:"basis"`
		Outputs []string       `json:"outputs"`
	} `json:"assignment"`
}

type dispatch struct {
	request                  assignment
	path, receipt, candidate string
	raw                      []byte
}

func loadDispatch(dir, project, path string) (dispatch, error) {
	var d dispatch
	p, err := canonical(path)
	if err != nil {
		return d, err
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return d, err
	}
	body := bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})
	if !json.Valid(body) {
		return d, errors.New("invalid request JSON")
	}
	typed := json.NewDecoder(bytes.NewReader(body))
	typed.UseNumber()
	if err = typed.Decode(&d.request); err != nil {
		return d, err
	}
	var packet struct {
		Assignment map[string]any `json:"assignment"`
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	if err = dec.Decode(&packet); err != nil {
		return d, err
	}
	if err = explorer.Validate(packet.Assignment); err != nil {
		return d, err
	}
	a := d.request.Assignment
	if d.request.Role != "sdd-spec.explorer" || d.request.Report == "" || d.request.Phase == "" || a.ID == "" || len(a.Scope) == 0 || len(a.Basis) == 0 || !slices.Contains([]string{"research", "checks"}, a.Kind) {
		return d, errors.New("expected an audit explorer request with report, phase, assignment id, kind, scope and basis")
	}
	if filepath.Base(p) != "request.json" || filepath.Base(filepath.Dir(p)) != a.ID {
		return d, errors.New("expected assignments/<assignment-id>/request.json")
	}
	expected := filepath.Join(project, "memory", "tech-debt", "audits", d.request.Report, "assignments", a.ID, "request.json")
	if !filepath.IsLocal(d.request.Report) || filepath.Base(d.request.Report) != d.request.Report || d.request.Report == "." || p != expected {
		return d, errors.New("request path does not match the project's audit and assignment")
	}
	d.path, d.raw = p, raw
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(a.ID)))
	d.receipt = filepath.Join(dir, key+".request.json")
	d.candidate = filepath.Join(dir, "work", key, "result.json")
	return d, nil
}

// Place the reservation before submission. A lost acknowledgement must never
// cause a second delivery of the same assignment.
func exclusive(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Sync(), f.Close())
}

func (d dispatch) send(host hcAdapter, s *AgentSession, dir string, timeout time.Duration) (any, error) {
	if _, err := os.Lstat(filepath.Join(filepath.Dir(d.path), "result.json")); !os.IsNotExist(err) {
		return nil, errors.New("result path is occupied or inaccessible; reconcile the assignment")
	}
	if err := os.Mkdir(filepath.Dir(d.candidate), 0700); err != nil {
		return nil, fmt.Errorf("assignment already reserved or output directory unavailable; inspect before retrying: %w", err)
	}
	if err := exclusive(d.receipt, d.raw); err != nil {
		return nil, err
	}
	output := "Write the complete result JSON to " + d.candidate
	if s.Profile.Sandbox == "read-only" {
		output = "Return the complete result JSON in your terminal reply"
	}
	prompt := fmt.Sprintf("You are the architecture audit explorer.\nProject root: %s\nSaved assignment: %s\nOriginal request path: %s\nRead the applicable project instructions and the saved assignment. Resolve references from the original request path. Follow the listed role instructions, exact check commands, scope, permissions and limits. Write primary artifacts only to assigned destinations. %s. Report completion, a blocker or a needed decision.", s.Project, d.receipt, d.path, output)
	s.LastResult = filepath.Join(filepath.Dir(d.path), "result.json")
	if err := save(dir, s); err != nil {
		return nil, err
	}
	wait, err := host.prompt(s, prompt, timeout)
	delivery := map[string]any{"assignment_id": d.request.Assignment.ID, "candidate": d.candidate, "request_copy": d.receipt}
	if wait.Terminal != "" {
		delivery["wait"] = wait
	}
	if err != nil {
		return delivery, fmt.Errorf("delivery reserved; inspect this session and its result before further action: %w", err)
	}
	return delivery, nil
}

func (d dispatch) result() (any, error) {
	original, err := os.ReadFile(d.receipt)
	if err != nil || !bytes.Equal(original, d.raw) {
		return nil, errors.New("request differs from the assignment reserved for this session")
	}
	resolved, err := canonical(d.candidate)
	if err != nil {
		return nil, err
	}
	if resolved != d.candidate {
		return nil, errors.New("result must be a regular file in the assigned output directory")
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("invalid result file")
	}
	raw, err := os.ReadFile(resolved)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if !json.Valid(raw) {
		return nil, errors.New("invalid result JSON")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err = dec.Decode(&result); err != nil {
		return nil, err
	}
	a := d.request.Assignment
	if result["assignment_id"] != a.ID || result["report"] != d.request.Report || result["role"] != d.request.Role || result["phase"] != d.request.Phase || result["kind"] != a.Kind || !reflect.DeepEqual(result["scope"], a.Scope) || !reflect.DeepEqual(result["basis"], a.Basis) {
		return nil, errors.New("result does not match the assigned identity, scope or basis")
	}
	status, _ := result["status"].(string)
	if !slices.Contains([]string{"completed", "partial", "blocked"}, status) {
		return nil, errors.New("invalid explorer result status")
	}
	// The audit's assessment remains authoritative for artifacts and completion.
	path := filepath.Join(filepath.Dir(d.path), "result.json")
	// Publish the whole document at once, without replacing another result.
	tmp, err := os.CreateTemp(filepath.Dir(path), ".explorer-result-")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(raw)
	if err = errors.Join(err, tmp.Sync(), tmp.Close()); err != nil {
		return nil, err
	}
	if err = os.Link(tmp.Name(), path); os.IsExist(err) {
		existing, readErr := os.ReadFile(path)
		if readErr == nil && bytes.Equal(existing, raw) {
			err = nil
		}
	}
	if err != nil {
		return nil, err
	}
	return map[string]string{"result_file": path, "status": status}, nil
}
