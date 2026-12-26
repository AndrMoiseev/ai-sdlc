// Package herdr installs the SDD release's bundled Herdr mods.
package herdr

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
)

const receipt = ".sdd-herdr.json"

type HerdrMod struct {
	Name    string            `json:"name"`
	Version string            `json:"version"`
	Files   map[string]string `json:"files"`
	Reader  string            `json:"reader,omitempty"`
}

func (m HerdrMod) fileViewer() bool {
	return m.Name == "sdd-spec" || m.Name == "sdd-modules" || m.Name == "sdd-presentation"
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

// Herdr also writes declarations alongside modules imported from shared/.
var editorFiles = []string{"gpui-kit.d.ts", "jsconfig.json", "shared/gpui-kit.d.ts"}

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
		if name == receipt || slices.Contains(editorFiles, name) {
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

// Each directory name is the Herdr identity shared by compatible releases.
// Only a breaking change to that mod gets a new name, e.g. sdd-presentation-v2.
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
		mod := HerdrMod{Name: name, Version: version, Files: files}
		if mod.fileViewer() {
			// Each viewer gets its own copy. Herdr may keep a different
			// version of the other mod, or it may not be installed.
			shared, err := fs.Sub(root, "shared")
			if err != nil {
				return nil, err
			}
			common, err := fileHashes(shared)
			if err != nil {
				return nil, err
			}
			for file, hash := range common {
				files[path.Join("shared", file)] = hash
			}
			// Use the installing CLI for document readers and feedback.
			// Never source tools from a dropped directory.
			mod.Reader, err = os.Executable()
			if err != nil {
				return nil, err
			}
		}
		bundle = append(bundle, mod)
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
		if e.Type().IsRegular() && slices.Contains(editorFiles, e.Name()) {
			continue
		}
		if e.IsDir() && e.Name() == "shared" {
			children, err := fs.ReadDir(dir, "shared")
			if err != nil {
				return result, err
			}
			if len(children) == 1 && children[0].Type().IsRegular() && children[0].Name() == "gpui-kit.d.ts" {
				continue
			}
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
	case old.Version != want.Version || old.Reader != want.Reader || !maps.Equal(actual, want.Files):
		result.State = "outdated"
	default:
		result.State = "current"
	}
	return result, nil
}
