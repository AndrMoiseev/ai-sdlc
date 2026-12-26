package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/herdr"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/modules"
)

func runModules(command string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sdd modules "+command, flag.ContinueOnError)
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
	if err := viewModules(command, *file, stdout, stderr); err != nil {
		fmt.Fprintln(stderr, flags.Name()+":", err)
		return 1
	}
	return 0
}

func viewModules(command, file string, stdout, stderr io.Writer) error {
	path, err := filepath.Abs(file)
	if err != nil {
		return err
	}
	if command == "open" {
		return herdr.OpenModules(path, stdout, stderr)
	}
	declaration, _, err := modules.ReadDeclaration(filepath.Dir(path))
	if err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(declaration.Diagram())
}
