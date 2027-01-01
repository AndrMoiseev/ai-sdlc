// Package formats provides reference documents embedded in the SDD CLI.
package formats

import (
	_ "embed"
	"strings"
)

//go:embed modules/common.md
var common string

//go:embed modules/dependencies.md
var dependencies string

//go:embed modules/declaration.md
var jvm string

//go:embed modules/go.md
var golang string

//go:embed modules/python.md
var python string

// Keep the references navigable in the repository and inline the shared
// sections for agents that only have access to the installed CLI.
func moduleInstructions(text string) string {
	return strings.NewReplacer(
		"](common.md#", "](#",
		"](dependencies.md#", "](#",
		"[Флейвор модуля, принадлежность кода и зависимости](common.md)\n", common,
		"[Виды модулей и имена зависимостей](dependencies.md)\n", dependencies,
	).Replace(text)
}

func jvmModuleInstructions(stack string) string {
	return moduleInstructions(strings.ReplaceAll(jvm, "sdd modules <стек>", "sdd modules "+stack))
}

var JavaModuleDeclaration = jvmModuleInstructions("java")
var KotlinModuleDeclaration = jvmModuleInstructions("kotlin")
var GoModuleDeclaration = moduleInstructions(golang)
var PythonModuleDeclaration = moduleInstructions(python)
