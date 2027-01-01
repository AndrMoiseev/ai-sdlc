// Package mise resolves tools managed by mise for SDD commands.
package mise

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Binary struct {
	Path, Provider, Version, RequestedVersion string
}

type installation struct {
	Version           string
	RequestedVersion  string `json:"requested_version"`
	InstallPath       string `json:"install_path"`
	Active, Installed bool
	Source            struct{ Path string }
}

func (i installation) managed() bool {
	return i.Active && i.Installed && i.Source.Path != "" && filepath.IsAbs(i.InstallPath) &&
		i.Version != "" && !strings.HasPrefix(i.Version, "path:") && i.Version != "system" &&
		!strings.HasPrefix(i.RequestedVersion, "path:") && i.RequestedVersion != "system"
}

func (i installation) binary(provider, path string) (Binary, error) {
	path = strings.TrimSpace(path)
	if !filepath.IsAbs(path) {
		return Binary{}, fmt.Errorf("mise returned a relative executable path for %s", provider)
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return Binary{}, err
	}
	base, err := filepath.EvalSymlinks(i.InstallPath)
	if err != nil {
		return Binary{}, err
	}
	rel, err := filepath.Rel(base, resolved)
	if err != nil || !filepath.IsLocal(rel) || rel == "." {
		return Binary{}, fmt.Errorf("%s must resolve to the configured mise installation", provider)
	}
	return Binary{resolved, provider, i.Version, i.RequestedVersion}, nil
}

// GlobalBinary runs mise outside the project so a project pin cannot shadow a
// global one. Verify the executable belongs to the configured installation.
func GlobalBinary(name string, run func(...string) (string, error)) (Binary, error) {
	lookup := func(args ...string) (string, error) {
		return run(append([]string{"-C", os.TempDir()}, args...)...)
	}
	provider, err := lookup("which", "--plugin", name)
	if err != nil {
		return Binary{}, err
	}
	provider = strings.TrimSpace(provider)
	data, err := lookup("ls", "--global", "--current", "--json", provider)
	if err != nil {
		return Binary{}, err
	}
	var records []installation
	if err := json.Unmarshal([]byte(data), &records); err != nil {
		return Binary{}, err
	}
	for _, record := range records {
		if !record.managed() {
			continue
		}
		path, err := lookup("which", "--tool", provider+"@"+record.Version, name)
		if err != nil {
			return Binary{}, err
		}
		return record.binary(provider, path)
	}
	return Binary{}, fmt.Errorf("install %s through global mise", name)
}
