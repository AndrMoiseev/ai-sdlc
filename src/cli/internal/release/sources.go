package release

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// A release starts at these APM packages. The workspace also owns development
// tools and the experimental package can be installed separately.
func skillSources(repo fs.FS) (map[string]string, error) {
	sources := map[string]string{}
	visited := map[string]bool{}
	var visit func(string) error
	visit = func(pkg string) error {
		if done, seen := visited[pkg]; seen {
			if !done {
				return fmt.Errorf("cyclic package dependency: %s", pkg)
			}
			return nil
		}
		visited[pkg] = false
		filename := pkg + "/apm.yml"
		data, err := fs.ReadFile(repo, filename)
		if err != nil {
			return err
		}
		var manifest struct {
			Dependencies struct {
				APM []yaml.Node `yaml:"apm"`
			} `yaml:"dependencies"`
		}
		if err := yaml.Unmarshal(data, &manifest); err != nil {
			return fmt.Errorf("%s: %w", filename, err)
		}
		if len(manifest.Dependencies.APM) == 0 {
			return fmt.Errorf("%s: missing dependencies.apm", filename)
		}
		for _, dep := range manifest.Dependencies.APM {
			var source string
			switch {
			case dep.Kind == yaml.MappingNode && len(dep.Content) == 2 && dep.Content[0].Value == "path":
				source = path.Join(pkg, dep.Content[1].Value)
				if path.Dir(source) == "packages" {
					if err := visit(source); err != nil {
						return err
					}
					continue
				}
				if path.Dir(source) != "src/skills" {
					return fmt.Errorf("%s: unexpected path %s", filename, source)
				}
			case dep.Kind == yaml.ScalarNode && strings.Contains(dep.Value, "/") && !strings.HasPrefix(dep.Value, "."):
				source = dep.Value
			default:
				return fmt.Errorf("%s:%d: expected local path or remote APM skill", filename, dep.Line)
			}
			location, _, _ := strings.Cut(source, "#")
			name := path.Base(location)
			if !skillName.MatchString(name) {
				return fmt.Errorf("%s: invalid skill name %q", filename, name)
			}
			if prev, ok := sources[name]; ok && prev != source {
				return fmt.Errorf("conflicting sources for %s: %s and %s", name, prev, source)
			}
			sources[name] = source
		}
		visited[pkg] = true
		return nil
	}
	for _, pkg := range []string{"packages/aisdlc-core", "packages/aisdlc-skills"} {
		if err := visit(pkg); err != nil {
			return nil, err
		}
	}
	return sources, nil
}

var skillName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
var commitID = regexp.MustCompile(`^[a-f0-9]{40}$`)

type lockedSkill struct {
	Name        string            `yaml:"name"`
	Repo        string            `yaml:"repo_url"`
	VirtualPath string            `yaml:"virtual_path"`
	Commit      string            `yaml:"resolved_commit"`
	Ref         string            `yaml:"resolved_ref"`
	Hashes      map[string]string `yaml:"deployed_file_hashes"`
}

func lockedFiles(deps []lockedSkill, name, source string) (map[string]string, error) {
	location, ref, pinned := strings.Cut(source, "#")
	var files map[string]string
	for _, dep := range deps {
		if dep.Name != name {
			continue
		}
		matchesRef := !pinned || dep.Ref == ref || dep.Ref == "v"+ref
		if commitID.MatchString(ref) {
			matchesRef = dep.Commit == ref
		}
		if files != nil || !strings.EqualFold(location, path.Join(dep.Repo, dep.VirtualPath)) ||
			!commitID.MatchString(dep.Commit) || len(dep.Hashes) == 0 || !matchesRef {
			return nil, fmt.Errorf("apm.lock.yaml: unexpected entry for %s", source)
		}
		files = dep.Hashes
	}
	if files == nil {
		return nil, fmt.Errorf("apm.lock.yaml: missing %s", source)
	}
	return files, nil
}

// PackSkills runs in the release build, without installing APM or resolving
// remote references. Only the verified files are included in the archive.
func PackSkills(repo fs.FS, out io.Writer) error {
	sources, err := skillSources(repo)
	if err != nil {
		return err
	}
	data, err := fs.ReadFile(repo, "apm.lock.yaml")
	if err != nil {
		return err
	}
	var lock struct {
		Dependencies []lockedSkill `yaml:"dependencies"`
	}
	if err := yaml.Unmarshal(data, &lock); err != nil {
		return fmt.Errorf("apm.lock.yaml: %w", err)
	}
	archive := zip.NewWriter(out)
	for _, name := range sortedNames(sources) {
		source := sources[name]
		dir := "src/skills/" + name
		var locked map[string]string
		if source != dir {
			dir = skillsDir + "/" + name
			locked, err = lockedFiles(lock.Dependencies, name, source)
			if err != nil {
				return err
			}
		}
		digest, err := visitSkill(repo, dir, func(rel string, mode fs.FileMode, data []byte) error {
			filename := dir + "/" + rel
			if rel == marker || transientFile(rel) {
				return fmt.Errorf("unexpected file in skill: %s", filename)
			}
			if locked != nil {
				if locked[filename] != fmt.Sprintf("sha256:%x", sha256.Sum256(data)) {
					return fmt.Errorf("%s does not match apm.lock.yaml", filename)
				}
				delete(locked, filename)
			}
			header := &zip.FileHeader{Name: name + "/" + rel, Method: zip.Deflate}
			header.SetMode(mode)
			file, err := archive.CreateHeader(header)
			if err != nil {
				return err
			}
			_, err = file.Write(data)
			return err
		})
		if err != nil {
			return err
		}
		for file := range locked {
			return fmt.Errorf("missing locked file %s", file)
		}
		receipt, err := archive.Create(name + "/" + marker)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(receipt, digest); err != nil {
			return err
		}
	}
	return archive.Close()
}

func transientFile(rel string) bool {
	for _, part := range strings.Split(rel, "/") {
		switch part {
		case ".git", ".venv", "__pycache__", ".pytest_cache", "node_modules", ".DS_Store":
			return true
		}
	}
	return strings.HasSuffix(rel, ".pyc")
}
