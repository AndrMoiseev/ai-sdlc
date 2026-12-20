package spec

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func directory(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("expected a directory, not a symlink or file: %s", path)
	}
	return nil
}

func regularFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("expected regular file: %s", path)
	}
	return nil
}

func changeRoot(project, change string, create bool) (string, error) {
	if !changeID.MatchString(change) || len(change) > 64 {
		return "", fmt.Errorf("expected lowercase-kebab-case change ID, at most 64 characters")
	}
	root := project
	for _, part := range []string{"sdd", "changes", change, "state"} {
		root = filepath.Join(root, part)
		if create {
			if err := os.Mkdir(root, 0755); err != nil && !os.IsExist(err) {
				return "", err
			}
		}
		if err := directory(root); err != nil {
			return "", err
		}
	}
	return filepath.Dir(root), nil
}

func execute(project, command, change, stage, request string) (any, error) {
	root, err := changeRoot(project, change, command != "check")
	if err != nil {
		return nil, err
	}
	if command == "check" {
		return check(root, stage, checkWebLinks)
	}
	data, err := os.ReadFile(request)
	if err != nil {
		return nil, err
	}
	name := statePath
	if command == "append-event" {
		name = journalPath
	}
	path := filepath.Join(root, name)
	if err := regularFile(path); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if command == "append-event" {
		return appendEvent(path, data)
	}
	if err := saveState(path, data); err != nil {
		return nil, err
	}
	return map[string]string{"path": path}, nil
}

func Run(command string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sdd skill spec "+command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	change := flags.String("change", "", "ID under sdd/changes")
	var stage, request string
	if command == "check" {
		flags.StringVar(&stage, "stage", "", "completeness level ("+strings.Join(stages, "|")+"), defaults to state.stage")
	} else {
		flags.StringVar(&request, "request", "", "path to the event (JSON) or full state (YAML)")
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || *change == "" || (command != "check" && request == "") {
		flags.Usage()
		return 2
	}
	result, err := execute(".", command, *change, stage, request)
	code := 0
	if err != nil {
		failure := map[string]any{"error": err.Error()}
		if report, ok := result.(*Report); ok && report != nil && len(report.LinkWarnings) > 0 {
			failure["link_warnings"] = report.LinkWarnings
		}
		code, result = 1, failure
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return code
}
