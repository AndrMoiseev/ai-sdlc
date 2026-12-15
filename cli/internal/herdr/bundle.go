// Package herdr installs the SDD release's bundled Herdr mods.
package herdr

import (
	"cmp"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Each directory name is the Herdr identity shared by compatible releases.
// Only a breaking change to that mod gets a new name, e.g. sdd-presentation-v2.
//
//go:embed mods package.json open.mjs
var assets embed.FS

const receipt = ".sdd-herdr.json"

type HerdrMod struct {
	Name    string            `json:"name"`
	Version string            `json:"version"`
	Files   map[string]string `json:"files"`
}

var releaseTag = regexp.MustCompile(`^([0-9]+)\.([0-9]+)\.([0-9]+)(?:-rc\.([1-9][0-9]*))?$`)

func validVersion(v string) bool { return v == "dev" || releaseTag.MatchString(v) }

// Compare numeric components including RC numbers. A development build
// must never replace a release installed by a different project.
func compareVersion(a, b string) int {
	if a == b {
		return 0
	}
	if a == "dev" {
		return -1
	}
	if b == "dev" {
		return 1
	}
	x, y := releaseTag.FindStringSubmatch(a), releaseTag.FindStringSubmatch(b)
	for i := 1; i <= 4; i++ {
		if i == 4 && (x[i] == "" || y[i] == "") {
			return cmp.Compare(y[i], x[i])
		}
		l, r := strings.TrimLeft(x[i], "0"), strings.TrimLeft(y[i], "0")
		if len(l) != len(r) {
			return cmp.Compare(len(l), len(r))
		}
		if l != r {
			return strings.Compare(l, r)
		}
	}
	return 0
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// The Herdr runtime creates these editor files next to main.js. Neither
// the SDD release nor a user's own editor configuration owns the other.
func editorFile(name string) bool { return name == "gpui-kit.d.ts" || name == "jsconfig.json" }

func fileHashes(dir fs.FS) (map[string]string, error) {
	files := make(map[string]string)
	err := fs.WalkDir(dir, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unexpected link or special file: %s", name)
		}
		if name == receipt || editorFile(name) {
			return nil
		}
		data, err := fs.ReadFile(dir, name)
		if err != nil {
			return err
		}
		files[name] = digest(data)
		return nil
	})
	return files, err
}

func bundledMods(root fs.FS, version string) ([]HerdrMod, error) {
	if !validVersion(version) {
		return nil, fmt.Errorf("invalid SDD version %q", version)
	}
	dirs, err := fs.ReadDir(root, "mods")
	if err != nil {
		return nil, err
	}
	var bundle []HerdrMod
	for _, entry := range dirs {
		name := entry.Name()
		if !entry.IsDir() || !strings.HasPrefix(name, "sdd-") {
			return nil, fmt.Errorf("invalid bundled mod %q", name)
		}
		dir, err := fs.Sub(root, path.Join("mods", name))
		if err != nil {
			return nil, err
		}
		files, err := fileHashes(dir)
		if err != nil {
			return nil, err
		}
		if files["mod.json"] == "" || (files["main.js"] == "" && files["link.js"] == "") {
			return nil, fmt.Errorf("incomplete bundled mod %s", name)
		}
		bundle = append(bundle, HerdrMod{name, version, files})
	}
	return bundle, nil
}

type status struct {
	Name      string   `json:"name"`
	Installed string   `json:"installed_version,omitempty"`
	State     string   `json:"state"`
	Changes   []string `json:"changes,omitempty"`
}

func inspect(dir fs.FS, want HerdrMod) (status, error) {
	result := status{Name: want.Name, State: "unmanaged"}
	entries, err := fs.ReadDir(dir, ".")
	if err != nil {
		return result, err
	}
	found, empty := false, true
	for _, e := range entries {
		if e.Type().IsRegular() && editorFile(e.Name()) {
			continue
		}
		empty = false
		if e.Name() == receipt && e.Type().IsRegular() {
			found = true
		}
	}
	if !found {
		if empty {
			result.State = "missing"
		}
		return result, nil
	}
	data, err := fs.ReadFile(dir, receipt)
	if err != nil {
		return result, err
	}
	var old HerdrMod
	if json.Unmarshal(data, &old) != nil || old.Name != want.Name || !validVersion(old.Version) ||
		old.Files["mod.json"] == "" || (old.Files["main.js"] == "" && old.Files["link.js"] == "") {
		return result, fmt.Errorf("invalid installation record for %s", want.Name)
	}
	result.Installed = old.Version
	actual, err := fileHashes(dir)
	if err != nil {
		return result, err
	}
	for name, hash := range old.Files {
		if actual[name] != hash {
			result.Changes = append(result.Changes, name)
		}
	}
	for name := range actual {
		if _, ok := old.Files[name]; !ok {
			result.Changes = append(result.Changes, name)
		}
	}
	switch {
	case len(result.Changes) > 0:
		slices.Sort(result.Changes)
		result.State = "modified"
	case want.Version == "":
		result.State = "outside-bundle"
	case compareVersion(old.Version, want.Version) > 0:
		result.State = "newer"
	case old.Version != want.Version || !maps.Equal(actual, want.Files):
		result.State = "outdated"
	default:
		result.State = "current"
	}
	return result, nil
}
