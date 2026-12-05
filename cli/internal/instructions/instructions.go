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

func ExplorerAssignment(project, receipt, request, candidate string, readOnly bool) string {
	output := Read("references/explorer-result-reply.md")
	if !readOnly {
		output = strings.ReplaceAll(strings.TrimSpace(Read("references/explorer-result-file.md")), "{{candidate}}", candidate)
	} else {
		output = strings.TrimSpace(output)
	}
	replacements := strings.NewReplacer("{{project}}", project, "{{receipt}}", receipt, "{{request}}", request, "{{output}}", output)
	return replacements.Replace(strings.TrimSpace(Read("references/explorer-assignment.md")))
}
