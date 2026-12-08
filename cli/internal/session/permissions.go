package session

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// The workflow resolves relative artifact paths from the audit directory.
// Exclude the authoritative result: the orchestrator publishes it after validation.
func (d dispatch) writePaths() ([]string, error) {
	assignmentDir := filepath.Dir(d.path)
	audit := filepath.Dir(filepath.Dir(assignmentDir))
	debt := filepath.Dir(filepath.Dir(audit))
	var paths []string
	hasResult := false
	for _, output := range d.request.Assignment.Outputs {
		path := output
		if !filepath.IsAbs(path) {
			path = filepath.Join(audit, path)
		}
		path = filepath.Clean(path)
		if path == filepath.Join(assignmentDir, "result.json") {
			hasResult = true
			continue
		}
		rel, err := filepath.Rel(audit, path)
		if err != nil {
			return nil, err
		}
		first, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
		allowed := filepath.IsLocal(rel) && rel != "." && !strings.EqualFold(first, "assignments") && !strings.EqualFold(first, "state.json")
		if d.request.Phase == "publication" && filepath.Dir(path) == debt {
			allowed = slices.Contains([]string{"status.json", "status.md", "status-indicators.md"}, filepath.Base(path))
		}
		if !allowed || strings.ContainsAny(path, "*?[]") {
			return nil, fmt.Errorf("output outside authorized audit artifacts: %s", output)
		}
		for current := path; current != filepath.Dir(current); current = filepath.Dir(current) {
			info, err := os.Lstat(current)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return nil, err
			}
			if info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
				return nil, fmt.Errorf("linked audit output: %s", current)
			}
			if current == debt {
				break
			}
		}
		paths = append(paths, path)
	}
	if !hasResult {
		return nil, errors.New("outputs must include the assignment's own result.json")
	}
	slices.Sort(paths)
	return slices.Compact(paths), nil
}

func (s *AgentSession) codexArgs(resultsDir string) ([]string, error) {
	args := []string{"--no-daemon", "--cd", s.Work}
	if s.Profile.Sandbox != "approve-for-me" {
		args = append(args, "--ask-for-approval", "never")
	}
	switch s.Profile.Sandbox {
	case "read-only":
		if len(s.WritePaths) != 0 {
			return nil, errors.New("read-only explorer requires an assignment with only result.json as output")
		}
		args = append(args, "--sandbox", "read-only")
	case "workspace-write":
		// A named Codex filesystem profile grants exact paths. workspace-write in
		// the project cwd would also allow modifications to product sources.
		entries := []string{`":root"="read"`, strconv.Quote(resultsDir) + `="write"`}
		for _, p := range s.WritePaths {
			entries = append(entries, strconv.Quote(p)+`="write"`)
		}
		profile := "permissions." + s.Worker + "={filesystem={" + strings.Join(entries, ",") + "},network={enabled=false}}"
		args = append(args, "--strict-config", "-c", profile, "-c", "default_permissions="+strconv.Quote(s.Worker))
	case "approve-for-me":
		args = append(args, "--approve-for-me", "--add-dir", resultsDir)
		if s.Work != s.Project {
			args = append(args, "--add-dir", s.Project)
		}
	case "danger-full-access":
		args = append(args, "--sandbox", "danger-full-access")
	default:
		return nil, fmt.Errorf("unknown Codex sandbox mode %q", s.Profile.Sandbox)
	}
	if s.Profile.Model != "" {
		args = append(args, "--model", s.Profile.Model)
	}
	if s.Profile.Effort != "" {
		args = append(args, "-c", "model_reasoning_effort="+strconv.Quote(s.Profile.Effort))
	}
	return args, nil
}
