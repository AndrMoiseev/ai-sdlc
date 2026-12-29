package spec

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
)

// CheckedPlan is immutable input for execution, including the acceptance text.
// A task ID or a check number on its own says nothing about current readiness.
type CheckedPlan struct {
	Revision string            `json:"revision"`
	CheckID  int64             `json:"check_id"`
	Tasks    []PlanTask        `json:"tasks"`
	Criteria map[string]string `json:"criteria"`
}

type PlanTask struct {
	Task
	Description string `json:"description"`
}

func ValidChange(id string) bool { return len(id) <= 64 && changeID.MatchString(id) }

// ReadPlan uses the same readiness rule as the reader, then reads the exact
// committed blobs. Callers recheck the boundary inside the recording transaction.
func ReadPlan(db processlog.Reader, project, change string) (*CheckedPlan, error) {
	if !ValidChange(change) {
		return nil, invalid("invalid change ID")
	}
	key := processlog.Key{Project: project, Change: change, Skill: skill}
	if err := checkRoot(key, false); err != nil {
		return nil, err
	}
	p, err := load(db, key)
	if err != nil {
		return nil, err
	}
	if ready, reason := p.readiness(); ready != true {
		if reason == "" {
			reason = "finish and check this plan in the original working copy through sdd-spec"
		}
		return nil, fmt.Errorf("plan %s not ready: %s", change, reason)
	}
	revision := *p.check.Version.Commit
	prefix := "sdd/changes/" + change + "/"
	names, err := p.git("ls-tree", "--name-only", revision, "--", prefix)
	if err != nil {
		return nil, err
	}
	content := map[string][]byte{}
	for _, file := range append([]string{journalPath}, documents...) {
		if !strings.Contains("\n"+names+"\n", "\n"+prefix+file+"\n") {
			continue
		}
		cmd := exec.Command("git", "show", revision+":"+prefix+file)
		cmd.Dir = project
		blob, err := cmd.Output()
		if err != nil {
			return nil, err
		}
		content[file] = blob
	}
	// The projection can be empty for a plan without recorded decisions.
	plan, err := extractPlan(content)
	if err != nil {
		return nil, err
	}
	plan.Revision, plan.CheckID = revision, p.check.ID
	return plan, nil
}

func extractPlan(content map[string][]byte) (*CheckedPlan, error) {
	report, err := checkBundle(content, "plan")
	if err != nil {
		return nil, err
	}
	view, err := readSpec(content, nil)
	if err != nil {
		return nil, err
	}
	descriptions := map[string]string{}
	plan := &CheckedPlan{Criteria: map[string]string{}}
	for _, s := range view.Sections {
		var parts []string
		for _, piece := range s.Parts {
			if piece.Acceptance != "" {
				plan.Criteria[piece.Acceptance] = piece.Markdown
			}
			if s.Task != nil {
				parts = append(parts, piece.Markdown)
			}
		}
		if s.Task != nil {
			descriptions[s.ID] = strings.Join(parts, "\n\n")
		}
	}
	for _, task := range report.Tasks {
		for _, id := range task.Covers {
			if plan.Criteria[id] == "" {
				return nil, fmt.Errorf("missing text for %s", id)
			}
		}
		if task.DependsOn == nil {
			task.DependsOn = []string{}
		}
		plan.Tasks = append(plan.Tasks, PlanTask{task, descriptions[task.ID]})
	}
	return plan, nil
}
