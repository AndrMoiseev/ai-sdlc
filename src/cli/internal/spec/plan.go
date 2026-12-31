package spec

import (
	"encoding/hex"
	"fmt"
	"os/exec"
	"strings"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
)

// CheckedPlan is immutable input for execution, including the acceptance text.
// A task ID or a check number on its own says nothing about current readiness.
type CheckedPlan struct {
	Revision        string                 `json:"revision"`
	CheckID         int64                  `json:"check_id"`
	Tasks           []PlanTask             `json:"tasks"`
	Criteria        map[string]string      `json:"criteria"`
	Counterexamples map[string][]string    `json:"counterexamples,omitempty"`
	Models          map[string]FormalModel `json:"models,omitempty"`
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
			reason = "finish and check this plan in the original working copy through sdd-change"
		}
		return nil, fmt.Errorf("plan %s not ready: %s", change, reason)
	}
	revision := *p.check.Version.Commit
	content, err := p.committedDocuments(revision)
	if err != nil {
		return nil, err
	}
	plan, err := extractPlan(content)
	if err != nil {
		return nil, err
	}
	plan.Revision, plan.CheckID = revision, p.check.ID
	if err := p.pinModels(plan); err != nil {
		return nil, err
	}
	return plan, nil
}

func (p *preparation) committedDocuments(revision string) (map[string][]byte, error) {
	prefix := "sdd/changes/" + p.key.Change + "/"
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
		cmd.Dir = p.key.Project
		blob, err := cmd.Output()
		if err != nil {
			return nil, err
		}
		content[file] = blob
	}
	return content, nil
}

// PlanSources is a reading index for a task brief. Keep it out of CheckedPlan
// so replaying the execution journal never copies all section titles.
type PlanSources struct {
	Requirements    map[string]string `json:"requirements"`
	Decisions       map[string]string `json:"decisions"`
	CriterionOwners map[string]string `json:"criterion_owners"`
}

// ReadPlanSources reads the immutable revision previously obtained by ReadPlan.
// The task worktree can contain unrelated or newer drafts.
func ReadPlanSources(project, change, revision string) (*PlanSources, error) {
	if _, err := hex.DecodeString(revision); err != nil || (len(revision) != 40 && len(revision) != 64) || !ValidChange(change) {
		return nil, invalid("expected change ID and full plan commit")
	}
	p := preparation{key: processlog.Key{Project: project, Change: change}}
	content, err := p.committedDocuments(revision)
	if err != nil {
		return nil, err
	}
	view, err := readSpec(content, nil)
	if err != nil {
		return nil, err
	}
	return view.planSources(), nil
}

func (s *Spec) planSources() *PlanSources {
	index := &PlanSources{
		Requirements: map[string]string{}, Decisions: map[string]string{}, CriterionOwners: map[string]string{},
	}
	for _, section := range s.Sections {
		switch {
		case isRequirement(section.ID):
			index.Requirements[section.ID] = section.Title
			if elementKind(section.ID) == "INV" {
				index.CriterionOwners[section.ID] = section.ID
			}
			for _, part := range section.Parts {
				if part.Acceptance != "" {
					index.CriterionOwners[part.Acceptance] = section.ID
				}
			}
		case strings.HasPrefix(section.ID, "DEC-"):
			index.Decisions[section.ID] = section.Title
		}
	}
	return index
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
	plan := &CheckedPlan{Criteria: map[string]string{}, Counterexamples: map[string][]string{}}
	for _, s := range view.Sections {
		if elementKind(s.ID) == "INV" {
			plan.Criteria[s.ID] = s.Summary
			req := report.Requirements[s.ID]
			plan.Counterexamples[s.ID] = req.Counterexamples
			for _, name := range req.Models {
				if plan.Models == nil {
					plan.Models = map[string]FormalModel{}
				}
				model := plan.Models[name]
				model.Invariants = append(model.Invariants, s.ID)
				plan.Models[name] = model
			}
			continue
		}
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
