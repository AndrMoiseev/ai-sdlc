// Package agent reads SDD settings and resolves roles to named launch profiles.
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
)

type object = map[string]any

//go:embed defaults.json
var profileDefaults []byte

var defaultProfiles, profileByRole = loadProfiles()

func loadProfiles() (map[string]Profile, map[string]string) {
	var presets map[string]struct {
		Roles   []string
		Profile object
	}
	if err := json.Unmarshal(profileDefaults, &presets); err != nil {
		panic(err)
	}
	profiles := make(map[string]Profile, len(presets))
	roles := map[string]string{}
	for name, preset := range presets {
		profile, err := ParseProfile(preset.Profile)
		if err != nil {
			panic(fmt.Errorf("default profile %s: %w", name, err))
		}
		profiles[name] = profile
		for _, role := range preset.Roles {
			if _, exists := roles[role]; exists {
				panic("duplicate SDD role: " + role)
			}
			roles[role] = name
		}
	}
	return profiles, roles
}

func RoleProfiles() map[string]string { return maps.Clone(profileByRole) }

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

// Fields is the complete profile as stored in either settings file.
func (p Profile) Fields() object {
	fields := object{"cli": p.CLI}
	if p.CLI == CodexCLI {
		fields["model"], fields["effort"] = nil, nil
		if p.Model != "" {
			fields["model"] = p.Model
		}
		if p.Effort != "" {
			fields["effort"] = p.Effort
		}
	} else if len(p.Args) > 0 {
		fields["args"] = p.Args
	}
	return fields
}

// Each file contributes whole profiles. Absence is distinct from an explicit
// profile with exactly the same parameters as the lower level.
type Settings struct {
	Profiles       map[string]Profile
	CompletedSteps []string
	Reconfigure    bool
	Apply          ApplySettings
	ApplyError     error
	Source         object
}

const SettingsPath = ".sdd/settings.json"

func UserRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(home) {
		return "", errors.New("expected an absolute home directory for SDD user settings")
	}
	return absolute(home), nil
}

type ProfileSetting struct {
	Profile
	Source string
}

// ProfileLevels supplies both the setup table and the launch decision.
func ProfileLevels(name string, user, project Settings) map[string]ProfileSetting {
	preset, ok := defaultProfiles[name]
	if !ok {
		return nil
	}
	selected := ProfileSetting{preset, "default"}
	levels := map[string]ProfileSetting{"default": selected}
	if profile, ok := project.Profiles[name]; ok {
		selected = ProfileSetting{profile, "project"}
	}
	levels["project"] = selected
	if profile, ok := user.Profiles[name]; ok {
		selected = ProfileSetting{profile, "user"}
	}
	levels["user"] = selected
	return levels
}

// ParseProfile validates the same settings for setup, resolution and launch.
func ParseProfile(fields object) (Profile, error) {
	name, _ := fields["cli"].(string)
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, "-") ||
		strings.ContainsRune(name, '/') || strings.ContainsFunc(name, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) {
		return Profile{}, fmt.Errorf("expected one executable name from PATH, got %q", name)
	}
	if name == CodexCLI {
		model, hasModel := fields["model"]
		effort, hasEffort := fields["effort"]
		if len(fields) != 3 || !hasModel || !hasEffort ||
			(model != nil && (!cleanText(model) || model == "inherit")) || (effort != nil && !cleanText(effort)) {
			return Profile{}, errors.New("codex requires only cli, model and effort; use null for inheritance")
		}
		profile := Profile{CLI: name}
		profile.Model, _ = model.(string)
		profile.Effort, _ = effort.(string)
		return profile, ValidateModelSettings(profile.Model, profile.Effort)
	}
	for key := range fields {
		if key != "cli" && key != "args" {
			return Profile{}, fmt.Errorf("unknown launch field %q", key)
		}
	}
	profile := Profile{CLI: name}
	raw, present := fields["args"]
	if !present {
		return profile, nil
	}
	switch values := raw.(type) {
	case []string:
		profile.Args = slices.Clone(values)
	case []any:
		for i, value := range values {
			arg, ok := value.(string)
			if !ok {
				return Profile{}, fmt.Errorf("args[%d] must be a string", i)
			}
			profile.Args = append(profile.Args, arg)
		}
	default:
		return Profile{}, errors.New("args must be an array of strings")
	}
	for i, arg := range profile.Args {
		if strings.IndexByte(arg, 0) >= 0 {
			return Profile{}, fmt.Errorf("args[%d] contains NUL", i)
		}
	}
	return profile, nil
}

func ReadSettings(root string) (Settings, error) {
	p := filepath.Join(root, SettingsPath)
	b, e := os.ReadFile(p)
	if os.IsNotExist(e) {
		return ParseSettings(object{"schema_version": json.Number("1")}, nil), nil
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

// ParseSettings checks the shared envelope once. A malformed profile disables
// all commands at this level, independently of errors in the apply group.
func ParseSettings(value any, decodeErr error) Settings {
	m, _ := value.(object)
	if decodeErr != nil {
		return Settings{Reconfigure: true, ApplyError: decodeErr}
	}
	if m["schema_version"] != json.Number("1") {
		return Settings{Reconfigure: true, ApplyError: errors.New("expected schema_version 1")}
	}
	settings := Settings{Reconfigure: true}
	if fields, ok := optionalObject(m, "apply"); ok {
		settings.Apply, settings.ApplyError = ParseApplySettings(fields)
	} else {
		settings.ApplyError = errors.New("apply must be a project settings object")
	}
	completed, ok := completedSteps(m)
	if !ok {
		return settings
	}
	settings.CompletedSteps = completed
	agents, ok := optionalObject(m, "subagents")
	if !ok {
		return settings
	}
	for k := range agents {
		if k != "profiles" {
			return settings
		}
	}
	profiles, ok := optionalObject(agents, "profiles")
	if !ok {
		return settings
	}
	parsed := make(map[string]Profile, len(profiles))
	for name, value := range profiles {
		if _, ok := defaultProfiles[name]; !ok {
			return settings
		}
		fields, _ := value.(object)
		profile, err := ParseProfile(fields)
		if err != nil {
			return settings
		}
		parsed[name] = profile
	}
	settings.Profiles = parsed
	settings.Reconfigure = false
	return settings
}
