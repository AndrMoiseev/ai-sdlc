package setup

import (
	"encoding/json"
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

var roleNames = agent.Roles
var defaultRoles = agent.DefaultRoles

func textValue(value any) bool {
	text, ok := value.(string)
	return ok && text != "" && strings.TrimSpace(text) == text &&
		!strings.ContainsFunc(text, func(char rune) bool { return char < 32 })
}

func configuredRoles(project string) (object, any, error) {
	path := filepath.Join(project, ".sdd", "settings.json")
	raw, err := optionalBytes(path)
	if err != nil || raw == nil {
		return object{}, nil, err
	}
	value, err := decodeJSON(raw, nil)
	if err != nil {
		return nil, nil, err
	}
	settings := asObject(value)
	if settings == nil {
		return nil, nil, errors.New("settings.json must contain an object")
	}
	if settings["schema_version"] != json.Number("1") {
		return nil, nil, errors.New("settings.json requires schema_version: 1")
	}
	agents := object{}
	if value, exists := settings["subagents"]; exists {
		agents = asObject(value)
		if agents == nil {
			return nil, nil, errors.New("subagents must be an object")
		}
	}
	roles := object{}
	for key, value := range agents {
		if key != "roles" {
			return nil, nil, errors.New("Unknown subagents field; supported: roles")
		}
		roles = asObject(value)
		if roles == nil {
			return nil, nil, errors.New("subagents.roles must be an object")
		}
	}
	for role, name := range roles {
		if !slices.Contains(roleNames, role) {
			return nil, nil, fmt.Errorf("Unknown SDD role: %s", role)
		}
		if text := asString(name); text == "" || strings.TrimSpace(text) != text {
			return nil, nil, fmt.Errorf("Agent name for %s must be a nonempty string", role)
		}
	}
	return roles, object{"path": resolve(path), "sha256": digest(raw)}, nil
}

func rolePresets() object {
	value, _ := decodeJSON(defaultRoles, nil)
	return asObject(asObject(value)["roles"])
}

// Increment when changes to role setup rules invalidate earlier inspections.
const roleContractVersion = 2

func inspectCommand(args arguments) (object, error) {
	return inspectProject(".", args.value("user-agent-dir"), args.values("names"))
}

func inspectProject(root, userDirectory string, requested []string) (object, error) {
	project, err := projectDirectory(root, "project_root must be a directory")
	if err != nil {
		return nil, err
	}
	roles, settings, err := configuredRoles(project)
	if err != nil {
		return nil, err
	}
	names := sortedUnique(requested)
	for _, name := range names {
		if !textValue(name) {
			return nil, errors.New("names must contain agent names")
		}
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
	presets := rolePresets()
	requested = append([]string{}, names...)
	roleRows := make([]object, 0, len(roleNames))
	for _, role := range roleNames {
		preset := asObject(presets[role])
		current, present := roles[role]
		if present {
			requested = append(requested, asString(current))
		}
		requested = append(requested, asString(preset["agent"]))
		roleRows = append(roleRows, object{"role": role, "present": present, "current": current,
			"default": preset["agent"], "profile_default": preset["codex"]})
	}
	agents := object{}
	for _, name := range sortedUnique(requested) {
		entry := catalog[name]
		if entry == nil {
			entry = object{"name": name, "scope": "missing", "path": nil, "model": nil, "effort": nil, "sha256": nil}
		}
		agents[name] = entry
	}
	result := object{
		"schema_version": 1, "project_root": project, "host": "codex",
		"inputs": object{"project_root": project, "host": "codex",
			"user_agent_dir": userDirectory, "names": names},
		"roles": roleRows, "agents": agents,
		"evidence": object{"settings": settings, "agents": evidence, "role_contract_version": roleContractVersion, "defaults": digest(defaultRoles)},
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
