package setup

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
)

type hookStatus struct {
	Agent      string   `json:"agent"`
	Path       string   `json:"path"`
	State      string   `json:"state"`
	Expected   int      `json:"expected"`
	Installed  int      `json:"installed"`
	Missing    []string `json:"missing"`
	Renamed    []string `json:"renamed,omitempty"`
	Obsolete   []string `json:"obsolete,omitempty"`
	Duplicates []string `json:"duplicates,omitempty"`
	Reason     string   `json:"reason,omitempty"`
}

// RunHook manages project configuration. Event delivery uses a separate stdin
// command and must never write configuration or print a status report.
func RunHook(command string, args []string, stdout, stderr io.Writer) int {
	usage := "Usage: sdd hook " + command + " codex"
	switch command {
	case "status":
		usage = "Usage: sdd hook status [codex]"
	case "install":
		usage += " [--if-present]"
	}
	if len(args) == 1 && isHelp(args[0]) {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	all := command == "status" && len(args) == 0
	ifPresent := command == "install" && len(args) == 2 && args[1] == "--if-present"
	if !all && (len(args) == 0 || args[0] != agent.CodexCLI || (len(args) != 1 && !ifPresent)) {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	root, err := projectDirectory(".", "Expected an existing project directory")
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	status := codexHooks(root, command, ifPresent)
	var result any = status
	if all {
		result = []hookStatus{status}
	}
	if err := json.NewEncoder(stdout).Encode(result); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if command != "status" && status.State == "conflict" {
		fmt.Fprintf(stderr, "sdd hook %s codex: %s: %s\n", command, status.Path, status.Reason)
		return 1
	}
	return 0
}
