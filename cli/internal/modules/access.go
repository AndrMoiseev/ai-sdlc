package modules

import (
	"fmt"
	"strings"
)

type jvmClass struct {
	name, pkg string
	owner     *module
	exported  bool
}

func packageOwner(packages map[string]*module, pkg string) *module {
	for p := pkg; p != ""; {
		if m := packages[p]; m != nil {
			return m
		}
		dot := strings.LastIndexByte(p, '.')
		if dot < 0 {
			break
		}
		p = p[:dot]
	}
	return nil
}

func (d *Declaration) classify(name, pkg string) jvmClass {
	owner := packageOwner(d.packages, pkg)
	return jvmClass{name: name, pkg: pkg, owner: owner, exported: owner != nil && owner.exportsPackage(pkg)}
}

func (m *module) exportsPackage(pkg string) bool {
	if m.composition {
		return false
	}
	if m.exports == nil {
		return true
	}
	for _, export := range m.exports {
		if containsPackage(m.pkg+"."+export.name, pkg) {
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

func (d *Declaration) boundary(from, to jvmClass) *diagnostic {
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
	if from.pkg == d.base {
		if target != nil && target.composition {
			return nil
		}
		return deny("STARTUP_TARGET", "Код запуска может обращаться только к точкам сборки приложения.", d.baseAt)
	}
	if to.pkg == d.base && containsPackage(d.base, from.pkg) {
		return deny("STARTUP_INBOUND", "Вложенный код приложения обращается к пакету запуска. Перенесите общую зависимость из пакета запуска.", d.baseAt)
	}
	if source == nil || target == nil {
		return nil // Gradual adoption, after the two startup checks.
	}
	consumer := source
	if source.composition {
		if !target.external && target.within(source.parent) {
			return nil
		}
		consumer = source.parent // Outside its subtree the composition root uses its parent's rights.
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
	if consumer.kind == shared && target.kind == regular {
		return deny("SHARED_TO_REGULAR", fmt.Sprintf("Общая ветвь %s обращается к обычному модулю %s.", source.fullName, target.fullName), source.at, target.at)
	}
	if consumer.kind == service && target.kind == regular {
		return deny("SERVICE_TO_REGULAR", fmt.Sprintf("Служебная ветвь %s обращается к обычному модулю %s.", source.fullName, target.fullName), source.at, target.at)
	}
	if !consumer.within(target.parent) {
		return deny("MODULE_NOT_VISIBLE", fmt.Sprintf("Подмодуль %s виден только в поддереве %s. Используйте публичный контракт доступного предка.", target.fullName, target.parent.fullName), target.at)
	}
	grant, explicit := consumer.grants[target]
	ancestor := consumer.within(target)
	sharedAPI := consumer.kind != shared && target.kind == shared && target.parent == d.root
	if !to.exported {
		message := fmt.Sprintf("Пакет %s находится вне экспорта %s. Используйте публичный контракт этого модуля.", to.pkg, target.fullName)
		related := []location{target.exportsAt}
		if explicit {
			message += fmt.Sprintf(" Доступ к модулю %s уже разрешён.", target.fullName)
			related = append(related, grant.at)
		}
		return deny("TARGET_NOT_EXPORTED", message, related...)
	}
	if explicit || ancestor || sharedAPI {
		return nil
	}
	message := fmt.Sprintf("У %s нет разрешения обращаться к %s.", source.fullName, target.fullName)
	if consumer == d.root {
		message += " Обратитесь к библиотеке из модуля с явным разрешением."
	} else if consumer.parent == target.parent || target.external || target.kind == service && target.parent == d.root {
		message += fmt.Sprintf(" Если связь нужна и не замкнёт цикл, объявите %q в allowedDependencies у %s.", target.name, consumer.fullName)
	} else if _, parentGrant := consumer.parent.grants[target]; parentGrant {
		message += fmt.Sprintf(" Разрешение есть у %s. Проверьте inheritParentDependencies у %s.", consumer.parent.fullName, consumer.fullName)
	} else {
		message += " Проверьте связи между соседями, наследование разрешений и расположение вызывающего кода."
	}
	return deny("MISSING_DEPENDENCY", message, consumer.at, target.at)
}
