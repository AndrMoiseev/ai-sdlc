package setup

import (
	"encoding/json"
	"slices"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/agent"
)

const settingsPath = ".sdd/settings.json"

type projectSettings struct {
	agent.Settings
	path  string
	data  object
	order fieldOrder
}

func settingsFile(project string) (*projectSettings, error) {
	path, err := safeTarget(project, settingsPath)
	if err != nil {
		return nil, err
	}
	raw, err := optionalBytes(path)
	if err != nil {
		return nil, err
	}
	return parseSettings(path, raw), nil
}

func parseSettings(path string, raw []byte) *projectSettings {
	s := &projectSettings{path: path, order: fieldOrder{}}
	if raw == nil {
		s.data = object{"schema_version": json.Number("1")}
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
	// project fields when the file is still a readable JSON object.
	if s.data == nil {
		s.data = object{}
		s.order = fieldOrder{"": {"schema_version"}}
	}
	s.data["schema_version"] = json.Number("1")
	s.data["subagents"] = object{"profiles": object{}}
	s.CompletedSteps = slices.DeleteFunc(s.CompletedSteps, func(step string) bool { return step == "roles" })
	if setup := asObject(s.data["setup"]); setup != nil {
		if _, exists := setup["completed_steps"]; exists {
			setup["completed_steps"] = s.CompletedSteps
		}
	} else {
		delete(s.data, "setup")
	}
	return s
}

func (s *projectSettings) renderProfiles(commands map[string]agent.Command) (string, bool) {
	profiles := asObject(asObject(s.data["subagents"])["profiles"])
	changed := s.Reconfigure
	for name, command := range commands {
		current := s.Command(name)
		if current.CLI == command.CLI && slices.Equal(current.Args, command.Args) {
			continue
		}
		if profiles == nil {
			profiles = object{}
			s.data["subagents"] = object{"profiles": profiles}
		}
		profiles[name] = command.Fields()
		changed = true
	}
	if !changed {
		return "", false
	}
	return jsonText(s.data, true, s.order) + "\n", true
}
