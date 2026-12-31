package spec

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
)

type choice struct {
	Type        string   `json:"type"`
	Context     string   `json:"context"`
	Decision    string   `json:"decision"`
	QuestionID  string   `json:"question_id,omitempty"`
	Supersedes  string   `json:"supersedes,omitempty"`
	Delegates   []string `json:"delegates,omitempty"`
	Scope       string   `json:"scope,omitempty"`
	Reason      string   `json:"reason,omitempty"`
	DelegatedBy string   `json:"delegated_by,omitempty"`
}

type decisionEvent struct {
	ID    string `json:"id"`
	Actor string `json:"actor"`
	choice
	Answer string `json:"answer,omitempty"`
}

func (d choice) validate(actor string) error {
	if blank(d.Context) || blank(d.Decision) {
		return invalid("each decision needs context and decision")
	}
	switch d.Type {
	case "decision":
		if d.Supersedes != "" {
			return invalid("only a revision or cancellation can supersede a decision")
		}
	case "revision", "cancellation":
		if !eventID.MatchString(d.Supersedes) {
			return invalid("expected supersedes: J-number")
		}
	default:
		return invalid("expected decision, revision or cancellation")
	}
	if d.QuestionID != "" && !questionID.MatchString(d.QuestionID) {
		return invalid("expected question_id: Q-number")
	}
	switch actor {
	case "orchestrator":
		if d.Delegates != nil || blank(d.Scope) || blank(d.Reason) {
			return invalid("orchestrator requires scope and reason, without delegates")
		}
		if d.DelegatedBy != "" && (!eventID.MatchString(d.DelegatedBy) || d.QuestionID == "") {
			return invalid("delegated_by requires a decision ID and question_id")
		}
	case "user":
		if d.DelegatedBy != "" {
			return invalid("only the orchestrator uses delegated_by")
		}
		if d.Delegates != nil {
			if d.Type == "cancellation" || len(d.Delegates) == 0 || blank(d.Scope) {
				return invalid("delegation requires questions and scope")
			}
			for i, q := range d.Delegates {
				if !questionID.MatchString(q) || slices.Contains(d.Delegates[:i], q) {
					return invalid("invalid or duplicate delegated question %q", q)
				}
			}
		}
	default:
		return invalid("expected actor user or orchestrator")
	}
	return nil
}

// Check every reference against the beginning of the action. One compound
// decision may be split into two replacements in the same answer.
func (p *preparation) validateChoices(actor string, choices []choice, questions []questionChange) error {
	for _, d := range choices {
		if err := d.validate(actor); err != nil {
			return err
		}
		if d.Supersedes != "" && p.active[d.Supersedes] == nil {
			return conflict("%s is not an active decision", d.Supersedes)
		}
		if d.QuestionID != "" && p.question(d.QuestionID) == nil {
			return conflict("unknown question %s", d.QuestionID)
		}
		if d.DelegatedBy != "" {
			delegation := p.active[d.DelegatedBy]
			if delegation == nil || !slices.Contains(delegation.Delegates, d.QuestionID) {
				return conflict("no active delegation by %s for %s", d.DelegatedBy, d.QuestionID)
			}
		}
		for _, id := range d.Delegates {
			if q := p.question(id); q == nil || q.Status == "closed" {
				return conflict("delegation needs an open question: %s", id)
			}
			status := ""
			for _, q := range questions {
				if q.ID == id {
					status = q.Status
				}
			}
			if status == "closed" || id == p.nextQuestion && status != "deferred" {
				return conflict("keep %s open and defer the selected question when delegating", id)
			}
		}
	}
	return nil
}
func (a *action) choices(actor string, choices []choice) []string {
	ids := []string{}
	for _, d := range choices {
		id := fmt.Sprintf("J-%d", len(a.decisions)+1)
		a.record(d.Type, decisionEvent{ID: id, Actor: actor, choice: d})
		if d.Delegates != nil {
			a.record("questions_delegated", object{"decision_id": id, "delegates": d.Delegates, "scope": d.Scope})
		}
		ids = append(ids, id)
	}
	return ids
}

type decisionJournal struct {
	last       string
	decisions  map[string]bool
	superseded map[string]string
}

func parseProjection(data []byte) (*decisionJournal, []*decisionEvent, error) {
	journal := &decisionJournal{decisions: map[string]bool{}, superseded: map[string]string{}}
	var list []*decisionEvent
	for n := 1; len(data) > 0; n++ {
		raw, rest, ok := bytes.Cut(data, []byte("\n"))
		if !ok {
			return nil, nil, fmt.Errorf("incomplete line %d", n)
		}
		data = rest
		var d decisionEvent
		if err := decode(raw, &d); err != nil {
			return nil, nil, fmt.Errorf("line %d: %w", n, err)
		}
		if err := d.validate(d.Actor); err != nil {
			return nil, nil, fmt.Errorf("line %d: %w", n, err)
		}
		if d.ID != fmt.Sprintf("J-%d", n) || (d.Actor == "user") != (!blank(d.Answer)) {
			return nil, nil, fmt.Errorf("line %d: expected J-%d and a verbatim answer only for user decisions", n, n)
		}
		if d.Supersedes != "" {
			if !journal.decisions[d.Supersedes] {
				return nil, nil, fmt.Errorf("%s: no earlier decision %s", d.ID, d.Supersedes)
			}
			journal.superseded[d.Supersedes] = d.ID
		}
		journal.last = d.ID
		journal.decisions[d.ID] = d.Type != "cancellation"
		list = append(list, &d)
	}
	return journal, list, nil
}

func (p *preparation) projection() []byte {
	var data bytes.Buffer
	enc := json.NewEncoder(&data)
	enc.SetEscapeHTML(false)
	for _, d := range p.decisions {
		_ = enc.Encode(d)
	}
	return data.Bytes()
}

func readProjection(root string) ([]byte, error) {
	buf, err := readFile(root, journalPath)
	if os.IsNotExist(err) {
		return nil, nil
	}
	return buf, err
}

const projectionMismatch = "decisions.jsonl differs from local history; run start with {} to restore it"

// Re-read under a short writer lock after the original commit. Concurrent
// commands cannot publish an older projection over a more recent decision.
func exportProjection(db *sql.DB, key processlog.Key) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	p, err := load(tx, key)
	if err != nil {
		return err
	}
	root := p.root()
	old, err := readProjection(root)
	if err != nil {
		return err
	}
	data := p.projection()
	if bytes.Equal(old, data) {
		return nil
	}
	temp, err := os.CreateTemp(root, ".decisions-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.Write(data)
	if closeErr := temp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(temp.Name(), filepath.Join(root, journalPath))
}
