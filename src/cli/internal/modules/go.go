package modules

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

func validGoPath(s string) bool {
	return s != "" && !strings.HasPrefix(s, "/") && !strings.HasPrefix(s, ".") &&
		path.Clean(s) == s && !strings.ContainsAny(s, "\\:;[]@\"'`") &&
		strings.IndexFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) < 0
}

// Reading a diagram needs only the module directive, even without a Go toolchain.
// The Go command checks the entire build configuration during full lint.
func goModulePath(raw string) (string, error) {
	var name string
	for _, line := range strings.Split(raw, "\n") {
		line, _, _ = strings.Cut(line, "//")
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "module" {
			continue
		}
		if len(fields) != 2 || name != "" {
			return "", fmt.Errorf("некорректная директива module в go.mod")
		}
		name = fields[1]
		if strings.HasPrefix(name, "\"") || strings.HasPrefix(name, "`") {
			name, _ = strconv.Unquote(name)
		}
		if !validGoPath(name) {
			return "", fmt.Errorf("некорректный путь модуля в go.mod")
		}
	}
	if name == "" {
		return "", fmt.Errorf("в go.mod отсутствует директива module")
	}
	return name, nil
}

func (d *Declaration) loadGoModule(root string) error {
	raw, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return err
	}
	base, err := goModulePath(string(raw))
	if err != nil {
		return err
	}
	d.bindGoModule(base)
	return nil
}

func (d *Declaration) bindGoModule(base string) {
	d.base, d.root.pkg = base, base
	packages := make(map[string]*module, len(d.packages))
	for _, m := range d.packages {
		m.pkg = base + "/" + m.pkg
		packages[m.pkg] = m
	}
	d.packages = packages
}

type goStatistics struct {
	Packages          int `json:"packages"`
	UncoveredPackages int `json:"uncoveredPackages"`
	Dependencies      int `json:"dependencies"`
}

type goPackage struct {
	ImportPath, Name, Dir      string
	GoFiles, CgoFiles, Imports []string
	Incomplete                 bool
	Error                      *struct{ Err string }
	DepsErrors                 []struct{ Err string }
}

func collectGo(ctx context.Context, root string, logs io.Writer) ([]goPackage, error) {
	cmd := exec.CommandContext(ctx, "go", "list", "-mod=readonly", "-json=ImportPath,Name,Dir,GoFiles,CgoFiles,Imports,Incomplete,Error,DepsErrors", "./...")
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	var stderr bytes.Buffer
	cmd.Stderr = io.MultiWriter(logs, &stderr)
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w %s", err, strings.TrimSpace(stderr.String()))
	}
	return decodeGoPackages(bytes.NewReader(data))
}

func decodeGoPackages(in io.Reader) ([]goPackage, error) {
	dec := json.NewDecoder(in)
	var packages []goPackage
	for {
		var p goPackage
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("go list: %w", err)
		}
		if p.Error != nil {
			return nil, fmt.Errorf("go list: %s", p.Error.Err)
		}
		if len(p.DepsErrors) > 0 {
			return nil, fmt.Errorf("go list: %s", p.DepsErrors[0].Err)
		}
		if p.Incomplete || p.ImportPath == "" || p.Name == "" {
			return nil, fmt.Errorf("go list: неполные данные о пакете %q", p.ImportPath)
		}
		if len(p.GoFiles)+len(p.CgoFiles) != 0 {
			packages = append(packages, p)
		}
	}
	if len(packages) == 0 {
		return nil, fmt.Errorf("go list не нашёл пакетов Go")
	}
	return packages, nil
}

// Use only files selected by go list for this build. Imports are package pairs,
// so retain one source position even if several files import the same package.
func (p goPackage) locations(root string) (map[string]location, error) {
	result := map[string]location{}
	files := token.NewFileSet()
	for _, name := range append(p.GoFiles, p.CgoFiles...) {
		file := filepath.Join(p.Dir, name)
		rel, err := filepath.Rel(root, file)
		if err != nil {
			return nil, err
		}
		src, err := parser.ParseFile(files, file, nil, parser.ImportsOnly)
		if err != nil {
			return nil, err
		}
		for _, spec := range src.Imports {
			key, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return nil, err
			}
			if _, exists := result[key]; !exists {
				pos := files.PositionFor(spec.Path.Pos(), false)
				result[key] = location{File: filepath.ToSlash(rel), Line: pos.Line, Column: pos.Column}
			}
		}
	}
	return result, nil
}

func (d *Declaration) checkGo(root string, packages []goPackage) ([]diagnostic, goStatistics, error) {
	stats := goStatistics{Packages: len(packages)}
	elements := map[string]codeElement{}
	for _, p := range packages {
		if !Go.contains(d.base, p.ImportPath) {
			return nil, stats, fmt.Errorf("пакет %s вне модуля %s", p.ImportPath, d.base)
		}
		el := d.classify(p.ImportPath, p.ImportPath)
		if p.Name == "main" {
			el = codeElement{name: p.ImportPath, pkg: p.ImportPath, startup: true}
		} else if el.owner == nil {
			stats.UncoveredPackages++
		}
		elements[p.ImportPath] = el
	}

	var issues []diagnostic
	graph := dependencyGraph{}
	for _, p := range packages {
		from := elements[p.ImportPath]
		positions, err := p.locations(root)
		if err != nil {
			return nil, stats, err
		}
		for _, name := range p.Imports {
			to, ok := elements[name]
			if !ok {
				to = Go.element(d.external, name, name)
				if to.owner == nil {
					continue
				}
			}
			stats.Dependencies++
			at := positions[name]
			if at.File == "" {
				at.File = p.ImportPath
			}
			evidence := "import " + strconv.Quote(name)
			issues = d.checkDependency(graph, moduleDependency{source: from, target: to, at: at, evidence: evidence}, issues)
		}
	}
	return append(issues, graph.cycles()...), stats, nil
}
