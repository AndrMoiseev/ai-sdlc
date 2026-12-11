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
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
)

//go:embed defaults.json
var DefaultRoles []byte

var Roles = []string{"sdd-spec.architect", "sdd-spec.explorer", "sdd-apply.explorer", "sdd-spec.reviewer", "sdd-spec.editor", "sdd-apply.executor", "sdd-apply.reviewer"}

type object = map[string]any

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
func mapping(m object, k, msg string) (object, error) {
	if v, ok := m[k]; ok {
		if o, ok := v.(map[string]any); ok {
			return o, nil
		}
		return nil, errors.New(msg)
	}
	return object{}, nil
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

// Settings holds role assignments and the command selected for each named profile.
type Settings struct {
	Roles    object
	Profiles map[string]Command
	Source   object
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
	var settings Settings
	p := filepath.Join(root, ".sdd", "settings.json")
	b, e := os.ReadFile(p)
	if os.IsNotExist(e) {
		return settings, nil
	}
	if e != nil {
		return settings, e
	}
	v, e := fromJSON(b)
	if e != nil {
		return settings, e
	}
	m, ok := v.(map[string]any)
	if !ok {
		return settings, errors.New("settings.json must contain an object")
	}
	if m["schema_version"] != json.Number("1") {
		return settings, errors.New("settings.json requires schema_version: 1")
	}
	agents, e := mapping(m, "subagents", "subagents must be an object")
	if e != nil {
		return settings, e
	}
	for k := range agents {
		if k != "roles" && k != "profiles" {
			return settings, errors.New("unknown subagents field; supported: roles, profiles")
		}
	}
	settings.Roles, e = mapping(agents, "roles", "subagents.roles must be an object")
	if e != nil {
		return settings, e
	}
	for role, name := range settings.Roles {
		if !slices.Contains(Roles, role) {
			return settings, fmt.Errorf("Unknown SDD role: %s", role)
		}
		if !cleanText(name) {
			return settings, fmt.Errorf("Agent name for %s must be a nonempty string", role)
		}
	}
	profiles, e := mapping(agents, "profiles", "subagents.profiles must be an object")
	if e != nil {
		return settings, e
	}
	settings.Profiles = make(map[string]Command, len(profiles))
	for name, value := range profiles {
		fields, ok := value.(object)
		if !cleanText(name) || !ok {
			return settings, fmt.Errorf("profile %q requires a name and a launch definition", name)
		}
		command, err := ParseCommand(fields)
		if err != nil {
			return settings, fmt.Errorf("profile %q: %w", name, err)
		}
		settings.Profiles[name] = command
	}
	settings.Source = evidence(p, b)
	return settings, nil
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
