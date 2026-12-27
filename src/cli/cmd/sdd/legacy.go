package main

import "github.com/AndrMoiseev/ai-sdlc/src/cli/internal/legacy/apply"

// Keep the frozen execution commands separate from active skills until removal.
func legacyCommands() handler {
	return group("sdd legacy", commands{
		"apply": group("sdd legacy apply", commands{
			"validate":             apply.Run,
			"initialize":           apply.Run,
			"read":                 apply.Run,
			"audit":                apply.Run,
			"read-object":          apply.Run,
			"list-available-tasks": apply.Run,
			"resolve-agent":        apply.Run,
			"read-explorer-basis":  apply.Run,
			"event":                apply.Run,
			"recover-lock":         apply.Run,
			"render-dashboard":     apply.Run,
			"serve-dashboard":      apply.Run,
			"stop-dashboard":       apply.Run,
			"help":                 apply.Run,
		}),
	})
}
