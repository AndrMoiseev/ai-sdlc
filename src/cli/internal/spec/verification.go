package spec

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type materialVersion struct {
	Commit *string `json:"commit"`
	Dirty  bool    `json:"dirty"`
}

func (v materialVersion) sameCommit(other materialVersion) bool {
	return v.Commit != nil && other.Commit != nil && *v.Commit == *other.Commit
}

func (p *preparation) git(args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"--no-optional-locks"}, args...)...)
	cmd.Dir = p.key.Project
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// A later change to the project rules or models can invalidate a plan even
// when the change's own Markdown has not moved.
func (p *preparation) materialPaths() []string {
	return []string{filepath.Join("sdd", "changes", p.key.Change), "sdd/invariants", "sdd/models"}
}

func (p *preparation) version(review bool) materialVersion {
	head, err := p.git("rev-parse", "--verify", "HEAD")
	var commit *string
	if err == nil {
		commit = &head
	}
	// Ignored files in this scope cannot be recovered from the commit.
	args := []string{"status", "--porcelain", "--ignored=matching", "--untracked-files=all", "--"}
	changes, err := p.git(append(args, p.materialPaths()...)...)
	if review && err == nil && changes == "" {
		// Review scope is prose. Conservatively include the whole source tree.
		changes, err = p.git("status", "--porcelain", "--untracked-files=all", "--", ".")
	}
	return materialVersion{Commit: commit, Dirty: err != nil || changes != ""}
}

func (p *preparation) readiness() (any, string) {
	if p.status != "completed" || p.stage != "plan" || p.check == nil || !p.check.Passed || p.check.Stage != "plan" {
		return false, ""
	}
	prior := p.check.Version
	if prior.Commit == nil || prior.Dirty {
		return nil, "При завершении не было чистой редакции комплекта в Git."
	}
	current := p.version(false)
	if current.Dirty || current.Commit == nil {
		return false, ""
	}
	if !prior.sameCommit(current) {
		args := []string{"diff", "--quiet", *prior.Commit, "HEAD", "--"}
		if _, err := p.git(append(args, p.materialPaths()...)...); err != nil {
			return false, ""
		}
	}
	return true, ""
}

type diagnostic struct {
	Message string `json:"message"`
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
}

var location = regexp.MustCompile(`^([^:\n]+\.(?:md|markdown|jsonl)):(?:([0-9]+):)? (.+)$`)

func diagnostics(lines []string) []diagnostic {
	result := []diagnostic{}
	for _, line := range lines {
		d := diagnostic{Message: line}
		if m := location.FindStringSubmatch(line); m != nil {
			d.File, d.Message = m[1], m[3]
			d.Line, _ = strconv.Atoi(m[2])
		}
		result = append(result, d)
	}
	return result
}

type checkResult struct {
	ID       int64           `json:"check_id,omitempty"`
	Stage    string          `json:"stage"`
	Version  materialVersion `json:"version"`
	Passed   bool            `json:"passed"`
	Errors   []diagnostic    `json:"errors"`
	Warnings []diagnostic    `json:"link_warnings"`
	Duration int64           `json:"duration_ms"`
	Counts   map[string]int  `json:"counts,omitempty"`
}
type verification struct {
	checkResult
	report *Report
	lastID int64
}

// Network probes may take seconds. Run them without holding SQLite's writer
// lock and verify the history boundary again before recording their result.
func (p *preparation) verify(stage string, probe webProbe) *verification {
	start := time.Now()
	if stage == "" {
		stage = p.stage
	}
	v := &verification{lastID: p.lastID, checkResult: checkResult{Stage: stage, Version: p.version(false), Errors: []diagnostic{}, Warnings: []diagnostic{}}}
	root := p.root()
	projection := p.projection()
	actual, err := readProjection(root)
	if err == nil && !bytes.Equal(actual, projection) {
		err = fmt.Errorf("%s", projectionMismatch)
	}
	var content map[string][]byte
	if err == nil {
		content, err = readDocuments(root, true)
	}
	if err == nil && len(bytes.TrimSpace(content["spec.md"])) == 0 {
		err = fmt.Errorf("spec.md: expected a nonempty specification")
	}
	if err == nil {
		content[journalPath] = projection
		v.report, err = checkBundle(content, stage)
	}
	if err == nil && (stage == "design" || stage == "plan") {
		err = p.checkModels(v.report)
	}
	if err == nil {
		err = verifyLinks(root, v.report, probe)
		v.Warnings = diagnostics(v.report.LinkWarnings)
		v.Counts = map[string]int{"requirements": len(v.report.Requirements), "criteria": 0, "invariants": 0, "tasks": len(v.report.Tasks)}
		for id, req := range v.report.Requirements {
			v.Counts["criteria"] += len(req.Criteria)
			if elementKind(id) == "INV" {
				v.Counts["invariants"]++
			}
		}
	}
	if err != nil {
		v.Errors = diagnostics(strings.Split(err.Error(), "\n"))
	}
	v.Passed = err == nil
	v.Duration = time.Since(start).Milliseconds()
	return v
}

func (a *action) recordCheck(v *verification) (object, error) {
	if a.lastID != v.lastID {
		return nil, conflict("the change was updated during verification, check again")
	}
	id := a.record("check_finished", v.checkResult)
	result := object{"check_id": id, "stage": v.Stage, "version": v.Version, "passed": v.Passed,
		"errors": v.Errors, "link_warnings": v.Warnings, "open_questions": a.openQuestions()}
	if !v.Passed {
		return result, &failure{"check_failed", v.Errors[0].Message}
	}
	r := v.report
	result["requirements"], result["decisions"], result["tasks"] = r.Requirements, r.Decisions, r.Tasks
	result["by_event"], result["by_source"], result["next_acceptance"] = r.ByEvent, r.BySource, r.NextAcceptance
	result["documents"], result["changes"] = r.Documents, r.Changes
	result["constraints"], result["assumptions"] = r.Constraints, r.Assumptions
	return result, nil
}
