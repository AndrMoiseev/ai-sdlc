// Package formats provides reference documents embedded in the SDD CLI.
package formats

import _ "embed"

// ModuleDeclaration describes the module rules and modules.yaml format.
//
//go:embed modules/declaration.md
var ModuleDeclaration string
