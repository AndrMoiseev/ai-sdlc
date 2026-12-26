package herdr

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	source "github.com/AndrMoiseev/ai-sdlc/src/herdr"
)

// RunPresentation uses the reader from the running CLI's bundle. It needs
// neither a checkout nor a copy of the mod in the user's Herdr home.
func RunPresentation(command, file string, stdout, stderr io.Writer) error {
	node, err := exec.LookPath("node")
	if err != nil {
		return fmt.Errorf("Node.js is required: %w", err)
	}
	dir, err := os.MkdirTemp("", "sdd-presentation-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	// Preserve relative ES module imports. Only extract the reader and its
	// dependencies, leaving fonts, other mods and user files untouched.
	const viewer = "mods/sdd-presentation/"
	if err := os.MkdirAll(filepath.Join(dir, viewer), 0700); err != nil {
		return err
	}
	for _, name := range []string{"open.mjs", "package.json", viewer + "presentation.schema.json",
		viewer + "presentation.js", viewer + "map.js", viewer + "sequence.js", viewer + "states.js",
		viewer + "tables.js", viewer + "code.js", viewer + "entity-diagram.js", viewer + "reveal.js"} {
		data, err := source.Files.ReadFile(name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			return err
		}
	}
	args := []string{filepath.Join(dir, "open.mjs")}
	if command == "check" {
		args = append(args, "--check")
	}
	cmd := exec.Command(node, append(args, file)...)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	return cmd.Run()
}
