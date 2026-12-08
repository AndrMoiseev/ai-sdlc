package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

// SessionProfile selects an independent CLI for the architecture audit explorer.
type SessionProfile struct {
	Adapter string `json:"adapter"`
	Model   string `json:"model,omitempty"`
	Effort  string `json:"effort,omitempty"`
	Sandbox string `json:"sandbox"`
}

var modelID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:/-]*$`)

func ParseSessionProfile(value any) (*SessionProfile, error) {
	fields, ok := value.(map[string]any)
	if !ok {
		return nil, errors.New("agent_session must contain a profile")
	}
	for key, v := range fields {
		if !slices.Contains([]string{"adapter", "model", "effort", "sandbox"}, key) || !cleanText(v) {
			return nil, fmt.Errorf("invalid agent_session field %q", key)
		}
	}
	p := &SessionProfile{}
	p.Adapter, _ = fields["adapter"].(string)
	p.Sandbox, _ = fields["sandbox"].(string)
	p.Model, _ = fields["model"].(string)
	p.Effort, _ = fields["effort"].(string)
	if p.Adapter != "hc" || !slices.Contains([]string{"read-only", "workspace-write", "approve-for-me", "danger-full-access"}, p.Sandbox) {
		return nil, errors.New("expected hc with an explicit Codex mode: read-only, workspace-write, approve-for-me, or danger-full-access")
	}
	if p.Model != "" && (!modelID.MatchString(p.Model) || p.Model == "inherit") {
		return nil, errors.New("expected explicit Codex model ID; omit model for the CLI default")
	}
	if !slices.Contains([]string{"", "none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra"}, p.Effort) {
		return nil, errors.New("invalid Codex effort")
	}
	return p, nil
}

// SessionSelection uses the nearest project's settings, including an unset selection.
func SessionSelection(directory string) (string, *SessionProfile, error) {
	for {
		b, err := os.ReadFile(filepath.Join(directory, ".sdd", "settings.json"))
		if err == nil {
			profile, err := sessionProfileFromSettings(b)
			return directory, profile, err
		}
		if !os.IsNotExist(err) {
			return "", nil, err
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return "", nil, nil
		}
		directory = parent
	}
}

func sessionProfileFromSettings(b []byte) (*SessionProfile, error) {
	value, err := fromJSON(b)
	if err != nil {
		return nil, err
	}
	settings, ok := value.(object)
	if !ok || settings["schema_version"] != json.Number("1") {
		return nil, errors.New("expected settings schema_version 1")
	}
	if v, exists := settings["agent_session"]; exists {
		return ParseSessionProfile(v)
	}
	return nil, nil
}
