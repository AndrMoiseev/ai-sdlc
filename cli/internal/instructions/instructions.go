// Package instructions provides the CLI's embedded agent instructions.
package instructions

import (
	"embed"
	"strings"
)

//go:embed references/*.md
var files embed.FS

func Read(path string) string {
	b, err := files.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

func AgentProfile() string {
	return strings.TrimSpace(Read("references/agent-profile.md"))
}
