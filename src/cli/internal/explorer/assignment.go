// Package explorer validates saved explorer assignments and observed host capabilities.
package explorer

import (
	"encoding/json"
	"fmt"
	"strings"
)

func meaningful(value any) bool {
	text, ok := value.(string)
	return ok && strings.TrimSpace(text) != ""
}

func nonemptyStrings(value any) bool {
	items, ok := value.([]any)
	if !ok || len(items) == 0 {
		return false
	}
	for _, item := range items {
		if !meaningful(item) {
			return false
		}
	}
	return true
}

func validRevision(value any) bool {
	switch n := value.(type) {
	case json.Number:
		return n == "-0" || n != "" && strings.Trim(string(n), "0123456789") == ""
	case int:
		return n >= 0
	}
	return false
}

func Validate(assignment map[string]any) error {
	if assignment == nil {
		return fmt.Errorf("Explorer assignment must be an object")
	}
	if !meaningful(assignment["id"]) {
		return fmt.Errorf("Explorer assignment requires id")
	}
	kind, _ := assignment["kind"].(string)
	if kind != "research" && kind != "checks" {
		return fmt.Errorf("Explorer kind must be research or checks")
	}
	scope, _ := assignment["scope"].(map[string]any)
	if len(scope) != 3 {
		return fmt.Errorf("Explorer scope requires project, work and task (null when absent)")
	}
	for _, key := range []string{"project", "work", "task"} {
		value, exists := scope[key]
		if !exists {
			return fmt.Errorf("Explorer scope requires project, work and task (null when absent)")
		}
		if value != nil && !meaningful(value) {
			return fmt.Errorf("Explorer scope values must be identities or null")
		}
	}
	if value, _ := assignment["basis"].(map[string]any); len(value) == 0 {
		return fmt.Errorf("Explorer assignment requires a nonempty basis")
	}
	for _, key := range []string{"read_scope", "outputs"} {
		if !nonemptyStrings(assignment[key]) {
			return fmt.Errorf("Explorer assignment requires %s", key)
		}
	}
	if value, _ := assignment["limits"].(map[string]any); len(value) == 0 {
		return fmt.Errorf("Explorer assignment requires explicit limits")
	}
	if kind == "research" {
		if !meaningful(assignment["question"]) {
			return fmt.Errorf("Research requires a question")
		}
		if _, exists := assignment["check_ids"]; exists {
			return fmt.Errorf("Research cannot execute check_ids")
		}
		return nil
	}
	if !nonemptyStrings(assignment["check_ids"]) {
		return fmt.Errorf("Checks require exact check_ids")
	}
	ids := map[string]bool{}
	for _, item := range assignment["check_ids"].([]any) {
		id := item.(string)
		if ids[id] {
			return fmt.Errorf("Checks require unique check_ids")
		}
		ids[id] = true
	}
	if _, question := assignment["question"]; question {
		return fmt.Errorf("Checks use check_ids, not a research question")
	}
	if !meaningful(assignment["stage"]) {
		return fmt.Errorf("Checks require a stage")
	}
	if !validRevision(assignment["registry_revision"]) {
		return fmt.Errorf("Checks require a nonnegative registry_revision")
	}
	return nil
}

type Problem struct {
	Capability string `json:"capability"`
	Reason     string `json:"reason"`
	Trace      any    `json:"trace"`
}

type Gate struct {
	Ready       bool      `json:"ready"`
	Required    []string  `json:"required"`
	Unavailable []Problem `json:"unavailable"`
}

func Capabilities(kind string, observations map[string]any) (Gate, error) {
	if observations == nil {
		return Gate{}, fmt.Errorf("Capability observations must be an object")
	}
	gate := Gate{Required: []string{"launch", "read", "write_artifacts"}, Unavailable: []Problem{}}
	if kind == "checks" {
		gate.Required = append(gate.Required, "run_command")
	}
	for _, name := range gate.Required {
		item, _ := observations[name].(map[string]any)
		problem := Problem{Capability: name}
		switch {
		case item == nil:
			problem.Reason = "Capability was not observed"
		case item["available"] != true:
			problem.Reason = "Capability is unavailable or unconfirmed"
			if meaningful(item["reason"]) {
				problem.Reason = item["reason"].(string)
			}
			problem.Trace = item["trace"]
		case !meaningful(item["trace"]):
			problem.Reason = "Capability has no host evidence trace"
		default:
			continue
		}
		gate.Unavailable = append(gate.Unavailable, problem)
	}
	gate.Ready = len(gate.Unavailable) == 0
	return gate, nil
}
