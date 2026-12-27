package modules

import (
	"fmt"
	"strings"
)

type codeElement struct {
	name, pkg string
	owner     *module
	exported  bool
	startup   bool
}

func (s Stack) owner(packages map[string]*module, pkg string) *module {
	for p := pkg; p != ""; {
		if m := packages[p]; m != nil {
			return m
		}
		end := strings.LastIndex(p, s.separator())
		if end < 0 {
			break
		}
		p = p[:end]
	}
	return nil
}

func (d *Declaration) classify(name, pkg string) codeElement {
	return d.stack.element(d.packages, name, pkg)
}

func (s Stack) element(packages map[string]*module, name, pkg string) codeElement {
	owner := s.owner(packages, pkg)
	return codeElement{name: name, pkg: pkg, owner: owner, exported: owner != nil && s.exportsPackage(owner, pkg)}
}

func (s Stack) exportsPackage(m *module, pkg string) bool {
	if m.composition {
		return false
	}
	if m.exports == nil {
		return true
	}
	for _, export := range m.exports {
		if export.name == "." {
			if pkg == m.pkg {
				return true
			}
			continue
		}
		if s.contains(s.join(m.pkg, export.name), pkg) {
			return true
		}
	}
	return false
}

func (m *module) within(ancestor *module) bool {
	for n := m; n != nil; n = n.parent {
		if n == ancestor {
			return true
		}
	}
	return false
}

// All collectors use the same evidence for boundary diagnostics and cycles.
func (d *Declaration) checkDependency(graph dependencyGraph, edge moduleDependency, issues []diagnostic) []diagnostic {
	graph.addModules(edge.source.owner, edge.target.owner, edge)
	if v := d.boundary(edge.source, edge.target); v != nil {
		v.Location = &edge.at
		v.Evidence = edge.evidence
		return append(issues, *v)
	}
	return issues
}

func (d *Declaration) boundary(from, to codeElement) *diagnostic {
	source, target := from.owner, to.owner
	deny := func(id, message string, related ...location) *diagnostic {
		v := &diagnostic{RuleID: id, Message: message, Source: from.name, Target: to.name, Related: related}
		if source != nil {
			v.SourceModule = source.fullName
		}
		if target != nil {
			v.TargetModule = target.fullName
		}
		return v
	}
	if from.startup || (d.stack == Kotlin && from.pkg == d.base) {
		if d.stack == Python && to.startup {
			return nil
		}
		if d.stack == Go && !d.root.hasComposition {
			if to.startup {
				return deny("STARTUP_INBOUND", "Пакет запуска нельзя импортировать.", d.baseAt)
			}
			if target == nil || !target.external {
				return nil
			}
			if target.kind == shared && to.exported {
				return nil
			}
			return deny("STARTUP_TARGET", "Неявная сборка приложения не открывает доступ к закрытым пакетам и служебным библиотекам.", d.baseAt, target.at)
		}
		if target != nil && target.composition {
			return nil
		}
		if d.stack == Python {
			return deny("STARTUP_TARGET", "Файл запуска может импортировать только другие файлы запуска и точки сборки.", d.baseAt)
		}
		return deny("STARTUP_TARGET", "Код запуска может обращаться только к точкам сборки приложения.", d.baseAt)
	}
	if to.startup || (d.stack == Kotlin && to.pkg == d.base && d.stack.contains(d.base, from.pkg)) {
		if d.stack == Python {
			return deny("STARTUP_INBOUND", "Только код запуска может импортировать другой файл запуска.", d.baseAt)
		}
		return deny("STARTUP_INBOUND", "Вложенный код приложения обращается к пакету запуска. Перенесите общую зависимость из пакета запуска.", d.baseAt)
	}
	if source == nil || target == nil {
		return nil // Gradual adoption, after the two startup checks.
	}
	// Neither assembly rights nor an ancestor's exports override kind restrictions.
	if rule, message := source.dependencyRestriction(target); rule != "" {
		return deny(rule, message, source.at, target.at)
	}
	// In Go only the exact module package can assemble its own subtree.
	// It retains normal permissions for siblings and external dependencies.
	if d.stack == Go && !source.composition && !source.hasComposition && from.pkg == source.pkg && target.within(source) {
		return nil
	}
	consumer := source
	if source.composition {
		if !target.external && target.within(source.parent) {
			return nil
		}
		consumer = source.parent // Other application modules follow the parent's permissions.
	}
	if target.composition {
		return deny("COMPOSITION_ROOT_ACCESS", fmt.Sprintf("Точка сборки %s доступна коду запуска и точкам сборки, в область которых она входит.", target.fullName), target.at)
	}
	if from.exported && target.within(source) && (target != source || !to.exported) {
		at := source.at
		if source.exports != nil {
			at = source.exportsAt
		}
		return deny("EXPORT_TO_INTERNAL", fmt.Sprintf("Экспорт %s ссылается на внутреннюю часть этого модуля. Вынесите тип в собственный контракт или свяжите реализацию в точке сборки.", source.fullName), at, target.at)
	}
	if source == target {
		return nil
	}
	if !consumer.within(target.parent) {
		return deny("MODULE_NOT_VISIBLE", fmt.Sprintf("Подмодуль %s виден только в поддереве %s. Используйте публичный контракт доступного предка.", target.fullName, target.parent.fullName), target.at)
	}
	grant, explicit := consumer.grants[target]
	externalAPI := source.composition && target.external
	if !to.exported {
		message := fmt.Sprintf("Модуль %s не экспортирует %s. Используйте его публичный контракт.", target.fullName, to.pkg)
		related := []location{target.exportsAt}
		if explicit {
			message += fmt.Sprintf(" Доступ к модулю %s уже разрешён.", target.fullName)
			related = append(related, grant.at)
		}
		return deny("TARGET_NOT_EXPORTED", message, related...)
	}
	if explicit || consumer.within(target) || externalAPI {
		return nil
	}
	declarer := consumer
	if target.kind == shared {
		declarer = consumer.sharedDependencyDeclarer(target)
		if declarer == nil {
			return nil
		}
	}
	message := fmt.Sprintf("У %s нет разрешения обращаться к %s.", source.fullName, target.fullName)
	if name := d.dependencyName(declarer, target); name != "" {
		message += fmt.Sprintf(" Если связь нужна и не замкнёт цикл, объявите %q в allowedDependencies у %s.", name, declarer.fullName)
	} else if _, parentGrant := consumer.parent.grants[target]; consumer.kind != shared && parentGrant {
		message += fmt.Sprintf(" Разрешение есть у %s. Проверьте inheritParentDependencies у %s.", consumer.parent.fullName, consumer.fullName)
	} else {
		message += " Проверьте связи между соседями, наследование разрешений и расположение вызывающего кода."
	}
	return deny("MISSING_DEPENDENCY", message, declarer.at, target.at)
}

// For a visible shared API, nil means automatic access. A shared chain
// needs a grant where it meets the target as a sibling. A parent cannot
// declare a dependency on its own child or gain access by looking higher.
func (m *module) sharedDependencyDeclarer(target *module) *module {
	if target.external {
		return nil
	}
	for branch := m; branch.kind == shared; branch = branch.parent {
		if branch.parent == target.parent || branch == target.parent {
			return branch
		}
	}
	return nil
}

func (d *Declaration) dependencyName(consumer, target *module) string {
	names := []string{target.name, "." + target.fullName}
	if alias := target.alias.name; alias != "" {
		names = append([]string{alias, "." + alias}, names...)
	}
	for _, name := range names {
		if d.dependency(consumer, name) == target {
			return name
		}
	}
	return ""
}
