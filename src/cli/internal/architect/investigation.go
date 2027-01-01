package architect

import (
	"fmt"
	"path/filepath"
)

// An idea ID is assigned by the architect. The CLI only checks the queue and
// counts distinct IDs, leaving the meaning and evidence to the architect.
type investigationProgress struct {
	ExaminedGroups int    `json:"examined_groups"`
	DistinctIdeas  int    `json:"distinct_ideas"`
	NextGroup      string `json:"next_group,omitempty"`
	StopReason     string `json:"stop_reason,omitempty"`
}

func checkInvestigation(directory string, state record) (*investigationProgress, error) {
	phase := str(state["phase"])
	if phase == "configuration" || phase == "evidence" {
		if state["investigation"] != nil {
			return nil, fmt.Errorf("start the queue in the analysis phase")
		}
		return nil, nil
	}
	if state["investigation"] == nil {
		if state["route"] == "focused" {
			return nil, nil // A specific question may not need a queue.
		}
		return nil, fmt.Errorf("full audit needs the examined groups")
	}
	path, err := resolve(filepath.Join(directory, "collection.json"))
	if err != nil {
		return nil, err
	}
	if !within(path, directory) {
		return nil, fmt.Errorf("collection.json must stay inside the audit directory")
	}
	collection, err := readObject(path)
	if err != nil {
		return nil, err
	}
	if collection["status"] != "complete" || collection["route"] != state["route"] {
		return nil, fmt.Errorf("expected a completed collection for this route")
	}
	policy, err := validatePolicy(collection["analysis_policy"], true)
	if err != nil {
		return nil, err
	}
	limits := object(policy["investigation"])
	selection := object(object(collection["selections"])["investigation-queue"])
	const queuePath = "selections/investigation-queue.jsonl"
	count, ok := decimal(selection["records"])
	if selection["status"] != "complete" || selection["path"] != queuePath || !ok || count < 0 || count != float64(int(count)) {
		return nil, fmt.Errorf("invalid investigation queue descriptor")
	}
	selected := min(int(count), integer(limits["candidate_group_limit"]))
	queue, err := readJSONLPrefix(directory, queuePath, selected)
	if err != nil {
		return nil, err
	}
	if len(queue) != selected {
		return nil, fmt.Errorf("incomplete investigation queue")
	}
	return evaluateInvestigation(queue, items(state["investigation"]), integer(limits["idea_limit"]), phase)
}

func evaluateInvestigation(queue []record, examined []any, ideaLimit int, phase string) (*investigationProgress, error) {
	seen := map[string]bool{}
	ideas := map[string]bool{}
	progress := &investigationProgress{ExaminedGroups: len(examined)}
	if len(examined) > len(queue) {
		return nil, fmt.Errorf("examined groups exceed the selected queue")
	}
	for i, row := range queue {
		ref := object(row["candidate_group"])
		group := str(object(ref["key"])["group"])
		if row["selected"] != true || numeric(row["position"]) != float64(i+1) ||
			ref["path"] != "selections/candidate-groups.jsonl" || group == "" || seen[group] {
			return nil, fmt.Errorf("invalid selected group at position %d", i+1)
		}
		seen[group] = true
		if i >= len(examined) {
			if i == len(examined) && len(ideas) < ideaLimit {
				progress.NextGroup = group
			}
			continue
		}
		entry := object(examined[i])
		if len(ideas) >= ideaLimit {
			return nil, fmt.Errorf("group %s follows the idea limit", group)
		}
		if entry["group"] != group {
			return nil, fmt.Errorf("expected %s at position %d", group, i+1)
		}
		for _, id := range stringsOf(entry["ideas"]) {
			ideas[id] = true
			if len(ideas) > ideaLimit {
				return nil, fmt.Errorf("group %s exceeds the idea limit", group)
			}
		}
	}
	progress.DistinctIdeas = len(ideas)
	switch {
	case len(ideas) == ideaLimit:
		progress.StopReason = "idea_limit"
	case progress.NextGroup == "":
		progress.StopReason = "queue_exhausted"
	case phase != "analysis":
		return nil, fmt.Errorf("examine %s before preparing the report", progress.NextGroup)
	}
	return progress, nil
}
