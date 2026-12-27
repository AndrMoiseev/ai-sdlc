// Package modules checks architectural module declarations and direct code dependencies.
package modules

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

type location struct {
	File    string `json:"file"`
	Line    int    `json:"line,omitempty"`
	Column  int    `json:"column,omitempty"`
	Pointer string `json:"pointer,omitempty"`
}

type diagnostic struct {
	RuleID       string     `json:"ruleId"`
	Message      string     `json:"message"`
	Location     *location  `json:"location,omitempty"`
	Related      []location `json:"relatedLocations,omitempty"`
	Source       string     `json:"source,omitempty"`
	Target       string     `json:"target,omitempty"`
	SourceModule string     `json:"sourceModule,omitempty"`
	TargetModule string     `json:"targetModule,omitempty"`
	Evidence     string     `json:"evidence,omitempty"`
}

func compareDiagnostics(a, b diagnostic) int {
	return cmp.Or(
		cmp.Compare(a.Location.File, b.Location.File),
		cmp.Compare(a.Location.Line, b.Location.Line),
		cmp.Compare(a.Location.Column, b.Location.Column),
		cmp.Compare(a.Source, b.Source),
		cmp.Compare(a.Target, b.Target),
		cmp.Compare(a.RuleID, b.RuleID),
	)
}

type nameRef struct {
	name string
	at   location
}

var moduleFlavors = []string{
	"domainComponent", "technicalComponent", "domainModel", "applicationLogic", "businessProcess",
	"client", "adapter", "persistence", "port", "presentation",
}

type moduleKind string

const (
	regular moduleKind = "regular"
	shared  moduleKind = "shared"
	service moduleKind = "service"
)

type module struct {
	nameRef            // Local name, possibly containing multiple package segments.
	alias              nameRef
	fullName, pkg      string
	purpose, flavor    string
	questions          []string
	implementationRoot string
	path               []string // Declared module names from the top level through this module.
	parent             *module
	children           []*module
	childrenByName     map[string]*module
	kind               moduleKind
	external           bool
	composition        bool
	hasComposition     bool
	inherit            bool
	exports            []nameRef // nil means all directly owned packages; [] means none.
	exportsAt          location
	dependencies       []nameRef
	grants             map[*module]grant
}

type grant struct {
	by *module
	at location
}

type Declaration struct {
	Warnings []diagnostic
	layout   packageLayout
	base     string
	baseAt   location
	root     *module
	packages map[string]*module
	external map[string]*module // Absolute package names, outside the application tree.
	aliases  map[string]*module // Dependency names only. Never used to match JVM packages.
}

