package spec2

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"
)

// A decision lists only the objects it changes. Detailed comparisons,
// contracts and estimates stay in the Markdown of that decision.
type changes map[string]map[string]objectNames
type objectNames []string

func validChangeName(name string) bool {
	return name != "" && name == strings.TrimSpace(name) && strings.IndexFunc(name, unicode.IsControl) < 0
}

// YAML otherwise coerces numbers and booleans to strings and skips nulls.
func (names *objectNames) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.SequenceNode {
		return fmt.Errorf("changes: expected a list of object names")
	}
	for _, item := range node.Content {
		name := item.Value
		if item.ShortTag() != "!!str" || !validChangeName(name) {
			return fmt.Errorf("changes: invalid object name %q", name)
		}
		*names = append(*names, name)
	}
	return nil
}

var changeAreas = []string{
	"modules", "dependencies", "terms", "behavior", "api", "queues", "events", "files", "contracts",
	"tables", "indexes", "data", "resources", "reliability", "security", "operations", "transition",
}

func (c changes) validate() error {
	if len(c) == 0 {
		return fmt.Errorf("expected at least one area in changes")
	}
	for area, operations := range c {
		// An explicit extension keeps project-specific concerns open
		// without silently accepting misspelled built-in keys.
		title, custom := strings.CutPrefix(area, "x-")
		if !slices.Contains(changeAreas, area) && !(custom && validChangeName(title)) {
			return fmt.Errorf("unknown changes area %q", area)
		}
		if len(operations) == 0 {
			return fmt.Errorf("changes.%s: expected added, modified or removed", area)
		}
		seen := make(map[string]bool)
		for operation, names := range operations {
			if operation != "added" && operation != "modified" && operation != "removed" {
				return fmt.Errorf("changes.%s: unknown operation %q", area, operation)
			}
			if len(names) == 0 {
				return fmt.Errorf("changes.%s.%s: empty list", area, operation)
			}
			for _, name := range names {
				if seen[name] {
					return fmt.Errorf("changes.%s: repeated object %q", area, name)
				}
				seen[name] = true
			}
		}
	}
	return nil
}

// ChangeOverview groups the whole design by area and exact object name.
// All decisions describe the same change from the current system, even
// when they belong to different branches of the tree.
type ChangeOverview map[string]map[string]*ObjectChange

type ObjectChange struct {
	Operation string   `json:"operation"`
	Decisions []string `json:"decisions"`
}

func (overview ChangeOverview) add(id string, c changes) error {
	for area, operations := range c {
		if overview[area] == nil {
			overview[area] = make(map[string]*ObjectChange)
		}
		for operation, names := range operations {
			for _, name := range names {
				item := overview[area][name]
				if item == nil {
					item = &ObjectChange{Operation: operation}
					overview[area][name] = item
				} else if item.Operation != operation {
					return fmt.Errorf("changes.%s: conflicting operations for %q: %s %s, %s %s",
						area, name, item.Decisions[0], item.Operation, id, operation)
				}
				item.Decisions = append(item.Decisions, id)
			}
		}
	}
	return nil
}
