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

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/agent"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/apply"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/architect"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/check"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/checkpoint"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/explorer"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/herdr"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/modules"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/release"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/session"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/setup"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/simplicity"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/spec2"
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

var root = group("sdd", commands{
	"presentation": runPresentation,
	"modules":      group("sdd modules", commands{"read": runModules, "open": runModules}),
	"herdr":        group("sdd herdr", commands{"install": runHerdr, "status": runHerdr, "uninstall": runHerdr}),
	"release":      group("sdd release", commands{"check": runRelease, "update": runRelease}),
	"version":      runVersion,
	"agent": group("sdd agent", commands{
		"open-session":        session.Run,
		"send-assignment":     session.Run,
		"wait-session":        session.Run,
		"inspect-session":     session.Run,
		"interrupt-session":   session.Run,
		"read-session-result": session.Run,
		"close-session":       session.Run,
	}),
	"lint": group("sdd lint", commands{"kotlin-modules": modules.Run}),
	"skill": group("sdd skill", commands{
		"setup": group("sdd skill setup", commands{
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
		"spec2": group("sdd skill spec2", commands{
			"append-event": spec2.Run,
			"save-state":   spec2.Run,
			"check":        spec2.Run,
			"read":         runSpec2Viewer,
			"open":         runSpec2Viewer,
		}),
		"spec": group("sdd skill spec", commands{
			"render-simplicity-instructions": simplicity.Run,
			"create-explorer-directory":      explorer.Run,
			"save-explorer-request":          explorer.Run,
			"save-explorer-artifact":         explorer.Run,
			"save-explorer-result":           explorer.Run,
			"recover-explorer-result":        explorer.Run,
		}),
		"apply": group("sdd skill apply", commands{
			"validate":              apply.Run,
			"initialize":            apply.Run,
			"initialize-from-spec2": apply.Run,
			"read":                  apply.Run,
			"audit":                 apply.Run,
			"read-object":           apply.Run,
			"list-available-tasks":  apply.Run,
			"resolve-agent":         apply.Run,
			"read-explorer-basis":   apply.Run,
			"event":                 apply.Run,
			"recover-lock":          apply.Run,
			"render-dashboard":      apply.Run,
			"serve-dashboard":       apply.Run,
			"stop-dashboard":        apply.Run,
			"help":                  apply.Run,
		}),
		"shared": group("sdd skill shared", commands{
			"check-documents":              runCheck,
			"check-plan":                   runCheck,
			"resolve-agent":                agent.Run,
			"validate-explorer-assignment": explorer.Run,
			"inspect-checkpoint":           checkpoint.Run,
			"initialize-checkpoint":        checkpoint.Run,
			"accept-checkpoint":            checkpoint.Run,
			"create-checkpoint":            checkpoint.Run,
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
	stage := strings.TrimPrefix(command, "check-")
	usage := "Usage: sdd skill shared " + command + " --change ID [--work-kind change|refactoring]"
	flags := flag.NewFlagSet("sdd skill shared "+command, flag.ContinueOnError)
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
