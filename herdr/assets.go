// Package herdr supplies the mod sources and presentation launcher to the SDD CLI.
package herdr

import "embed"

// Files preserves the relative imports used by the launcher and the mods.
//
//go:embed mods open.mjs package.json
var Files embed.FS
