// Command sdd exposes the native SDD workflow operations.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/apply"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/architect"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/check"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/checkpoint"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/explorer"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/herdr"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/release"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/session"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/setup"
)

var version = "dev"

type handler func(name string, args []string, stdout, stderr io.Writer) int
type commands map[string]handler

func group(path string, children commands) handler {
	return func(_ string, args []string, stdout, stderr io.Writer) int {
		if len(args) > 0 {
			if next, ok := children[args[0]]; ok {
				if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
					return next(args[0], args[1:], stdout, stdout)
				}
				return next(args[0], args[1:], stdout, stderr)
			}
		}
		names := make([]string, 0, len(children))
		for name := range children {
			names = append(names, name)
		}
		sort.Strings(names)
		usage := fmt.Sprintf("Usage: %s <%s>", path, strings.Join(names, "|"))
		if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
			fmt.Fprintln(stdout, usage)
			return 0
		}
		fmt.Fprintln(stderr, usage)
		return 2
	}
}

func runRelease(command string, args []string, stdout, stderr io.Writer) int {
	return release.Run(command, version, args, stdout, stderr)
}

func runHerdr(command string, args []string, stdout, stderr io.Writer) int {
	return herdr.Run(command, version, args, stdout, stderr)
}

func applyCommands() handler {
	ops := commands{}
	for _, op := range apply.Operations() {
		ops[op] = func(name string, args []string, out, diag io.Writer) int {
			return apply.Run(name, args, os.Stdin, out, diag)
		}
	}
	return group("sdd skill apply", ops)
}

func runPreflight(_ string, args []string, stdout, stderr io.Writer) int {
	return release.Preflight(version, args, stdout, stderr)
}

var root = group("sdd", commands{
	"preflight": runPreflight,
	"interview": runInterview,
	"hook": group("sdd hook", commands{
		"codex":     runCodexHook,
		"status":    setup.RunHook,
		"install":   setup.RunHook,
		"uninstall": setup.RunHook,
	}),
	"presentation": runPresentation,
	"modules":      moduleCommands(),
	"legacy":       legacyCommands(),
	"herdr":        group("sdd herdr", commands{"feedback": herdr.Feedback, "install": runHerdr, "status": runHerdr, "uninstall": runHerdr}),
	"release":      group("sdd release", commands{"check": runRelease, "update": runRelease, "install-skills": runRelease}),
	"version":      runVersion,
	"documents": group("sdd documents", commands{
		"--instructions": instructions("documents", "format"),
		"check":          runCheck,
		"check-plan":     runCheck,
	}),
	"checkpoint": group("sdd checkpoint", commands{
		"--instructions": instructions("checkpoint", "operations"),
		"inspect":        checkpoint.Run,
		"initialize":     checkpoint.Run,
		"accept":         checkpoint.Run,
		"create":         checkpoint.Run,
	}),
	"agent": group("sdd agent", commands{
		"--instructions":               instructions("agent", "coordination"),
		"resolve":                      agent.Run,
		"validate-explorer-assignment": explorer.Run,
		"open-session":                 session.Run,
		"send-assignment":              session.Run,
		"wait-session":                 session.Run,
		"inspect-session":              session.Run,
		"interrupt-session":            session.Run,
		"read-session-result":          session.Run,
		"close-session":                session.Run,
	}),
	"skill": group("sdd skill", commands{
		"setup": group("sdd skill setup", commands{
			"--instructions":   instructions("setup", "profiles"),
			"audit-project":    setup.Run,
			"progress":         setup.Run,
			"check-jvm-step":   setup.Run,
			"inspect-typespec": setup.Run,
			"check-detekt":     setup.Run,
			"inspect-roles":    setup.Run,
			"plan-roles":       setup.Run,
			"apply-roles":      setup.Run,
		}),
		"architect": group("sdd skill architect", commands{
			"audit-paths":          architect.Run,
			"publish-report":       architect.Run,
			"read-policy":          architect.Run,
			"configure-collection": architect.Run,
			"collect-metrics":      architect.Run,
			"read-evidence":        architect.Run,
			"show-project-status":  architect.Run,
			"read-audit-state":     architect.Run,
			"check-audit-state":    architect.Run,
			"write-audit-state":    architect.Run,
		}),
		"apply": applyCommands(),
		"spec": group("sdd skill spec", commands{
			"ask":      runSpec,
			"check":    runSpec,
			"decide":   runSpec,
			"finish":   runSpec,
			"open":     runSpec,
			"progress": runSpec,
			"read":     runSpec,
			"report":   runSpec,
			"review":   runSpec,
			"start":    runSpec,
		}),
	}),
})

func run(args []string, stdout, stderr io.Writer) int { return root("", args, stdout, stderr) }

func runVersion(_ string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stdout, version)
		return 0
	}
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(stdout, "Usage: sdd version")
		return 0
	}
	fmt.Fprintln(stderr, "Usage: sdd version")
	return 2
}

func runCheck(command string, args []string, stdout, stderr io.Writer) int {
	stage := "documents"
	if command == "check-plan" {
		stage = "plan"
	}
	usage := "Usage: sdd documents " + command + " --change ID [--work-kind change|refactoring]"
	flags := flag.NewFlagSet("sdd documents "+command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprintln(flags.Output(), usage) }
	change := flags.String("change", "", "Change ID")
	workKind := flags.String("work-kind", "change", "SDD work kind")
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || *change == "" {
		flags.Usage()
		return 2
	}
	report, exitCode := check.Run(".", *change, stage, *workKind)
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(report); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return exitCode
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
