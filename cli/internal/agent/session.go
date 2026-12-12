package agent

import (
	"crypto/sha256"
	"encoding/json"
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
	CLI     string   `json:"cli"`
	Args    []string `json:"args,omitempty"`
	Name    string   `json:"profile"`
	Model   string   `json:"model,omitempty"`
	Effort  string   `json:"reasoning_effort,omitempty"`
	Adapter string   `json:"adapter"`
	Sandbox string   `json:"sandbox,omitempty"`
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
	home, err := UserRoot()
	if err != nil {
		return "", err
	}
	start := absolute(cwd)
	for dir := start; dir != home; dir = filepath.Dir(dir) {
		for _, marker := range []string{SettingsPath, ".git"} {
			if _, err := os.Stat(filepath.Join(dir, marker)); err == nil {
				return dir, nil
			} else if !os.IsNotExist(err) {
				return "", err
			}
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}
	return start, nil
}

func ReadProfile(project, name, parentModel, parentEffort string) (Profile, object, error) {
	home, err := UserRoot()
	if err != nil {
		return Profile{}, nil, err
	}
	user, err := ReadSettings(home)
	if err != nil {
		return Profile{}, nil, err
	}
	var local Settings
	if _, found := user.Profiles[name]; !found && absolute(project) != home {
		local, err = ReadSettings(project)
		if err != nil {
			return Profile{}, nil, err
		}
	}
	selected, ok := ProfileLevels(name, user, local)["user"]
	if !ok {
		return Profile{}, nil, fmt.Errorf("unknown SDD profile %q", name)
	}
	source := user.Source
	switch selected.Source {
	case "project":
		source = local.Source
	case "default":
		source = object{"sha256": fmt.Sprintf("%x", sha256.Sum256(profileDefaults))}
	}
	definition := object{"name": name, "source": selected.Source, "path": source["path"], "sha256": source["sha256"]}
	profile := selected.Profile
	profile.Name, profile.Adapter = name, "hc"
	if profile.CLI != CodexCLI {
		return profile, definition, nil
	}
	profile.Sandbox = SandboxMode
	if profile.Model == "" {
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
	return profile, definition, nil
}

func Resolve(project, role string, opts object) (object, error) {
	name, ok := profileByRole[role]
	if !ok {
		return nil, fmt.Errorf("unknown SDD role %q", role)
	}
	project = absolute(project)
	for key, value := range opts {
		if (key != "parent_model" && key != "parent_effort") || !cleanText(value) {
			return nil, fmt.Errorf("invalid profile resolution input %q", key)
		}
	}
	model, _ := opts["parent_model"].(string)
	effort, _ := opts["parent_effort"].(string)
	profile, definition, err := ReadProfile(project, name, model, effort)
	if err != nil {
		return nil, err
	}
	if profile.CLI != CodexCLI {
		opts = object{}
	}
	return object{"schema_version": 1, "role": role, "project_root": project,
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
