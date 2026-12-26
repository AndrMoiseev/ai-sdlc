package main

import (
	"fmt"
	"io"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/formats"
)

func runInterview(_ string, args []string, stdout, stderr io.Writer) int {
	const usage = "Usage: sdd interview --instructions"
	if len(args) == 1 {
		switch args[0] {
		case "--help", "-h":
			fmt.Fprintln(stdout, usage)
			return 0
		case "--instructions":
			if _, err := io.WriteString(stdout, formats.InterviewInstructions); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			return 0
		}
	}
	fmt.Fprintln(stderr, usage)
	return 2
}
