// Command pack-skills writes the verified skill archive to standard output.
// Run it from src/cli in a clean checkout before building with -tags=sdd_bundle.
package main

import (
	"fmt"
	"os"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/release"
)

func main() {
	if err := release.PackSkills(os.DirFS("../.."), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
