// Package agent resolves SDD roles to named launch profiles.
package agent

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
)

type object = map[string]any

//go:embed defaults.json
var profileDefaults []byte

// ProfilePreset groups all roles that share one launch configuration.
type ProfilePreset struct {
	Roles []string `json:"roles"`
	Codex object   `json:"codex"`
}

var profilePresets, profileByRole = loadProfilePresets()

func loadProfilePresets() (map[string]ProfilePreset, map[string]string) {
	var presets map[string]ProfilePreset
	if err := json.Unmarshal(profileDefaults, &presets); err != nil {
		panic(err)
	}
	names := map[string]string{}
	for name, preset := range presets {
		for _, role := range preset.Roles {
			if _, exists := names[role]; exists {
				panic("duplicate SDD role: " + role)
			}
			names[role] = name
		}
	}
	return presets, names
}

// ProfilePresets returns a snapshot for setup, independent of the resolver.
func ProfilePresets() map[string]ProfilePreset {
	presets := make(map[string]ProfilePreset, len(profilePresets))
	for name, preset := range profilePresets {
		presets[name] = ProfilePreset{Roles: slices.Clone(preset.Roles), Codex: maps.Clone(preset.Codex)}
	}
	return presets
}

func cleanText(v any) bool { s, ok := v.(string); return ok && s != "" && s == strings.TrimSpace(s) }
func absolute(path string) string {
	p, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	if r, e := filepath.EvalSymlinks(p); e == nil {
		return r
	}
	return p
}
func evidence(path string, b []byte) object {
	return object{"path": absolute(path), "sha256": fmt.Sprintf("%x", sha256.Sum256(b))}
}
func decodeValue(d *json.Decoder) (any, error) {
	t, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch t {
	case json.Delim('{'):
		m := object{}
		for d.More() {
			k, err := d.Token()
			if err != nil {
				return nil, err
			}
			name := k.(string)
			if _, ok := m[name]; ok {
				return nil, fmt.Errorf("Duplicate JSON key: %s", name)
			}
			v, err := decodeValue(d)
			if err != nil {
				return nil, err
			}
			m[name] = v
		}
		_, err = d.Token()
		return m, err
	case json.Delim('['):
		a := []any{}
		for d.More() {
			v, err := decodeValue(d)
			if err != nil {
				return nil, err
			}
			a = append(a, v)
		}
		_, err = d.Token()
		return a, err
	}
	return t, nil
}
func fromJSON(b []byte) (any, error) {
	if !utf8.Valid(b) {
		return nil, errors.New("invalid UTF-8 in JSON")
	}
	d := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf})))
	d.UseNumber()
	v, err := decodeValue(d)
	if err == nil {
		if _, e := d.Token(); e != io.EOF {
			return nil, errors.New("Unexpected trailing JSON data")
		}
	}
	return v, err
}
func optionalObject(m object, key string) (object, bool) {
	v, present := m[key]
	o, ok := v.(object)
	return o, !present || ok
}

const CodexCLI = "codex"

// Command describes the executable and literal arguments selected for a profile.
type Command struct {
	CLI  string   `json:"cli"`
	Args []string `json:"args,omitempty"`
}

func (c Command) Fields() object {
	fields := object{"cli": c.CLI}
	if len(c.Args) > 0 {
		fields["args"] = c.Args
	}
	return fields
}

// Settings holds the effective project settings and the original file identity.
type Settings struct {
	Profiles       map[string]Command
	CompletedSteps []string
	Reconfigure    bool
	Source         object
}

func (s Settings) Command(name string) Command {
	if command, ok := s.Profiles[name]; ok {
		return command
	}
	return Command{CLI: CodexCLI}
}

