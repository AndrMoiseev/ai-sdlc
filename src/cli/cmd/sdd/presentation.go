package main

import (
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/formats"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/herdr"
)

func runPresentation(_ string, args []string, stdout, stderr io.Writer) int {
	const usage = "Usage: sdd presentation --instructions [TOPIC ...]\n" +
		"       sdd presentation <check|open> PATH/TO/presentation.json"
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(stdout, usage)
		fmt.Fprintln(stdout, "Topics:", strings.Join(formats.PresentationTopics(), ", "))
		return 0
	}
	if len(args) > 0 && args[0] == "--instructions" {
		text, err := formats.PresentationInstructions(args[1:])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		if _, err := io.WriteString(stdout, text); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	if len(args) != 2 || (args[0] != "check" && args[0] != "open") {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if args[1] == "--help" || args[1] == "-h" {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if filepath.Base(args[1]) != "presentation.json" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if err := herdr.RunPresentation(args[0], args[1], stdout, stderr); err != nil {
		// The reader writes diagnostics, including the relevant help topic.
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 1 {
			fmt.Fprintln(stderr, "sdd presentation "+args[0]+":", err)
		}
		return 1
	}
	return 0
}
