package agent

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

// Profile holds the effective launch parameters for an independent worker.
type Profile struct {
	Command
	Name    string `json:"profile"`
	Model   string `json:"model,omitempty"`
	Effort  string `json:"reasoning_effort,omitempty"`
	Adapter string `json:"adapter"`
	Sandbox string `json:"sandbox,omitempty"`
}

var modelID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:/-]*$`)

const SandboxMode = "approve-for-me"

// ValidateModelSettings accepts empty fields for the profile's inheritance rules.
func ValidateModelSettings(model, effort string) error {
	if model != "" && !modelID.MatchString(model) {
		return fmt.Errorf("invalid Codex model %q", model)
	}
	if !slices.Contains([]string{"", "none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra"}, effort) {
		return fmt.Errorf("invalid reasoning effort %q", effort)
	}
	return nil
}

func ProjectRoot(cwd string) (string, error) {
	start := absolute(cwd)
	for dir := start; ; dir = filepath.Dir(dir) {
		for _, marker := range []string{".sdd/settings.json", ".codex/agents", ".git"} {
			if _, err := os.Stat(filepath.Join(dir, marker)); err == nil {
				return dir, nil
			} else if !os.IsNotExist(err) {
				return "", err
			}
		}
		if dir == filepath.Dir(dir) {
			return start, nil
		}
	}
}

func ReadProfile(project, name string, parentModel, parentEffort string) (Profile, object, error) {
	settings, err := ReadSettings(project)
	if err != nil {
		return Profile{}, nil, err
	}
	return settings.readProfile(project, name, parentModel, parentEffort)
}

func (s Settings) readProfile(project, name, parentModel, parentEffort string) (Profile, object, error) {
	profile := Profile{Command: s.Command(name), Name: name, Adapter: "hc"}
	if !cleanText(name) {
		return profile, nil, errors.New("a profile name is required")
	}
	if profile.CLI != CodexCLI {
		return profile, object{"name": name, "path": s.Source["path"], "sha256": s.Source["sha256"]}, nil
	}
	profile.Sandbox = SandboxMode
	home := os.Getenv("CODEX_HOME")
	if home == "" {
		dir, err := os.UserHomeDir()
		if err != nil {
			return profile, nil, err
		}
		home = filepath.Join(dir, ".codex")
	}
	data, source, err := definitions(project, filepath.Join(home, "agents"), name)
	if err != nil {
		return profile, nil, err
	}
	if source == nil {
		return profile, nil, fmt.Errorf("Codex profile %q is missing; configure it with sdd-setup", name)
	}
	for _, field := range []string{"model", "model_reasoning_effort"} {
		if value, present := data[field]; present && !cleanText(value) {
			return profile, nil, fmt.Errorf("invalid %s in profile %s", field, name)
		}
	}
	profile.Model, _ = data["model"].(string)
	profile.Effort, _ = data["model_reasoning_effort"].(string)
	if profile.Model == "" || profile.Model == "inherit" {
		if parentModel == "" || parentModel == "inherit" {
			return profile, nil, fmt.Errorf("profile %q inherits its model; supply the observed --parent-model", name)
		}
		profile.Model = parentModel
	}
	if profile.Effort == "" && profile.Model == parentModel {
		profile.Effort = parentEffort
	}
	if err := ValidateModelSettings(profile.Model, profile.Effort); err != nil {
		return profile, nil, fmt.Errorf("profile %q: %w", name, err)
	}
	return profile, source, nil
}

func Resolve(project, role string, opts object) (object, error) {
	if !slices.Contains(Roles, role) {
		return nil, fmt.Errorf("unknown SDD role %q", role)
	}
	project = absolute(project)
	settings, err := ReadSettings(project)
	if err != nil {
		return nil, err
	}
	name, _ := settings.Roles[role].(string)
	if name == "" {
		var defaults struct {
			Roles map[string]struct{ Agent string }
		}
		if err := json.Unmarshal(DefaultRoles, &defaults); err != nil {
			return nil, err
		}
		name = defaults.Roles[role].Agent
	}
	for key, value := range opts {
		if (key != "parent_model" && key != "parent_effort") || !cleanText(value) {
			return nil, fmt.Errorf("invalid profile resolution input %q", key)
		}
	}
	model, _ := opts["parent_model"].(string)
	effort, _ := opts["parent_effort"].(string)
	profile, definition, err := settings.readProfile(project, name, model, effort)
	if err != nil {
		return nil, err
	}
	if profile.CLI != CodexCLI {
		opts = object{}
	}
	return object{"schema_version": 1, "role": role, "project_root": project, "settings": settings.Source,
		"host": "herdr", "mode": "profile", "requested_agent": name, "definition": definition,
		"launch": profile, "resolution": opts}, nil
}

func Run(_ string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sdd skill shared resolve-agent", flag.ContinueOnError)
	flags.SetOutput(stderr)
	role := flags.String("role", "", "SDD role")
	model := flags.String("parent-model", "", "Observed parent model for profile inheritance")
	effort := flags.String("parent-effort", "", "Observed parent effort for the same model")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || *role == "" {
		flags.Usage()
		return 2
	}
	project, err := ProjectRoot(".")
	var result object
	opts := object{}
	if *model != "" {
		opts["parent_model"] = *model
	}
	if *effort != "" {
		opts["parent_effort"] = *effort
	}
	if err == nil {
		result, err = Resolve(project, *role, opts)
	}
	if err != nil {
		json.NewEncoder(stdout).Encode(object{"ok": false, "message": err.Error()})
		return 1
	}
	json.NewEncoder(stdout).Encode(object{"ok": true, "result": result})
	return 0
}
