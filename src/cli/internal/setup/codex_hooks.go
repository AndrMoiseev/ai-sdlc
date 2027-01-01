package setup

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
)

const codexPath = ".codex/hooks.json"
const codexCommand = "mise exec -- sdd hook codex"

//go:embed assets/codex-hooks.json
var codexTemplate []byte

func codexHooks(root, command string, ifPresent bool) hookStatus {
	status := hookStatus{Agent: agent.CodexCLI, Path: codexPath}
	if err := status.applyCodex(root, command, ifPresent); err != nil {
		status.State, status.Reason = "conflict", err.Error()
	}
	return status
}

func (status *hookStatus) applyCodex(root, command string, ifPresent bool) error {
	desired, err := decodeJSON(codexTemplate, nil)
	if err != nil {
		return err
	}
	want := asObject(asObject(desired)["hooks"])
	status.Expected = len(want)
	path, err := safeTarget(root, codexPath)
	if err != nil {
		return err
	}
	home, err := agent.UserRoot()
	if err != nil {
		return err
	}
	codexHome := os.Getenv("CODEX_HOME")
	if root == home || (codexHome != "" && filepath.Dir(path) == resolve(codexHome)) {
		return errors.New("expected a project, refusing to manage user hooks")
	}
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return errors.New("expected a regular hooks.json file")
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	raw, err := optionalBytes(path)
	if err != nil {
		return err
	}
	order := fieldOrder{}
	doc := object{}
	if raw != nil {
		value, err := decodeJSON(raw, order)
		if err != nil {
			return err
		}
		doc = asObject(value)
		if doc == nil {
			return errors.New("expected a JSON object")
		}
	}
	if err := status.planCodex(doc, want, command == "uninstall"); err != nil {
		return err
	}
	switch command {
	case "status":
		return nil
	case "install":
		if status.State == "installed" || (ifPresent && status.State == "missing") {
			return nil
		}
	case "uninstall":
		if status.State == "missing" {
			return nil
		}
	}

	switch {
	case len(doc) == 0:
		err = os.Remove(path)
	case raw == nil || equal(doc, desired):
		err = replaceFile(path, codexTemplate)
	default:
		err = replaceFile(path, []byte(jsonText(doc, true, order)+"\n"))
	}
	if err != nil {
		return err
	}
	*status = codexHooks(root, "status", false)
	return nil
}

// planCodex reports the original state and prepares the desired document in
// memory. Keep other commands in their original groups, including mixed groups.
func (status *hookStatus) planCodex(doc, want object, uninstall bool) error {
	hooks := object{}
	if value, exists := doc["hooks"]; exists {
		hooks = asObject(value)
		if hooks == nil {
			return errors.New("expected hooks to be an object")
		}
	}
	status.Missing = []string{}
	seen := map[string]int{}
	for _, event := range keys(hooks) {
		groups := array(hooks[event])
		if groups == nil {
			return fmt.Errorf("expected hooks.%s to be an array", event)
		}
		kept := groups[:0]
		for _, value := range groups {
			group := asObject(value)
			handlers := array(group["hooks"])
			if handlers == nil {
				return fmt.Errorf("expected a hooks array in each %s group", event)
			}
			remaining := handlers[:0]
			for _, entry := range handlers {
				h := asObject(entry)
				if asString(h["type"]) == "" || (h["type"] == "command" && asString(h["command"]) == "") {
					return fmt.Errorf("missing hook type or command in %s", event)
				}
				if h["type"] != "command" || h["command"] != codexCommand {
					remaining = append(remaining, entry)
					continue
				}
				// Codex uses statusMessage as the title in /hooks. Other options
				// may change execution and must not be overwritten.
				_, titled := h["statusMessage"].(string)
				if len(group) != 1 || (len(h) != 2 && !(len(h) == 3 && titled)) {
					return fmt.Errorf("%s has customized SDD options; review the hook manually", event)
				}
				seen[event]++
				if seen[event] > 1 {
					continue
				}
				target, ok := want[event]
				if !ok {
					status.Obsolete = append(status.Obsolete, event)
					continue
				}
				// The bundled template has one group and one command per event.
				targetGroup := asObject(array(target)[0])
				desired := asObject(array(targetGroup["hooks"])[0])
				if h["statusMessage"] != desired["statusMessage"] {
					status.Renamed = append(status.Renamed, event)
				}
				if !uninstall {
					remaining = append(remaining, desired)
				}
			}
			if len(remaining) > 0 || len(handlers) == 0 {
				group["hooks"] = remaining
				kept = append(kept, group)
			}
		}
		if seen[event] > 1 {
			status.Duplicates = append(status.Duplicates, event)
		}
		if len(kept) == 0 && len(groups) > 0 {
			delete(hooks, event)
		} else {
			hooks[event] = kept
		}
	}
	for _, event := range keys(want) {
		if seen[event] > 0 {
			status.Installed++
		} else {
			status.Missing = append(status.Missing, event)
			if !uninstall {
				hooks[event] = append(array(hooks[event]), array(want[event])...)
			}
		}
	}
	if len(hooks) == 0 {
		delete(doc, "hooks")
	} else {
		doc["hooks"] = hooks
	}
	switch {
	case len(seen) == 0:
		status.State = "missing"
	case len(status.Missing)+len(status.Renamed)+len(status.Obsolete)+len(status.Duplicates) > 0:
		status.State = "outdated"
	default:
		status.State = "installed"
	}
	return nil
}
