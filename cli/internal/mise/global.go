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
	Path, Provider, Version string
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
	var records []struct {
		Version           string
		RequestedVersion  string `json:"requested_version"`
		InstallPath       string `json:"install_path"`
		Active, Installed bool
		Source            struct{ Path string }
	}
	if err := json.Unmarshal([]byte(data), &records); err != nil {
		return Binary{}, err
	}
	for _, record := range records {
		if !record.Active || !record.Installed || record.Source.Path == "" || !filepath.IsAbs(record.InstallPath) ||
			record.Version == "" || strings.HasPrefix(record.Version, "path:") || record.Version == "system" ||
			strings.HasPrefix(record.RequestedVersion, "path:") || record.RequestedVersion == "system" {
			continue
		}
		path, err := lookup("which", "--tool", provider+"@"+record.Version, name)
		if err != nil {
			return Binary{}, err
		}
		path = strings.TrimSpace(path)
		if !filepath.IsAbs(path) {
			return Binary{}, fmt.Errorf("mise which %s returned a relative path", name)
		}
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil {
			return Binary{}, err
		}
		base, err := filepath.EvalSymlinks(record.InstallPath)
		if err != nil {
			return Binary{}, err
		}
		rel, err := filepath.Rel(base, resolved)
		if err == nil && filepath.IsLocal(rel) && rel != "." {
			return Binary{resolved, provider, record.Version}, nil
		}
	}
	return Binary{}, fmt.Errorf("install %s through global mise", name)
}
