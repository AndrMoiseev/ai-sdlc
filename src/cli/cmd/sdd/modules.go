package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/formats"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/herdr"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/modules"
)

func moduleCommands() handler {
	stacks := commands{}
	for stack, instructions := range map[modules.Stack]string{
		modules.Java:   formats.JavaModuleDeclaration,
		modules.Kotlin: formats.KotlinModuleDeclaration,
		modules.Go:     formats.GoModuleDeclaration,
		modules.Python: formats.PythonModuleDeclaration,
	} {
		path := "sdd modules " + string(stack)
		view := func(command string, args []string, stdout, stderr io.Writer) int {
			return runModules(stack, command, args, stdout, stderr)
		}
		stacks[string(stack)] = group(path, commands{
			"lint": stack.RunLint, "read": view, "open": view,
			"--instructions": func(_ string, args []string, stdout, stderr io.Writer) int {
				if len(args) != 0 {
					fmt.Fprintln(stderr, "Usage:", path, "--instructions")
					return 2
				}
				if _, err := io.WriteString(stdout, instructions); err != nil {
					fmt.Fprintln(stderr, err)
					return 1
				}
				return 0
			},
		})
	}
	return group("sdd modules", stacks)
}

func runModules(stack modules.Stack, command string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sdd modules "+string(stack)+" "+command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	file := flags.String("file", "modules.yaml", "path to modules.yaml")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || filepath.Base(*file) != "modules.yaml" {
		flags.Usage()
		return 2
	}
	if err := viewModules(stack, command, *file, stdout, stderr); err != nil {
		fmt.Fprintln(stderr, flags.Name()+":", err)
		return 1
	}
	return 0
}

func viewModules(stack modules.Stack, command, file string, stdout, stderr io.Writer) error {
	path, err := filepath.Abs(file)
	if err != nil {
		return err
	}
	if command == "open" {
		return herdr.OpenModules(string(stack), path, stdout, stderr)
	}
	declaration, _, err := stack.ReadDeclaration(filepath.Dir(path))
	if err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(declaration.Diagram())
}
