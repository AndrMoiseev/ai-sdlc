package mise

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

// ProjectTools includes versions declared in this checkout even when their
// binaries are missing. A global version of the same tool cannot satisfy them.
type ProjectTools struct {
	root    string
	run     func(...string) (string, error)
	records map[string][]installation
}

func ListProjectTools(root string, run func(...string) (string, error)) (ProjectTools, error) {
	tools := ProjectTools{root: root, run: run}
	data, err := run("ls", "--current", "--json")
	if err != nil {
		return tools, err
	}
	err = json.Unmarshal([]byte(data), &tools.records)
	return tools, err
}

func (tools ProjectTools) projectSource(source string) bool {
	if source == "" {
		return false
	}
	if !filepath.IsAbs(source) {
		source = filepath.Join(tools.root, source)
	}
	source, err := filepath.EvalSymlinks(source)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(tools.root, source)
	return err == nil && filepath.IsLocal(rel) && rel != "."
}

// A missing tool can disappear from mise ls when its version cannot be
// resolved. Read its configured request before suggesting a config change.
func (tools ProjectTools) RequestedVersion(provider string) (string, error) {
	versions := tools.records[provider]
	if len(versions) == 1 && tools.projectSource(versions[0].Source.Path) {
		return versions[0].RequestedVersion, nil
	}
	data, err := tools.run("tool", provider, "--json")
	if err != nil {
		return "", err
	}
	var tool struct {
		Requested []string              `json:"requested_versions"`
		Source    struct{ Path string } `json:"config_source"`
	}
	if err := json.Unmarshal([]byte(data), &tool); err != nil {
		return "", err
	}
	if !tools.projectSource(tool.Source.Path) {
		return "", nil
	}
	if len(tool.Requested) != 1 {
		return "", fmt.Errorf("expected one project version for %s", provider)
	}
	return tool.Requested[0], nil
}

func (tools ProjectTools) Binary(name string) (Binary, error) {
	provider, err := tools.run("which", "--plugin", name)
	if err != nil {
		return Binary{}, err
	}
	provider = strings.TrimSpace(provider)
	version, err := tools.run("which", "--version", name)
	if err != nil {
		return Binary{}, err
	}
	for _, record := range tools.records[provider] {
		if !record.managed() || record.Version != strings.TrimSpace(version) || !tools.projectSource(record.Source.Path) {
			continue
		}
		path, err := tools.run("which", name)
		if err != nil {
			return Binary{}, err
		}
		return record.binary(provider, path)
	}
	return Binary{}, fmt.Errorf("configure and install %s through project mise", name)
}