func readDeclarationFile(root string) ([]byte, error) {
	raw, err := os.ReadFile(filepath.Join(root, "modules.yaml"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("Создайте файл modules.yaml в корне проекта %s и укажите в нём basePackage и дерево модулей", root)
	}
	return raw, err
}

// ReadDeclaration returns the validated model and the exact input used to build it.
func ReadDeclaration(root string) (*Declaration, []byte, error) {
	raw, err := readDeclarationFile(root)
	if err != nil {
		return nil, nil, err
	}
	model, err := ParseDeclaration(raw)
	if err == nil && model.IsGo() {
		err = model.loadGoModule(root)
	}
	return model, raw, err
}

func ParseDeclaration(raw []byte) (*Declaration, error) {
	model, issues := parseDeclaration(raw)
	if len(issues) > 0 {
		var errs []error
		for _, issue := range issues {
			errs = append(errs, fmt.Errorf("%s [%s] %s", issue.Location, issue.RuleID, issue.Message))
		}
		return nil, errors.Join(errs...)
	}
	return model, nil
}

// ModulePaths lists application modules, including composition roots and empty modules.
func (d *Declaration) ModulePaths() [][]string {
	paths := make([][]string, 0, len(d.packages))
	for _, m := range d.packages {
		paths = append(paths, m.path)
	}
	slices.SortFunc(paths, slices.Compare[[]string])
	return paths
}

// PackagePath returns the declared ancestors and direct owner, or nil for unowned code.
func (d *Declaration) PackagePath(pkg string) []string {
	if m := d.layout.owner(d.packages, pkg); m != nil {
		return m.path
	}
	return nil
}

// Module names always use dots. Package paths follow the target stack.
type packageLayout string

const (
	jvmLayout packageLayout = "."
	goLayout  packageLayout = "/"
)

func (d *Declaration) IsGo() bool { return d.layout == goLayout }

func (l packageLayout) join(parent, name string) string {
	if parent == "" && l == goLayout {
		return name
	}
	return parent + string(l) + name
}

func (l packageLayout) contains(parent, pkg string) bool {
	return parent == pkg || strings.HasPrefix(pkg, parent+string(l))
}

func (l packageLayout) overlaps(a, b string) bool { return l.contains(a, b) || l.contains(b, a) }

func validName(name string) bool {
	for _, part := range strings.Split(name, ".") {
		if strings.TrimSpace(part) == "" || strings.ContainsAny(part, "/;[") {
			return false
		}
	}
	return true
}

var pointerEscape = strings.NewReplacer("~", "~0", "/", "~1")

func childPointer(path, key string) string { return path + "/" + pointerEscape.Replace(key) }

func yamlLocation(n *yaml.Node, path string) location {
	return location{File: "modules.yaml", Pointer: path, Line: n.Line, Column: n.Column}
}

type reader struct {
	layout   packageLayout
	issues   []diagnostic
	active   map[*yaml.Node]bool
	declared dependencyGraph
}

func (r *reader) issue(id, msg string, at location, related ...location) {
	r.issues = append(r.issues, diagnostic{RuleID: id, Message: msg, Location: &at, Related: related})
}

// A YAML alias retains the location of its use in the declaration tree.
func value(n *yaml.Node) *yaml.Node {
	if n.Kind == yaml.AliasNode {
		return n.Alias
	}
	return n
}

type field struct {
	key  string
	node *yaml.Node
	at   location
}

func (r *reader) mapping(n *yaml.Node, path string) []field {
	v := value(n)
	if v.Kind != yaml.MappingNode || v.ShortTag() != "!!map" {
		r.issue("EXPECTED_MAPPING", "Ожидается словарь YAML.", yamlLocation(n, path))
		return nil
	}
	seen := make(map[string]location)
	var fields []field
	for i := 0; i < len(v.Content); i += 2 {
		key := v.Content[i]
		k := value(key)
		if k.Kind != yaml.ScalarNode || k.ShortTag() != "!!str" {
			r.issue("EXPECTED_STRING_KEY", "Ключ словаря должен быть строкой.", yamlLocation(key, path))
			continue
		}
		name := k.Value
		at := yamlLocation(key, childPointer(path, name))
		if first, exists := seen[name]; exists {
			r.issue("DUPLICATE_KEY", fmt.Sprintf("Ключ %q указан повторно.", name), at, first)
			continue
		}
		seen[name] = at
		fields = append(fields, field{name, v.Content[i+1], at})
	}
	return fields
}

func (r *reader) stringValue(n *yaml.Node, path string, packageName bool) (string, bool) {
	v := value(n)
	at := yamlLocation(n, path)
	if v.Kind != yaml.ScalarNode || v.ShortTag() != "!!str" {
		r.issue("EXPECTED_STRING", "Ожидается строка YAML.", at)
		return "", false
	}
	if packageName && r.layout == goLayout {
		if !validGoPath(v.Value) {
			r.issue("INVALID_PACKAGE_NAME", fmt.Sprintf("Некорректный путь пакета Go %q.", v.Value), at)
			return "", false
		}
	} else if packageName && !validName(v.Value) {
		r.issue("INVALID_PACKAGE_NAME", fmt.Sprintf("Имя %q должно состоять из непустых сегментов JVM-пакета через точку.", v.Value), at)
		return "", false
	}
	return v.Value, true
}

func (r *reader) names(f field) []nameRef {
	v := value(f.node)
	if v.Kind != yaml.SequenceNode || v.ShortTag() != "!!seq" {
		r.issue("EXPECTED_LIST", fmt.Sprintf("Поле %s должно содержать список имён.", f.key), f.at)
		return nil
	}
	out := make([]nameRef, 0, len(v.Content))
	for i, n := range v.Content {
		path := childPointer(f.at.Pointer, strconv.Itoa(i))
		name, ok := r.stringValue(n, path, false)
		if !ok {
			continue
		}
		at := yamlLocation(n, path)
		key := name
		if f.key == "allowedDependencies" {
			key = strings.TrimPrefix(name, ".")
		}
		valid := validName(key)
		if r.layout == goLayout {
			if f.key == "exports" {
				valid = key == "." || validGoPath(key)
			} else {
				valid = validGoPath(key)
			}
		}
		if !valid {
			r.issue("INVALID_PACKAGE_NAME", fmt.Sprintf("Некорректное имя %q в %s.", name, f.key), at)
			continue
		}
		out = append(out, nameRef{name, at})
	}
	return out
}

func (r *reader) questions(f field) []string {
	v := value(f.node)
	if v.Kind != yaml.SequenceNode || v.ShortTag() != "!!seq" {
		r.issue("EXPECTED_LIST", "Поле questions должно содержать список вопросов.", f.at)
		return nil
	}
	var questions []string
	for i, n := range v.Content {
		path := childPointer(f.at.Pointer, strconv.Itoa(i))
		question, ok := r.stringValue(n, path, false)
		if !ok {
			continue
		}
		if strings.TrimSpace(question) == "" {
			r.issue("EMPTY_QUESTION", "Укажите текст вопроса.", yamlLocation(n, path))
			continue
		}
		questions = append(questions, question)
	}
	return questions
}

func (r *reader) invalidYAML(err error) {
	at := location{File: "modules.yaml"}
	if errors.Is(err, io.EOF) {
		r.issue("INVALID_YAML", "Файл modules.yaml пуст. Укажите basePackage приложения.", at)
		return
	}
	message := strings.TrimPrefix(err.Error(), "yaml: ")
	if line, detail, ok := strings.Cut(message, ": "); ok {
		if number, err := strconv.Atoi(strings.TrimPrefix(line, "line ")); err == nil {
			at.Line, message = number, detail
		}
	}
	r.issue("INVALID_YAML", "Не удалось прочитать YAML: "+message, at)
}

func parseDeclaration(raw []byte) (*Declaration, []diagnostic) {
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	var doc, extra yaml.Node
	r := reader{active: make(map[*yaml.Node]bool)}
	if err := dec.Decode(&doc); err != nil {
		r.invalidYAML(err)
		return nil, r.issues
	}
	if err := dec.Decode(&extra); err == nil {
		r.issue("INVALID_YAML", "В modules.yaml ожидается один YAML-документ.", yamlLocation(&extra, ""))
		return nil, r.issues
	} else if !errors.Is(err, io.EOF) {
		r.invalidYAML(err)
		return nil, r.issues
	}
	root := &module{nameRef: nameRef{at: yamlLocation(doc.Content[0], "")}, kind: regular}
	d := &Declaration{layout: jvmLayout, root: root, packages: make(map[string]*module), external: make(map[string]*module)}
	r.readModule(d, root, doc.Content[0])
	slices.SortStableFunc(d.Warnings, compareDiagnostics)
	if !d.IsGo() && d.baseAt.File == "" && value(doc.Content[0]).Kind == yaml.MappingNode {
		r.issue("MISSING_BASE_PACKAGE", "Укажите базовый JVM-пакет приложения в basePackage.", root.at)
	}
	if len(r.issues) == 0 {
		for _, child := range root.children {
			if ext := d.external[child.name]; ext != nil {
				r.issue("OVERLAPPING_MODULES", fmt.Sprintf("Имя %q уже занято модулем приложения.", child.name), ext.at, child.at)
			}
			if ext := d.aliases[child.name]; ext != nil {
				r.issue("OVERLAPPING_MODULES", fmt.Sprintf("Алиас %q совпадает с именем модуля приложения.", child.name), ext.alias.at, child.at)
			}
		}
		r.declared = dependencyGraph{}
		r.resolve(d, root)
		r.issues = append(r.issues, r.declared.cycles()...)
	}
	return d, r.issues
}

func (r *reader) readModule(d *Declaration, m *module, n *yaml.Node) {
	v := value(n)
	if r.active[v] {
		r.issue("RECURSIVE_MODULE", "Ссылка YAML повторяет модуль из цепочки его предков.", m.at)
		return
	}
	r.active[v] = true
	defer delete(r.active, v)
	var submodules, inheritance *field
	var composition *nameRef
	var hasKind bool
	isRoot := m.parent == nil
	fields := r.mapping(n, m.at.Pointer)
	if isRoot {
		// Determine the layout before interpreting any paths, including external.
		for _, f := range fields {
			if f.key == "stack" && value(f.node).ShortTag() == "!!str" && value(f.node).Value == "go" {
				d.layout = goLayout
				d.baseAt = f.at
				m.implementationRoot = "internal"
			}
		}
		r.layout = d.layout
	}
	for _, f := range fields {
		switch {
		case f.key == "stack" && isRoot && d.IsGo():
			continue
		case f.key == "basePackage" && isRoot && !d.IsGo():
			d.base, _ = r.stringValue(f.node, f.at.Pointer, true)
			d.baseAt = f.at
		case f.key == "external" && isRoot:
			r.readExternal(d, f)
		case f.key == "alias" && m.external:
			alias, ok := r.stringValue(f.node, f.at.Pointer, false)
			if !ok {
				continue
			}
			at := yamlLocation(f.node, f.at.Pointer)
			if !validName(alias) || alias != strings.TrimSpace(alias) {
				r.issue("INVALID_ALIAS", fmt.Sprintf("Некорректный алиас %q. Укажите непустое имя зависимости без начальной точки и пробелов по краям.", alias), at)
				continue
			}
			m.alias = nameRef{alias, at}
		case f.key == "modules" && !m.external:
			submodules = &f
		case f.key == "implementationRoot" && (!isRoot || d.IsGo()) && !m.external:
			if d.IsGo() && value(f.node).ShortTag() == "!!str" && value(f.node).Value == "." {
				m.implementationRoot = ""
				continue
			}
			m.implementationRoot, _ = r.stringValue(f.node, f.at.Pointer, true)
		case f.key == "compositionRoot" && !m.external:
			if name, ok := r.stringValue(f.node, f.at.Pointer, true); ok {
				composition = &nameRef{name, yamlLocation(f.node, f.at.Pointer)}
			}
		case f.key == "purpose" && !isRoot:
			m.purpose, _ = r.stringValue(f.node, f.at.Pointer, false)
		case f.key == "questions" && !isRoot:
			m.questions = r.questions(f)
		case f.key == "flavor" && !isRoot:
			flavor, ok := r.stringValue(f.node, f.at.Pointer, false)
			m.flavor = flavor
			if ok && !slices.Contains(moduleFlavors, flavor) {
				r.issue("INVALID_FLAVOR", fmt.Sprintf("Неизвестный флейвор %q. Допустимые значения — %s.", flavor, strings.Join(moduleFlavors, ", ")), yamlLocation(f.node, f.at.Pointer))
			}
		case f.key == "kind" && !isRoot:
			hasKind = true
			if kind, ok := r.stringValue(f.node, f.at.Pointer, false); ok {
				m.kind = moduleKind(kind)
				switch {
				case m.kind == service || m.kind == shared:
				case m.external:
					r.issue("INVALID_KIND", "Для внешнего модуля укажите kind: service или kind: shared.", f.at)
				case m.kind != regular:
					r.issue("INVALID_KIND", "В поле kind допустимы regular, shared и service.", f.at)
				}
			}
		case f.key == "exports" && !isRoot:
			m.exports, m.exportsAt = r.names(f), f.at
		case f.key == "allowedDependencies" && !isRoot && !m.external:
			m.dependencies = r.names(f)
		case f.key == "inheritParentDependencies" && !isRoot && m.parent != d.root:
			inheritance = &f
		default:
			// Known fields still enforce their scope, including stack-specific rules.
			switch f.key {
			case "stack", "basePackage", "external", "alias", "modules", "implementationRoot", "compositionRoot",
				"purpose", "questions", "flavor", "kind", "exports", "allowedDependencies", "inheritParentDependencies":
				r.issue("INVALID_FIELD", fmt.Sprintf("Поле %q недопустимо на этом уровне декларации.", f.key), f.at)
			default:
				d.Warnings = append(d.Warnings, diagnostic{RuleID: "UNKNOWN_FIELD", Location: &f.at,
					Message: fmt.Sprintf("Неизвестное поле %q пропущено. Проверьте написание.", f.key)})
			}
		}
	}
	if m.external {
		if !hasKind {
			r.issue("MISSING_KIND", "Для внешнего модуля укажите kind: service или kind: shared.", m.at)
		}
		return
	}
	// The effective kind can be inherited or declared after the flag.
	if m.kind == shared {
		m.inherit = m.parent.kind == shared
		if inheritance != nil {
			r.issue("INVALID_FIELD", "Уберите inheritParentDependencies. Общий модуль наследует разрешения только от общего родителя и делает это автоматически.", inheritance.at)
		}
	} else if inheritance != nil {
		b := value(inheritance.node)
		if b.Kind != yaml.ScalarNode || b.ShortTag() != "!!bool" || b.Decode(&m.inherit) != nil {
			r.issue("EXPECTED_BOOLEAN", "Для inheritParentDependencies укажите true или false.", inheritance.at)
		}
	}
	if isRoot {
		m.pkg = d.base
	}
	// An implementation root only affects physical paths at this level.
	childBase := m.pkg
	if m.implementationRoot != "" {
		childBase = d.layout.join(childBase, m.implementationRoot)
	}
	if submodules != nil {
		for _, child := range r.mapping(submodules.node, submodules.at.Pointer) {
			if !validName(child.key) || (d.IsGo() && !validGoPath(child.key)) {
				r.issue("INVALID_PACKAGE_NAME", fmt.Sprintf("Некорректное локальное имя модуля %q.", child.key), child.at)
				continue
			}
			c := r.addChild(d, m, childBase, nameRef{child.key, child.at}, false)
			r.readModule(d, c, child.node)
		}
	}
	if composition != nil {
		m.hasComposition = true
		r.addChild(d, m, childBase, *composition, true)
	}
}

func (r *reader) readExternal(d *Declaration, f field) {
	var entries []*module
	for _, entry := range r.mapping(f.node, f.at.Pointer) {
		if d.IsGo() && !validGoPath(entry.key) {
			r.issue("INVALID_PACKAGE_NAME", fmt.Sprintf("Некорректный путь внешнего пакета Go %q.", entry.key), entry.at)
			continue
		}
		if !d.IsGo() && !validName(entry.key) {
			r.issue("INVALID_PACKAGE_NAME", fmt.Sprintf("Некорректное имя внешнего JVM-пакета %q.", entry.key), entry.at)
			continue
		}
		for _, other := range entries {
			if d.layout.overlaps(other.pkg, entry.key) {
				r.issue("OVERLAPPING_MODULES", fmt.Sprintf("Внешние пакеты %q и %q пересекаются.", entry.key, other.pkg), entry.at, other.at)
			}
		}
		m := &module{nameRef: nameRef{entry.key, entry.at}, fullName: entry.key, pkg: entry.key, parent: d.root, external: true}
		entries = append(entries, m)
		d.external[m.pkg] = m
		r.readModule(d, m, entry.node)
	}
	// Check against the complete set of package keys, regardless of YAML order.
	d.aliases = make(map[string]*module)
	for _, m := range entries {
		alias := m.alias
		if alias.name == "" {
			continue
		}
		if other := d.external[alias.name]; other != nil && other != m {
			r.issue("OVERLAPPING_MODULES", fmt.Sprintf("Алиас %q совпадает с пакетом другого внешнего модуля.", alias.name), alias.at, other.at)
		}
		if first := d.aliases[alias.name]; first != nil {
			r.issue("DUPLICATE_ALIAS", fmt.Sprintf("Алиас %q уже задан для %s.", alias.name, first.pkg), alias.at, first.alias.at)
			continue
		}
		d.aliases[alias.name] = m
	}
}

func (r *reader) addChild(d *Declaration, parent *module, childBase string, ref nameRef, composition bool) *module {
	local := ref.name
	if d.IsGo() && !composition {
		local = strings.ReplaceAll(local, ".", "/")
	}
	pkg := d.layout.join(childBase, local)
	for _, other := range parent.children {
		if jvmLayout.overlaps(other.name, ref.name) || d.layout.overlaps(other.pkg, pkg) {
			r.issue("OVERLAPPING_MODULES", fmt.Sprintf("Имена соседей %q и %q совпадают или одно включает другое.", ref.name, other.name), ref.at, other.at)
		}
	}
	name := ref.name
	if parent != d.root {
		name = parent.fullName + "." + name
	}
	m := &module{nameRef: ref, parent: parent, fullName: name, pkg: pkg,
		path: append(slices.Clone(parent.path), name), composition: composition, kind: parent.kind}
	parent.children = append(parent.children, m)
	d.packages[m.pkg] = m
	return m
}

// Walk the consumer's declared parents, nearest first. A dotted local key
// stays intact. A leading dot changes how we match names, never visibility.
func (d *Declaration) dependency(consumer *module, name string) *module {
	fullName, absolute := strings.CutPrefix(name, ".")
	for branch := consumer; branch.parent != nil; branch = branch.parent {
		parent := branch.parent
		key := fullName
		if absolute && parent != d.root {
			var ok bool
			if key, ok = strings.CutPrefix(fullName, parent.fullName+"."); !ok {
				continue
			}
		}
		target := parent.childrenByName[key]
		if target == nil || target == branch || target.composition {
			continue
		}
		if branch == consumer || target.kind == service || target.kind == shared {
			return target
		}
	}
	return cmp.Or(d.external[fullName], d.aliases[fullName])
}

func (m *module) dependencyRestriction(target *module) (rule, message string) {
	if m.kind == shared && target.kind == service {
		return "SHARED_TO_SERVICE", fmt.Sprintf("Общий модуль %s не может зависеть от служебного %s.", m.fullName, target.fullName)
	}
	if target.kind == regular {
		switch m.kind {
		case shared:
			return "SHARED_TO_REGULAR", fmt.Sprintf("Общий модуль %s не может зависеть от обычного %s.", m.fullName, target.fullName)
		case service:
			return "SERVICE_TO_REGULAR", fmt.Sprintf("Служебный модуль %s не может зависеть от обычного %s.", m.fullName, target.fullName)
		}
	}
	return "", ""
}

func (r *reader) resolve(d *Declaration, m *module) {
	if len(m.children) == 0 {
		return
	}
	m.childrenByName = make(map[string]*module, len(m.children))
	for _, c := range m.children {
		m.childrenByName[c.name] = c
		for _, export := range m.exports {
			if d.IsGo() && export.name == "." {
				continue
			}
			pkg := d.layout.join(m.pkg, export.name)
			if d.layout.overlaps(pkg, c.pkg) {
				r.issue("EXPORT_OVERLAPS_CHILD", fmt.Sprintf("Экспорт %s пересекается с пакетом %s. Экспортировать можно только собственные пакеты модуля.",
					strings.TrimPrefix(pkg, d.base+string(d.layout)), strings.TrimPrefix(c.pkg, d.base+string(d.layout))), export.at, c.at)
			}
		}
	}
	for _, c := range m.children {
		c.grants = make(map[*module]grant)
		if c.inherit {
			for target, permission := range m.grants {
				if rule, _ := c.dependencyRestriction(target); rule == "" {
					c.grants[target] = permission
				}
			}
		}
		for _, dep := range c.dependencies {
			target := d.dependency(c, dep.name)
			if target != nil {
				if rule, message := c.dependencyRestriction(target); rule != "" {
					r.issue(rule, message, dep.at, target.at)
					continue
				}
			}
			if c.kind == shared && (target == nil || target.external || target.parent != m) {
				r.issue("INVALID_DEPENDENCY", fmt.Sprintf("Уберите %q из allowedDependencies у %s. Общий модуль может объявить зависимость только от общего соседа из того же словаря modules.", dep.name, c.fullName), dep.at, c.at)
				continue
			}
			if target == nil {
				r.issue("INVALID_DEPENDENCY", fmt.Sprintf("У %s нет доступной зависимости %q. Укажите соседа, видимый общий или служебный модуль. Для библиотеки укажите пакет или алиас из external. Имя от корня начинается с точки.", c.fullName, dep.name), dep.at, c.at)
				continue
			}
			c.grants[target] = grant{c, dep.at}
			r.declared.addModules(c, target, moduleDependency{at: dep.at})
		}
		r.resolve(d, c)
	}
}