// ParseCommand validates the JSON fields shared by setup and session launch.
func ParseCommand(fields object) (Command, error) {
	name, _ := fields["cli"].(string)
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, "-") ||
		strings.ContainsRune(name, '/') || strings.ContainsFunc(name, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) {
		return Command{}, fmt.Errorf("expected one executable name from PATH, got %q", name)
	}
	for key := range fields {
		if key != "cli" && key != "args" {
			return Command{}, fmt.Errorf("unknown launch field %q", key)
		}
	}
	command := Command{CLI: name}
	raw, present := fields["args"]
	if !present {
		return command, nil
	}
	if name == CodexCLI {
		return Command{}, errors.New("args is only supported for custom CLIs")
	}
	switch values := raw.(type) {
	case []string:
		command.Args = slices.Clone(values)
	case []any:
		for i, value := range values {
			arg, ok := value.(string)
			if !ok {
				return Command{}, fmt.Errorf("args[%d] must be a string", i)
			}
			command.Args = append(command.Args, arg)
		}
	default:
		return Command{}, errors.New("args must be an array of strings")
	}
	for i, arg := range command.Args {
		if strings.IndexByte(arg, 0) >= 0 {
			return Command{}, fmt.Errorf("args[%d] contains NUL", i)
		}
	}
	return command, nil
}

func ReadSettings(root string) (Settings, error) {
	p := filepath.Join(root, ".sdd", "settings.json")
	b, e := os.ReadFile(p)
	if os.IsNotExist(e) {
		return Settings{}, nil
	}
	if e != nil {
		return Settings{}, e
	}
	settings := ParseSettings(fromJSON(b))
	settings.Source = evidence(p, b)
	return settings, nil
}

func completedSteps(m object) ([]string, bool) {
	setup, ok := optionalObject(m, "setup")
	if !ok {
		return nil, false
	}
	raw, present := setup["completed_steps"]
	if !present {
		return nil, true
	}
	steps, ok := raw.([]any)
	if !ok {
		return nil, false
	}
	var completed []string
	for _, row := range steps {
		step, _ := row.(string)
		if step == "" || slices.Contains(completed, step) {
			return nil, false
		}
		completed = append(completed, step)
	}
	return completed, true
}

// ParseSettings accepts only the current format. A malformed file must never
// activate even a subset of its launch commands.
func ParseSettings(value any, decodeErr error) Settings {
	m, _ := value.(object)
	if decodeErr != nil || m["schema_version"] != json.Number("1") {
		return Settings{Reconfigure: true}
	}
	completed, ok := completedSteps(m)
	if !ok {
		return Settings{Reconfigure: true}
	}
	defaults := Settings{Reconfigure: true, CompletedSteps: completed}
	agents, ok := optionalObject(m, "subagents")
	if !ok {
		return defaults
	}
	for k := range agents {
		if k != "profiles" {
			return defaults
		}
	}
	profiles, ok := optionalObject(agents, "profiles")
	if !ok {
		return defaults
	}
	commands := make(map[string]Command, len(profiles))
	for name, value := range profiles {
		if _, ok := profilePresets[name]; !ok {
			return defaults
		}
		fields, _ := value.(object)
		command, err := ParseCommand(fields)
		if err != nil {
			return defaults
		}
		commands[name] = command
	}
	return Settings{Profiles: commands, CompletedSteps: completed}
}

func definitions(project, user, name string) (object, object, error) {
	for _, dir := range []string{filepath.Join(project, ".codex", "agents"), user} {
		entries, e := os.ReadDir(dir)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return nil, nil, e
		}
		var found, source object
		for _, file := range entries {
			if file.IsDir() || !strings.EqualFold(filepath.Ext(file.Name()), ".toml") {
				continue
			}
			path := filepath.Join(dir, file.Name())
			b, e := os.ReadFile(path)
			if e != nil {
				return nil, nil, e
			}
			m := object{}
			if _, e = toml.Decode(string(bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf})), &m); e != nil {
				return nil, nil, fmt.Errorf("Invalid agent TOML %s: %v", path, e)
			}
			if m["name"] == name {
				if found != nil {
					return nil, nil, fmt.Errorf("Duplicate agent name '%s' in %s", name, dir)
				}
				found = m
				source = evidence(path, b)
				source["name"] = name
			}
		}
		if found != nil {
			if !cleanText(found["description"]) {
				return nil, nil, fmt.Errorf("%v: description is required", source["path"])
			}
			if _, ok := found["developer_instructions"].(string); !ok {
				return nil, nil, fmt.Errorf("%v: developer_instructions is required", source["path"])
			}
			return found, source, nil
		}
	}
	return nil, nil, nil
}
