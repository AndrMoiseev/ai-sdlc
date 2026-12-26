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

func (l packageLayout) owner(packages map[string]*module, pkg string) *module {
	for p := pkg; p != ""; {
		if m := packages[p]; m != nil {
			return m
		}
		end := strings.LastIndex(p, string(l))
		if end < 0 {
			break
		}
		p = p[:end]
	}
	return nil
}

func (d *Declaration) classify(name, pkg string) codeElement {
	owner := d.layout.owner(d.packages, pkg)
	return codeElement{name: name, pkg: pkg, owner: owner, exported: owner != nil && d.layout.exportsPackage(owner, pkg)}
}

func (l packageLayout) exportsPackage(m *module, pkg string) bool {
	if m.composition {
		return false
	}
	if m.exports == nil {
		return true
	}
	for _, export := range m.exports {
		if l == goLayout && export.name == "." {
			if pkg == m.pkg {
				return true
			}
			continue
		}
		if l.contains(l.join(m.pkg, export.name), pkg) {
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

// Both collectors use the same evidence for boundary diagnostics and cycles.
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
	if from.startup || (!d.IsGo() && from.pkg == d.base) {
		if d.IsGo() && !d.root.hasComposition {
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
		return deny("STARTUP_TARGET", "Код запуска может обращаться только к точкам сборки приложения.", d.baseAt)
	}
	if to.startup || (!d.IsGo() && to.pkg == d.base && d.layout.contains(d.base, from.pkg)) {
		return deny("STARTUP_INBOUND", "Вложенный код приложения обращается к пакету запуска. Перенесите общую зависимость из пакета запуска.", d.baseAt)
	}
	if source == nil || target == nil {
		return nil // Gradual adoption, after the two startup checks.
	}
	// In Go only the exact module package can assemble its own subtree.
	// It retains normal permissions for siblings and external dependencies.
	if d.IsGo() && !source.composition && !source.hasComposition && from.pkg == source.pkg && target.within(source) {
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
	ancestor := consumer.within(target)
	if !ancestor {
		if rule, message := consumer.dependencyRestriction(target); rule != "" {
			return deny(rule, message, consumer.at, target.at)
		}
	}
	grant, explicit := consumer.grants[target]
	sharedAPI := consumer.kind != shared && target.kind == shared
	externalAPI := source.composition && target.external
	if !to.exported {
		message := fmt.Sprintf("Пакет %s находится вне экспорта %s. Используйте публичный контракт этого модуля.", to.pkg, target.fullName)
		related := []location{target.exportsAt}
		if explicit {
			message += fmt.Sprintf(" Доступ к модулю %s уже разрешён.", target.fullName)
			related = append(related, grant.at)
		}
		return deny("TARGET_NOT_EXPORTED", message, related...)
	}
	if explicit || ancestor || sharedAPI || externalAPI {
		return nil
	}
	message := fmt.Sprintf("У %s нет разрешения обращаться к %s.", source.fullName, target.fullName)
	if name := d.dependencyName(consumer, target); name != "" {
		message += fmt.Sprintf(" Если связь нужна и не замкнёт цикл, объявите %q в allowedDependencies у %s.", name, consumer.fullName)
	} else if _, parentGrant := consumer.parent.grants[target]; parentGrant {
		message += fmt.Sprintf(" Разрешение есть у %s. Проверьте inheritParentDependencies у %s.", consumer.parent.fullName, consumer.fullName)
	} else {
		message += " Проверьте связи между соседями, наследование разрешений и расположение вызывающего кода."
	}
	return deny("MISSING_DEPENDENCY", message, consumer.at, target.at)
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
