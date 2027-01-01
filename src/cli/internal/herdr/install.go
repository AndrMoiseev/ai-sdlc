package herdr

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"

	source "github.com/AndrMoiseev/ai-sdlc/src/herdr"
)

func appHome() (string, error) {
	dir := os.Getenv("HERDR_APP_HOME")
	if dir == "" {
		config := os.Getenv("XDG_CONFIG_HOME")
		if config == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			config = filepath.Join(home, ".config")
		}
		dir = filepath.Join(config, "herdr-app")
	}
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("Herdr home must be absolute: %q", dir)
	}
	return filepath.Clean(dir), nil
}

func Run(command, version string, args []string, stdout, stderr io.Writer) int {
	usage := "Usage: sdd herdr " + command
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if len(args) != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	home, err := appHome()
	if err == nil {
		err = run(source.Files, home, version, command, stdout)
	}
	if err != nil {
		fmt.Fprintln(stderr, "sdd herdr "+command+":", err)
		return 1
	}
	return 0
}

func readStatus(mods string, want HerdrMod) (status, error) {
	dir := filepath.Join(mods, want.Name)
	info, err := os.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return status{Name: want.Name, State: "missing"}, nil
	}
	if err != nil {
		return status{}, err
	}
	if !info.IsDir() {
		return status{Name: want.Name, State: "unmanaged"}, nil
	}
	return inspect(os.DirFS(dir), want)
}

func run(root fs.FS, home, version, command string, out io.Writer) error {
	bundle, err := bundledMods(root, version)
	if err != nil {
		return err
	}
	dir := filepath.Join(home, "mods")
	if command == "install" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	info, err := os.Lstat(dir)
	if err == nil {
		if !info.IsDir() {
			return fmt.Errorf("expected a directory, not a link or file: %s", dir)
		}
		// Two projects can update one Herdr home at the same time.
		lock, err := os.Open(dir)
		if err != nil {
			return err
		}
		defer lock.Close()
		if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
			return fmt.Errorf("cannot lock %s: %w", dir, err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	var statuses []status
	var changes []HerdrMod
	for _, mod := range bundle {
		s, err := readStatus(dir, mod)
		if err != nil {
			return fmt.Errorf("%s: %w", mod.Name, err)
		}
		statuses = append(statuses, s)
		if command == "status" {
			continue
		}
		switch s.State {
		case "unmanaged", "modified":
			return fmt.Errorf("%s is %s; preserve your changes or move the directory aside before retrying: %s", mod.Name, s.State, filepath.Join(dir, mod.Name))
		case "newer":
			fmt.Fprintf(out, "Keeping newer %s %s (CLI %s)\n", mod.Name, s.Installed, version)
			continue
		}
		if (command == "install" && s.State != "current") || (command == "uninstall" && s.State != "missing") {
			changes = append(changes, mod)
		}
	}
	if command == "status" {
		// Other generations are visible, but only this release's own names
		// participate in installation and removal.
		other, err := otherMods(dir, bundle)
		if err != nil {
			return err
		}
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(struct {
			Version string   `json:"version"`
			Home    string   `json:"home"`
			Mods    []status `json:"mods"`
			Other   []status `json:"other_mods,omitempty"`
		}{version, home, statuses, other})
	}
	if len(changes) == 0 {
		fmt.Fprintln(out, "No changes.")
		return nil
	}
	if err := replace(root, dir, changes, command == "install"); err != nil {
		return err
	}
	for _, mod := range changes {
		fmt.Fprintf(out, "%s: %s (SDD %s)\n", command, filepath.Join(dir, mod.Name), version)
	}
	return nil
}

func otherMods(dir string, bundle []HerdrMod) ([]status, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	current := map[string]bool{}
	for _, mod := range bundle {
		current[mod.Name] = true
	}
	var other []status
	for _, e := range entries {
		if current[e.Name()] || !e.IsDir() || !strings.HasPrefix(e.Name(), "sdd-") {
			continue
		}
		s, err := readStatus(dir, HerdrMod{Name: e.Name()})
		if err != nil {
			return nil, err
		}
		if s.Installed != "" {
			other = append(other, s)
		}
	}
	return other, nil
}

// Prepare the complete set before changing any live mod. Keep the editor
// files written by Herdr even on uninstall. A directory containing only
// these files is not an installed mod.
func stage(root fs.FS, dir, next string, mod HerdrMod, install bool) error {
	write := func(name string, data []byte) error {
		dest := filepath.Join(next, name)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		return os.WriteFile(dest, data, 0644)
	}
	for _, name := range editorFiles {
		src := filepath.Join(dir, name)
		info, err := os.Lstat(src)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unexpected editor file: %s", src)
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(next, name)), 0755); err != nil {
			return err
		}
		// Preserve permissions and any concurrent writes by Herdr. The
		// staged directory already has to be on the same volume for rename.
		if err := os.Link(src, filepath.Join(next, name)); err != nil {
			return err
		}
	}
	if !install {
		return nil
	}
	for name := range mod.Files {
		source := path.Join("mods", mod.Name, name)
		if mod.fileViewer() && strings.HasPrefix(name, "shared/") {
			source = name
		}
		data, err := fs.ReadFile(root, source)
		if err != nil {
			return err
		}
		if err := write(name, data); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(mod, "", "  ")
	if err != nil {
		return err
	}
	return write(receipt, append(data, '\n'))
}

func replace(root fs.FS, dir string, changes []HerdrMod, install bool) (err error) {
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".sdd-herdr-")
	if err != nil {
		return err
	}
	type swap struct {
		live, old, next string
		saved, placed   bool
	}
	var swaps []*swap
	defer func() {
		if err != nil {
			var restore error
			for _, s := range swaps {
				if s.placed {
					restore = errors.Join(restore, os.Rename(s.live, s.next))
				}
				if s.saved {
					restore = errors.Join(restore, os.Rename(s.old, s.live))
				}
			}
			if restore != nil {
				err = errors.Join(err, fmt.Errorf("rollback failed; saved files in %s: %w", tmp, restore))
				return
			}
		}
		err = errors.Join(err, os.RemoveAll(tmp))
	}()
	for _, mod := range changes {
		s := &swap{live: filepath.Join(dir, mod.Name), old: filepath.Join(tmp, "old-"+mod.Name), next: filepath.Join(tmp, "new-"+mod.Name)}
		if err := stage(root, s.live, s.next, mod, install); err != nil {
			return err
		}
		swaps = append(swaps, s)
	}
	for _, s := range swaps {
		if err := os.Rename(s.live, s.old); err == nil {
			s.saved = true
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := os.Rename(s.next, s.live); err == nil {
			s.placed = true
		} else if install || !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}
