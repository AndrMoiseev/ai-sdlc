package modules

import (
	"slices"
	"strings"
)

// ModuleDiagram describes permissions in the declaration, independent of build facts.
type ModuleDiagram struct {
	Stack       Stack           `json:"stack"`
	SourceRoot  string          `json:"sourceRoot,omitempty"`
	BasePackage string          `json:"basePackage"`
	Modules     []diagramModule `json:"modules"`
	Warnings    []diagnostic    `json:"warnings,omitempty"`
}

// Use declaration pointers as identities. A dotted key need not imply a parent,
// and an external package may have the same name as a nested module.
type diagramModule struct {
	ID                        string              `json:"id"`
	Parent                    string              `json:"parent"`
	Name                      string              `json:"name"`
	FullName                  string              `json:"fullName"`
	Alias                     string              `json:"alias,omitempty"`
	Package                   string              `json:"package"`
	Kind                      moduleKind          `json:"kind"`
	Flavor                    string              `json:"flavor,omitempty"`
	Purpose                   string              `json:"purpose,omitempty"`
	Questions                 []string            `json:"questions,omitempty"`
	ImplementationRoot        string              `json:"implementationRoot,omitempty"`
	CompositionRoot           bool                `json:"compositionRoot,omitempty"`
	External                  bool                `json:"external,omitempty"`
	InheritParentDependencies bool                `json:"inheritParentDependencies,omitempty"`
	Exports                   []string            `json:"exports"`
	Dependencies              []diagramDependency `json:"dependencies,omitempty"`
	Line                      int                 `json:"line"`
}

type diagramDependency struct {
	Target     string `json:"target"`
	DeclaredBy string `json:"declaredBy"`
}

func (d *Declaration) Diagram() ModuleDiagram {
	result := ModuleDiagram{
		Stack: d.stack, SourceRoot: d.sourceRoot, BasePackage: d.base, Warnings: d.Warnings,
		Modules: make([]diagramModule, 0, len(d.packages)+len(d.external)),
	}
	var visit func(*module)
	visit = func(m *module) {
		node := diagramModule{
			ID: m.at.Pointer, Parent: m.parent.at.Pointer, Name: m.name, FullName: m.fullName,
			Alias: m.alias.name, Package: m.pkg, Kind: m.kind, Flavor: m.flavor, Purpose: m.purpose, Questions: m.questions,
			ImplementationRoot: m.implementationRoot, CompositionRoot: m.composition,
			External: m.external, InheritParentDependencies: m.inherit, Line: m.at.Line,
		}
		// null means all owned packages. An empty list means no public API.
		if m.exports != nil || m.composition {
			node.Exports = make([]string, len(m.exports))
			for i, export := range m.exports {
				node.Exports[i] = export.name
			}
		}
		for target, permission := range m.grants {
			node.Dependencies = append(node.Dependencies, diagramDependency{target.at.Pointer, permission.by.at.Pointer})
		}
		slices.SortFunc(node.Dependencies, func(a, b diagramDependency) int {
			return strings.Compare(a.Target, b.Target)
		})
		result.Modules = append(result.Modules, node)
		for _, child := range m.children {
			visit(child)
		}
	}
	for _, child := range d.root.children {
		visit(child)
	}
	for _, name := range sortedModuleNames(d.external) {
		visit(d.external[name])
	}
	return result
}
