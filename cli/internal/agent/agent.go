// Package agent resolves SDD roles to Codex profiles in the project and user catalogs.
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
func settings(root string) (object, any, error) {
	p := filepath.Join(root, ".sdd", "settings.json")
	b, e := os.ReadFile(p)
	if os.IsNotExist(e) {
		return object{}, nil, nil
	}
	if e != nil {
		return nil, nil, e
	}
	v, e := fromJSON(b)
	if e != nil {
		return nil, nil, e
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, nil, errors.New("settings.json must contain an object")
	}
	if m["schema_version"] != json.Number("1") {
		return nil, nil, errors.New("settings.json requires schema_version: 1")
	}
	agents, e := mapping(m, "subagents", "subagents must be an object")
	if e != nil {
		return nil, nil, e
	}
	for k := range agents {
		if k != "roles" {
			return nil, nil, errors.New("Unknown subagents field; supported: roles")
		}
	}
	roles, e := mapping(agents, "roles", "subagents.roles must be an object")
	if e != nil {
		return nil, nil, e
	}
	for role, name := range roles {
		if !slices.Contains(Roles, role) {
			return nil, nil, fmt.Errorf("Unknown SDD role: %s", role)
		}
		if !cleanText(name) {
			return nil, nil, fmt.Errorf("Agent name for %s must be a nonempty string", role)
		}
	}
	return roles, evidence(p, b), nil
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
