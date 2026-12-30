package spec

import (
	"bytes"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
)

func (cmd command) read() (any, error) {
	if cmd.link != "" {
		preview, err := Preview(cmd.file, cmd.link)
		if err != nil {
			return nil, missing(err.Error())
		}
		return preview, nil
	}
	var db *sql.DB
	var err error
	p := &preparation{key: cmd.key}
	if cmd.key.Change != "" {
		db, err = processlog.Open(false, false)
		if err != nil {
			return nil, err
		}
		if db != nil {
			defer db.Close()
			if err := cmd.caller.identifyWorker(db, cmd.caller.session); err != nil {
				return nil, err
			}
			p, err = load(db, cmd.key)
			if err != nil {
				return nil, err
			}
		}
	}
	available := p.lastID > 0
	w := p.callerWorker(cmd.caller)
	reviewer := w != nil && w.Role == reviewerRole
	if cmd.events || cmd.review != "" || cmd.assignment != "" {
		if !available {
			return nil, missing("local history")
		}
		if cmd.caller.worker != "" && w == nil {
			return nil, conflict("agent belongs to another change")
		}
		if reviewer && cmd.assignment == "" {
			return nil, conflict("independent reviewers cannot read other reports or events")
		}
		switch {
		case cmd.events:
			events, err := processlog.History(db, cmd.key, cmd.after, true)
			if err != nil {
				return nil, err
			}
			return object{"events": events}, nil
		case cmd.review != "":
			r := p.review(cmd.review)
			if r == nil {
				return nil, missing("review " + cmd.review)
			}
			return object{"review": r}, nil
		default:
			a := p.agentAssignment(cmd.assignment)
			if a == nil {
				return nil, missing("assignment " + cmd.assignment)
			}
			if reviewer && a.WorkerID != w.ID {
				return nil, conflict("independent reviewers can only read their own assignments")
			}
			return object{"assignment": a}, nil
		}
	}
	root := p.root()
	if cmd.file != "" {
		root = filepath.Dir(cmd.file)
		if err := directory(root); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	disk, readErr := readProjection(root)
	var warnings []string
	var decisions []*decisionEvent
	var boundary *review
	switch {
	case available:
		if readErr != nil || !bytes.Equal(disk, p.projection()) {
			warnings = append(warnings, projectionMismatch)
		}
		decisions = p.decisions
		if reviewer {
			boundary = p.review(w.Review)
			if boundary == nil {
				return nil, missing("review " + w.Review)
			}
			decisions = p.atDecision(boundary.LastDecision)
		}
	case readErr != nil:
		warnings = append(warnings, readErr.Error())
	default:
		_, decisions, err = parseProjection(disk)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", journalPath, err))
		}
	}
	if cmd.event != "" {
		history := eventHistory(decisions, cmd.event)
		if len(history) == 0 {
			if len(warnings) > 0 {
				return nil, fmt.Errorf("%s", warnings[0])
			}
			return nil, missing("decision " + cmd.event)
		}
		result := object{"history": history}
		if len(warnings) > 0 {
			result["warnings"] = warnings
		}
		return result, nil
	}
	state := p.state(reviewer)
	if boundary != nil {
		state["decision_ids"] = boundary.decisionIDs
	}
	if cmd.file == "" && !cmd.links {
		result := object{"history_available": available, "state": state}
		if len(warnings) > 0 {
			result["warnings"] = warnings
		}
		return result, nil
	}
	content, err := readDocuments(root, false)
	if err != nil {
		return nil, err
	}
	view, err := readSpec(content, decisions)
	if err != nil {
		return nil, err
	}
	view.HistoryAvailable, view.State = available, state
	view.Warnings = append(view.Warnings, warnings...)
	if cmd.links {
		return view.decisionLinks(), nil
	}
	return view, nil
}

func (p *preparation) atDecision(id string) []*decisionEvent {
	for i, d := range p.decisions {
		if id == d.ID {
			return p.decisions[:i+1]
		}
	}
	return nil
}
