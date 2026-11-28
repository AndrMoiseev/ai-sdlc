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
	if p.Adapter != "herdr" || !slices.Contains([]string{"workspace-write", "read-only"}, p.Sandbox) {
		return nil, errors.New("expected herdr with an explicit workspace-write or read-only sandbox")
	}
	if p.Model != "" && (!modelID.MatchString(p.Model) || p.Model == "inherit") {
		return nil, errors.New("expected explicit Codex model ID; omit model for the CLI default")
	}
	if !slices.Contains([]string{"", "none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra"}, p.Effort) {
		return nil, errors.New("invalid Codex effort")
	}
	return p, nil
}

func SessionSelection(root string) (*SessionProfile, error) {
	b, err := os.ReadFile(filepath.Join(root, ".sdd", "settings.json"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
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
