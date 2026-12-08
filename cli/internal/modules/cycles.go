package modules

import (
	"slices"
	"strings"
)

type moduleDependency struct {
	at             location
	source, target jvmClass
	evidence       string
}

// Keep one example per directed module pair, even when many classes use it.
type dependencyGraph map[string]map[string]moduleDependency

func (g dependencyGraph) add(source, target string, dep moduleDependency) {
	if g[source] == nil {
		g[source] = make(map[string]moduleDependency)
	}
	if _, exists := g[source][target]; !exists {
		g[source][target] = dep
	}
}

func (g dependencyGraph) addReference(dep moduleDependency) {
	from, to := dep.source.owner, dep.target.owner
	if from == nil || to == nil || from == to {
		return
	}
	// Compare the two branches at their first differing module. When one
	// class belongs directly to the common ancestor, keep that owner.
	depth := 0
	for depth < min(len(from.path), len(to.path)) && from.path[depth] == to.path[depth] {
		depth++
	}
	source := from.path[min(depth, len(from.path)-1)]
	target := to.path[min(depth, len(to.path)-1)]
	g.add(source, target, dep)
}

func sortedModuleNames[V any](modules map[string]V) []string {
	names := make([]string, 0, len(modules))
	for name := range modules {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func (g dependencyGraph) cycles() []diagnostic {
	var issues []diagnostic
	var path []string
	visited := make(map[string]bool)
	active := make(map[string]int)
	var visit func(string)
	visit = func(source string) {
		visited[source] = true
		active[source] = len(path)
		path = append(path, source)
		for _, target := range sortedModuleNames(g[source]) {
			if start, ok := active[target]; ok {
				issues = append(issues, g.cycle(path[start:]))
			} else if !visited[target] {
				visit(target)
			}
		}
		path = path[:len(path)-1]
		delete(active, source)
	}
	for _, name := range sortedModuleNames(g) {
		if !visited[name] {
			visit(name)
		}
	}
	return issues
}

func (g dependencyGraph) cycle(path []string) diagnostic {
	first, last := path[0], path[len(path)-1]
	closing := g[last][first]
	issue := diagnostic{
		RuleID:   "CYCLIC_DEPENDENCY",
		Message:  "Модули образуют цикл " + strings.Join(path, " → ") + " → " + first + ".",
		Location: &closing.at,
	}
	if closing.source.owner != nil {
		issue.Source, issue.Target = closing.source.name, closing.target.name
		issue.SourceModule, issue.TargetModule = closing.source.owner.fullName, closing.target.owner.fullName
		issue.Evidence = closing.evidence
	}
	for i := 1; i < len(path); i++ {
		issue.Related = append(issue.Related, g[path[i-1]][path[i]].at)
	}
	return issue
}
