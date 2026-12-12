package setup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/agent"
	"github.com/BurntSushi/toml"
)

func textValue(value any) bool {
	text, ok := value.(string)
	return ok && text != "" && strings.TrimSpace(text) == text &&
		!strings.ContainsFunc(text, func(char rune) bool { return char < 32 })
}

// Increment when changes to profile setup rules invalidate earlier inspections.
const roleContractVersion = 6

func roleProfiles(presets map[string]agent.ProfilePreset) object {
	roles := object{}
	for name, preset := range presets {
		for _, role := range preset.Roles {
			roles[role] = name
		}
	}
	return roles
}

func inspectCommand(args arguments) (object, error) {
	return inspectProject(".", args.value("user-agent-dir"))
}

func inspectProject(root, userDirectory string) (object, error) {
	project, err := projectDirectory(root, "project_root must be a directory")
	if err != nil {
		return nil, err
	}
	settings, err := settingsFile(project)
	if err != nil {
		return nil, err
	}
	if userDirectory == "" {
		base := os.Getenv("CODEX_HOME")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, err
			}
			base = filepath.Join(home, ".codex")
		}
		userDirectory = filepath.Join(base, "agents")
	}
	userDirectory = resolve(userDirectory)
	local, localEvidence, err := scanAgents(filepath.Join(project, ".codex", "agents"), "project")
	if err != nil {
		return nil, err
	}
	catalog, evidence, err := scanAgents(userDirectory, "user")
	if err != nil {
		return nil, err
	}
	for name, entry := range local {
		catalog[name] = entry
	}
	for path, hash := range localEvidence {
		evidence[path] = hash
	}
	presets := agent.ProfilePresets()
	agents := object{}
	for name, preset := range presets {
		entry := catalog[name]
		if entry == nil {
			entry = object{"name": name, "scope": "missing", "path": nil, "model": nil, "effort": nil, "sha256": nil}
		}
		profile := settings.Command(name).Fields()
		profile["codex"] = entry
		profile["profile_default"] = preset.Codex
		agents[name] = profile
	}
	result := object{
		"schema_version": 1, "project_root": project, "host": "herdr",
		"inputs": object{"project_root": project, "host": "herdr", "user_agent_dir": userDirectory},
		"roles":  roleProfiles(presets), "agents": agents,
		"evidence": object{"settings": settings.Source, "agents": evidence, "role_contract_version": roleContractVersion, "defaults": identity(presets)},
	}
	if settings.Reconfigure {
		result["reconfigure_profiles"] = true
	}
	result["snapshot"] = identity(result)
	return result, nil
}

func sortedUnique(values []string) []string {
	result := append([]string{}, values...)
	slices.Sort(result)
	return slices.Compact(result)
}

func scanAgents(root, scope string) (map[string]object, object, error) {
	records, evidence := map[string]object{}, object{}
	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return records, evidence, nil
	}
	if err != nil {
		return nil, nil, err
	}
	paths := []string{}
	for _, entry := range entries {
		if !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), ".toml") {
			paths = append(paths, filepath.Join(root, entry.Name()))
		}
	}
	slices.Sort(paths)
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, nil, err
		}
		data, err := parseAgent(raw, path)
		if err != nil {
			return nil, nil, err
		}
		name := asString(data["name"])
		if records[name] != nil {
			return nil, nil, fmt.Errorf("Duplicate agent name %s in %s", pythonString(name), root)
		}
		hash := digest(raw)
		evidence[resolve(path)] = hash
		records[name] = object{"name": name, "scope": scope, "path": absolute(path), "model": data["model"],
			"effort": data["model_reasoning_effort"], "sha256": hash}
	}
	return records, evidence, nil
}

func parseAgent(raw []byte, path string) (object, error) {
	raw = unbom(raw)
	if !utf8.Valid(raw) {
		return nil, fmt.Errorf("invalid UTF-8 profile: %s", path)
	}
	data := object{}
	if _, err := toml.Decode(string(raw), &data); err != nil {
		return nil, err
	}
	if !textValue(data["name"]) || !textValue(data["description"]) {
		return nil, fmt.Errorf("profile requires name and description: %s", path)
	}
	if _, ok := data["developer_instructions"].(string); !ok {
		return nil, fmt.Errorf("missing developer_instructions: %s", path)
	}
	for _, field := range []string{"model", "model_reasoning_effort"} {
		if v, present := data[field]; present && !textValue(v) {
			return nil, fmt.Errorf("invalid %s: %s", field, path)
		}
	}
	return data, nil
}
