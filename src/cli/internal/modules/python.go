package modules

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"strings"
	"unicode"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/childprocess"
)

func validPythonName(name string) bool {
	for _, part := range strings.Split(name, ".") {
		if part == "" {
			return false
		}
		for i, r := range part {
			if r != '_' && !unicode.IsLetter(r) && !(i > 0 && (unicode.IsDigit(r) || unicode.IsMark(r))) {
				return false
			}
		}
	}
	return true
}

func validSourceRoot(name string) bool {
	return strings.TrimSpace(name) != "" && !strings.ContainsRune(name, 0) && fs.ValidPath(path.Clean(name))
}

func validExclude(pattern string) bool {
	if pattern == "." || !fs.ValidPath(pattern) || strings.TrimSpace(pattern) == "" {
		return false
	}
	for _, segment := range strings.Split(pattern, "/") {
		if _, err := path.Match(segment, ""); err != nil {
			return false
		}
	}
	return true
}

// An entire ** segment can match zero or more directories. On a mismatch,
// retry after letting the most recent ** consume one more segment.
func matchExclude(pattern, file string) bool {
	parts, names := strings.Split(pattern, "/"), strings.Split(file, "/")
	star, retry := -1, 0
	i, j := 0, 0
	for j < len(names) {
		if i < len(parts) {
			if parts[i] == "**" {
				star, retry = i, j
				i++
				continue
			}
			if ok, _ := path.Match(parts[i], names[j]); ok {
				i++
				j++
				continue
			}
		}
		if star < 0 {
			return false
		}
		retry++
		i, j = star+1, retry
	}
	for i < len(parts) && parts[i] == "**" {
		i++
	}
	return i == len(parts)
}

type pythonStatistics struct {
	Files          int `json:"files"`
	UncoveredFiles int `json:"uncoveredFiles"`
	ExcludedFiles  int `json:"excludedFiles"`
	Dependencies   int `json:"dependencies"`
}

type pythonSource struct {
	File, Package string
	element       codeElement
}

type pythonInventory struct {
	targets map[string]codeElement
	sources []pythonSource
	stats   pythonStatistics
}

func pythonPackage(dir string) string {
	if dir == "." {
		return ""
	}
	return strings.ReplaceAll(dir, "/", ".")
}

// Keep the import index independent of the files selected for AST parsing.
// It includes namespace packages, package initializers and excluded code.
func (d *Declaration) pythonInventory(files fs.FS) (pythonInventory, error) {
	index := pythonInventory{targets: make(map[string]codeElement)}
	scope := path.Join(d.sourceRoot, strings.ReplaceAll(d.base, ".", "/"))
	paths := make(map[string]string)
	register := func(name, file string, item codeElement) error {
		if other, ok := paths[name]; ok {
			return fmt.Errorf("неоднозначный путь импорта %q: %s и %s", name, other, file)
		}
		paths[name] = file
		index.targets[name] = item
		return nil
	}
	err := fs.WalkDir(files, scope, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative := strings.TrimPrefix(file, d.sourceRoot+"/")
		if entry.IsDir() {
			if file == d.sourceRoot {
				return nil
			}
			name := pythonPackage(relative)
			return register(name, file, d.classify(name, name))
		}
		if file == scope {
			return fmt.Errorf("ожидается каталог исходников Python: %s", scope)
		}
		if !entry.Type().IsRegular() || !strings.HasSuffix(file, ".py") {
			return nil
		}
		pkg := pythonPackage(path.Dir(relative))
		name := Python.join(pkg, strings.TrimSuffix(entry.Name(), ".py"))
		item := d.classify(name, name)
		if entry.Name() == "__init__.py" {
			// p.__init__ and p have the same architectural owner and exports.
			item = d.classify(pkg, pkg)
			if pkg == "" {
				item.name = name
			}
		} else {
			if m := d.packages[name]; m != nil && !m.composition {
				return fmt.Errorf("%s: для архитектурного модуля %s нужен пакет Python, найден файл %s", m.at, m.fullName, file)
			}
			item.startup = path.Dir(file) == scope && (item.owner == nil || !item.owner.composition)
		}
		if err := register(name, file, item); err != nil {
			return err
		}
		for _, pattern := range d.exclude {
			if matchExclude(pattern, relative) {
				index.stats.ExcludedFiles++
				return nil
			}
		}
		index.sources = append(index.sources, pythonSource{file, pkg, item})
		index.stats.Files++
		if item.owner == nil && !item.startup {
			index.stats.UncoveredFiles++
		}
		return nil
	})
	if err != nil {
		return pythonInventory{}, fmt.Errorf("область проверки %s: %w", scope, err)
	}
	// Explicit library names and exports are known even when the libraries
	// are not installed. A local file still takes precedence.
	for _, ext := range d.external {
		for _, export := range ext.exports {
			if export.name != "." {
				name := Python.join(ext.pkg, export.name)
				if _, local := index.targets[name]; !local {
					index.targets[name] = Python.element(d.external, name, name)
				}
			}
		}
	}
	return index, nil
}

