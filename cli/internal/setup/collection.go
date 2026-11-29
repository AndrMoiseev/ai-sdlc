package setup

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/architect"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/gradle"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/modules"
)

func collection(args arguments) (object, error) {
	requestRaw, err := os.ReadFile(args.value("request"))
	if err != nil {
		return nil, fileError(err)
	}
	requestOrder := fieldOrder{}
	value, err := decodeJSON(requestRaw, requestOrder)
	if err != nil {
		return nil, err
	}
	request := asObject(value)
	project, err := projectDirectory(".", "project_root must be a directory")
	if err != nil {
		return nil, err
	}
	if !inside(project, resolve(filepath.Join(project, "modules.yaml"))) {
		return nil, errors.New("module_declaration: path leaves the project through a symlink")
	}
	if _, _, err := modules.ReadDeclaration(project); err != nil {
		return nil, err
	}
	if !objectFields(request, "scope") {
		return nil, errors.New("expected a collection request with scope")
	}
	scope := asObject(request["scope"])
	if err := architect.ValidateCollectionScope(scope, project); err != nil {
		return nil, err
	}
	if !isFile(filepath.Join(project, gradle.Wrapper)) {
		return nil, fmt.Errorf("Gradle Wrapper %s is missing from the project root", gradle.Wrapper)
	}
	for _, field := range []string{"source_roots", "test_roots"} {
		for _, path := range stringsIn(scope[field]) {
			if !isDir(filepath.Join(project, filepath.FromSlash(path))) {
				return nil, fmt.Errorf("%s: directory does not exist: %s", field, path)
			}
		}
	}
	changed := false
	err = withLock(project, "collection", func() error {
		path, _, current, order, err := settingsFile(project)
		if err != nil {
			return err
		}
		if current["schema_version"] != json.Number("1") {
			return errors.New("Expected settings schema_version 1")
		}
		architecture := object{}
		if value, exists := current["architect"]; exists {
			architecture = asObject(value)
			if architecture == nil {
				return errors.New("settings.architect must be an object")
			}
		}
		current["architect"] = architecture
		changed = !equal(architecture["collection"], scope)
		if !changed {
			return nil
		}
		architecture["collection"] = scope
		for key, names := range requestOrder {
			if key == "/scope" || strings.HasPrefix(key, "/scope/") {
				order["/architect/collection"+strings.TrimPrefix(key, "/scope")] = names
			}
		}
		return replaceFile(path, []byte(jsonText(current, true, order)+"\n"))
	})
	if err != nil {
		return nil, err
	}
	return object{"changed": changed, "scope": scope}, nil
}
