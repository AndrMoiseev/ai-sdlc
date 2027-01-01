package main

import (
	"fmt"
	"io"
	"os"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/session"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
)

func runSpec(command string, args []string, stdout, stderr io.Writer) int {
	return spec.Run(command, version, args, os.Stdin, stdout, stderr, session.WorkerAt)
}

func runCodexHook(_ string, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
			fmt.Fprintln(stdout, "Usage: sdd hook codex < event.json")
			return 0
		}
		fmt.Fprintln(stderr, "Usage: sdd hook codex < event.json")
		return 1
	}
	if err := spec.CodexHook(os.Stdin); err != nil {
		fmt.Fprintln(stderr, "sdd hook codex:", err)
		return 1
	}
	return 0
}
