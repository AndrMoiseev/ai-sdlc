package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/herdr"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/spec"
)

func runSpecViewer(command string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sdd skill spec "+command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	file := flags.String("file", "", "path to the change's spec.md")
	var event string
	if command == "read" {
		flags.StringVar(&event, "event", "", "include the history of a linked event (J-number)")
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || filepath.Base(*file) != "spec.md" {
		flags.Usage()
		return 2
	}
	if err := viewSpec(command, *file, event, stdout, stderr); err != nil {
		fmt.Fprintln(stderr, flags.Name()+":", err)
		return 1
	}
	return 0
}

func viewSpec(command, file, event string, stdout, stderr io.Writer) error {
	path, err := filepath.Abs(file)
	if err != nil {
		return err
	}
	if command == "open" {
		return herdr.OpenSpec(path, stdout, stderr)
	}
	document, err := spec.Read(path, event)
	if err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(document)
}
