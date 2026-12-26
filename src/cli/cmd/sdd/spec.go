package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/herdr"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
)

func runSpecViewer(command string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sdd skill spec "+command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	file := flags.String("file", "", "path to the change's spec.md")
	var event, link string
	if command == "read" {
		flags.StringVar(&event, "event", "", "include the history of a linked event (J-number)")
		flags.StringVar(&link, "link", "", "read the selected project file, heading or line range")
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || filepath.Base(*file) != "spec.md" || (event != "" && link != "") {
		flags.Usage()
		return 2
	}
	if err := viewSpec(command, *file, event, link, stdout, stderr); err != nil {
		fmt.Fprintln(stderr, flags.Name()+":", err)
		return 1
	}
	return 0
}

func viewSpec(command, file, event, link string, stdout, stderr io.Writer) error {
	path, err := filepath.Abs(file)
	if err != nil {
		return err
	}
	if command == "open" {
		return herdr.OpenSpec(path, stdout, stderr)
	}
	if link != "" {
		preview, err := spec.Preview(path, link)
		if err != nil {
			return err
		}
		return json.NewEncoder(stdout).Encode(preview)
	}
	document, err := spec.Read(path, event)
	if err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(document)
}
