// Package release provides project-scoped SDD release operations.
package release

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
)

//go:embed install.sh
var installer string

func Run(command, installed string, args []string, stdout, stderr io.Writer) int {
	usage := "Usage: sdd release " + command
	if command == "update" {
		usage += " TAG TARGETS"
	}
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if (command != "update" && len(args) != 0) || (command == "update" && len(args) != 2) {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if command == "update" && installed == "dev" {
		fmt.Fprintln(stderr, "SDD dev uses the checkout's sources. Update the checkout to change versions.")
		return 1
	}
	if command == "install-skills" {
		bundle, err := bundledSkills()
		if err == nil {
			err = installSkills(bundle, ".", stderr)
		}
		if err != nil {
			fmt.Fprintln(stderr, "sdd release install-skills:", err)
			return 1
		}
		fmt.Fprintln(stdout, "SDD skills installed in", skillsDir)
		return 0
	}
	argv := append([]string{"-c", installer, "sdd release", command, installed}, args...)
	cmd := exec.Command("bash", argv...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, stdout, stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
