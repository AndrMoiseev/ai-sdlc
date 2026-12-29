package setup

import (
	"encoding/json"
	"fmt"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
)

type settingsDocument struct {
	agent.Settings
	root  string
	path  string
	raw   []byte
	data  object
	order fieldOrder
}

func settingsFile(root string) (*settingsDocument, error) {
	path, err := safeTarget(root, agent.SettingsPath)
	if err != nil {
		return nil, err
	}
	raw, err := optionalBytes(path)
	if err != nil {
		return nil, err
	}
	file := parseSettings(path, raw)
	file.root = root
	return file, nil
}

func parseSettings(path string, raw []byte) *settingsDocument {
	s := &settingsDocument{path: path, raw: raw, order: fieldOrder{}}
	if raw == nil {
		s.data = object{"schema_version": json.Number("1")}
		s.Settings = agent.ParseSettings(s.data, nil)
		s.order[""] = []string{"schema_version"}
		return s
	}
	value, err := decodeJSON(raw, s.order)
	s.Settings = agent.ParseSettings(value, err)
	s.Source = object{"path": path, "sha256": digest(raw)}
	s.data = asObject(value)
	if !s.Reconfigure {
		return s
	}

	// Only a reviewed profile plan may write these defaults. Preserve unrelated
	// fields when the file is still a readable JSON object.
	if s.data == nil {
		s.data = object{}
		s.order = fieldOrder{"": {"schema_version"}}
	}
	s.data["schema_version"] = json.Number("1")
	s.data["subagents"] = object{"profiles": object{}}
	if setup := asObject(s.data["setup"]); setup != nil {
		if _, exists := setup["completed_steps"]; exists {
			setup["completed_steps"] = s.CompletedSteps
		}
	} else {
		delete(s.data, "setup")
	}
	return s
}

func (s *settingsDocument) applySummary() object {
	summary := object{}
	if s.Apply.MaxCyclesSource != "" {
		summary["max_cycles"] = object{"value": s.Apply.MaxCycles, "source": s.Apply.MaxCyclesSource}
	}
	if s.Apply.TimeoutMinutesSource != "" {
		summary["timeout_minutes"] = object{"value": s.Apply.TimeoutMinutes, "source": s.Apply.TimeoutMinutesSource}
	}
	if s.ApplyError != nil {
		summary["error"] = s.ApplyError.Error()
	}
	return summary
}

// A missing field preserves its explicit setting. Only a null in the request
// removes it. Check the entire result so a partial repair cannot hide an error.
func (s *settingsDocument) setApply(changes object) (bool, error) {
	raw, present := s.data["apply"]
	current := asObject(raw)
	next := mapCopy(current)
	for _, key := range keys(changes) {
		if key != "max_cycles" && key != "timeout_minutes" {
			return false, fmt.Errorf("unknown setting apply.%s", key)
		}
		if changes[key] == nil {
			delete(next, key)
		} else {
			next[key] = changes[key]
		}
	}
	parsed, err := agent.ParseApplySettings(next)
	if err != nil {
		return false, err
	}
	s.Apply, s.ApplyError = parsed, nil
	if (!present || current != nil) && equal(current, next) {
		return false, nil
	}
	if len(next) == 0 {
		delete(s.data, "apply")
	} else {
		s.data["apply"] = next
	}
	return true, nil
}

// A nil profile removes the setting at this level, restoring inheritance.
func (s *settingsDocument) setProfile(name string, profile *agent.Profile) bool {
	profiles := asObject(asObject(s.data["subagents"])["profiles"])
	current, explicit := s.Profiles[name]
	if profile == nil {
		delete(profiles, name)
		delete(s.Profiles, name)
		return explicit
	}
	if explicit && equal(current.Fields(), profile.Fields()) {
		return false
	}
	if profiles == nil {
		profiles = object{}
		s.data["subagents"] = object{"profiles": profiles}
	}
	if s.Profiles == nil {
		s.Profiles = make(map[string]agent.Profile)
	}
	profiles[name] = profile.Fields()
	s.Profiles[name] = *profile
	return true
}