//go:embed python_imports.py
var pythonCollector string

type pythonImport struct {
	Line, Column int
	Target       string
	Members      []string
	Evidence     string
	Dynamic      bool
}

func collectPython(ctx context.Context, root string, sources []pythonSource) ([][]pythonImport, error) {
	if len(sources) == 0 {
		return nil, nil
	}
	input, err := json.Marshal(sources)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "uv", "run", "--no-config", "--no-project", "--isolated", "--offline",
		"--no-python-downloads", "--no-managed-python", "--python", ">=3.10",
		"python", "-I", "-S", "-B", "-c", pythonCollector)
	childprocess.Configure(cmd)
	cmd.Dir, cmd.Stdin = root, bytes.NewReader(input)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("сбор импортов Python через uv: %w %s", err, strings.TrimSpace(stderr.String()))
	}
	var imports [][]pythonImport
	if err := json.Unmarshal(data, &imports); err != nil {
		return nil, fmt.Errorf("некорректный результат сбора импортов Python: %w", err)
	}
	if len(imports) != len(sources) {
		return nil, fmt.Errorf("ожидалось файлов Python: %d, получено: %d", len(sources), len(imports))
	}
	return imports, nil
}

func (d *Declaration) checkPython(ctx context.Context, root string) ([]diagnostic, []diagnostic, pythonStatistics, error) {
	index, err := d.pythonInventory(os.DirFS(root))
	if err != nil {
		return nil, nil, pythonStatistics{}, err
	}
	imports, err := collectPython(ctx, root, index.sources)
	if err != nil {
		return nil, nil, pythonStatistics{}, err
	}
	issues, warnings, stats := d.checkPythonImports(index, imports)
	return issues, warnings, stats, nil
}

// In "from p import x", x may be an attribute of p. Only select p.x
// when it is a known import path. Never import a library to ask it.
func (d *Declaration) pythonTargets(index pythonInventory, fact pythonImport) []codeElement {
	members := fact.Members
	if len(members) == 0 {
		members = []string{""}
	}
	var targets []codeElement
	seen := map[string]bool{}
	for _, member := range members {
		name := fact.Target
		if member != "" && member != "*" {
			child := name + "." + member
			if _, found := index.targets[child]; found || d.external[child] != nil {
				name = child
			}
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		if local, ok := index.targets[name]; ok {
			targets = append(targets, local)
		} else if ext := Python.element(d.external, name, name); ext.owner != nil {
			targets = append(targets, ext)
		}
	}
	return targets
}

func (d *Declaration) checkPythonImports(index pythonInventory, imports [][]pythonImport) ([]diagnostic, []diagnostic, pythonStatistics) {
	var issues, warnings []diagnostic
	graph := dependencyGraph{}
	stats := index.stats
	for i, facts := range imports {
		file := index.sources[i]
		for _, fact := range facts {
			at := location{File: file.File, Line: fact.Line, Column: fact.Column}
			if fact.Dynamic {
				warnings = append(warnings, diagnostic{
					RuleID: "DYNAMIC_IMPORT", Location: &at, Evidence: fact.Evidence,
					Message: "Не удалось статически определить цель импорта. Связь пропущена: " + fact.Evidence,
				})
				continue
			}
			for _, target := range d.pythonTargets(index, fact) {
				stats.Dependencies++
				issues = d.checkDependency(graph, moduleDependency{
					source: file.element, target: target, at: at, evidence: fact.Evidence,
				}, issues)
			}
		}
	}
	return append(issues, graph.cycles()...), warnings, stats
}
