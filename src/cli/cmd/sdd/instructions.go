package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/formats"
)

func instructions(section, first string) handler {
	return func(_ string, args []string, stdout, stderr io.Writer) int {
		if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
			fmt.Fprintf(stdout, "Topics: %s (default: %s)\n", strings.Join(formats.Topics(section), ", "), first)
			return 0
		}
		if len(args) == 0 {
			args = []string{first}
		}
		text, err := formats.Instructions(section, args)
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
}
