package explorer

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
)

var artifactName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)

// Resolve existing ancestors before checking paths to outputs that have yet to be created.
func realPath(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("Expected an absolute path: %s", path)
	}
	path = filepath.Clean(path)
	resolved, err := filepath.EvalSymlinks(path)
	if !errors.Is(err, os.ErrNotExist) || filepath.Dir(path) == path {
		return resolved, err
	}
	if _, statErr := os.Lstat(path); !errors.Is(statErr, os.ErrNotExist) {
		return "", err
	}
	parent, err := realPath(filepath.Dir(path))
	return filepath.Join(parent, filepath.Base(path)), err
}

func within(path, root string) (bool, error) {
	root, err := realPath(root)
	if err != nil {
		return false, err
	}
	path, err = realPath(path)
	if err != nil {
		return false, err
	}
	relative, err := filepath.Rel(root, path)
	if err != nil && filepath.VolumeName(root) != filepath.VolumeName(path) {
		return false, nil
	}
	return filepath.IsLocal(relative), err
}

func createDirectory(excluded any) (string, error) {
	if !nonemptyStrings(excluded) {
		return "", fmt.Errorf("Provide project and skill paths in excluded_roots")
	}
	base, err := realPath(os.TempDir())
	if err != nil {
		return "", err
	}
	for _, root := range excluded.([]any) {
		inside, err := within(base, root.(string))
		if err != nil {
			return "", err
		}
		if inside {
			return "", fmt.Errorf("System temporary directory is inside an excluded root: %s", root)
		}
	}
	return os.MkdirTemp(base, "sdd-spec-explorer-")
}

func writeArtifact(directory, name string, value any) (map[string]any, error) {
	if !artifactName.MatchString(name) || !filepath.IsLocal(name) {
		return nil, fmt.Errorf("Artifact name must be a plain filename")
	}
	root, err := realPath(directory)
	if err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')
	path := filepath.Join(root, name)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	_, writeErr := file.Write(data)
	err = errors.Join(writeErr, file.Close())
	if err != nil {
		os.Remove(path)
		return nil, err
	}
	return map[string]any{"path": path, "sha256": fmt.Sprintf("%x", sha256.Sum256(data))}, nil
}

func readArtifact(reference any) (map[string]any, error) {
	ref, _ := reference.(map[string]any)
	path, ok := ref["path"].(string)
	if !ok {
		return nil, fmt.Errorf("Missing artifact reference")
	}
	if !filepath.IsAbs(path) {
		return nil, fmt.Errorf("Artifact reference must be absolute")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != ref["sha256"] {
		return nil, fmt.Errorf("Artifact digest mismatch")
	}
	return decodeObject(raw)
}

// The host may retain a structured trace. Match the Python result contract,
// which requires a nonempty value for each launch observation.
func hasEvidence(value any) bool {
	switch v := value.(type) {
	case string:
		return v != ""
	case map[string]any:
		return len(v) > 0
	case []any:
		return len(v) > 0
	case json.Number:
		number, _ := v.Float64()
		return number != 0
	case bool:
		return v
	}
	return false
}

func validateResult(assignment, result map[string]any) error {
	if result == nil {
		return fmt.Errorf("Explorer result must be an object")
	}
	for _, key := range []string{"id", "kind", "scope", "basis"} {
		if !reflect.DeepEqual(assignment[key], result[key]) {
			return fmt.Errorf("Explorer result has foreign or stale %s", key)
		}
	}
	switch result["status"] {
	case "completed", "incomplete", "unavailable":
	default:
		return fmt.Errorf("Explorer result requires explicit status")
	}
	launch, _ := result["launch"].(map[string]any)
	if !hasEvidence(launch["context_id"]) || !hasEvidence(launch["trace"]) {
		return fmt.Errorf("Explorer result requires actual launch context and trace")
	}
	if _, ok := result["limitations"].([]any); !ok {
		return fmt.Errorf("Explorer result requires limitations")
	}
	required := []string{"summary", "raw_artifacts", "diagnosis"}
	if assignment["kind"] == "research" {
		required = []string{"answer", "sources", "inspected_scope", "gaps", "assumptions", "questions"}
	}
	for _, key := range required {
		if _, ok := result[key]; !ok {
			return fmt.Errorf("Explorer result is missing evidence fields")
		}
	}
	return nil
}

func recoverAssignment(input map[string]any) map[string]any {
	unavailable := func(err error) map[string]any {
		return map[string]any{"status": "unavailable", "reason": err.Error(), "request": nil, "launch": nil, "result": nil}
	}
	request, err := readArtifact(input["request"])
	if err != nil {
		return unavailable(err)
	}
	assignment, _ := request["assignment"].(map[string]any)
	if err := Validate(assignment); err != nil {
		return unavailable(err)
	}
	var launch map[string]any
	if input["launch"] != nil {
		launch, err = readArtifact(input["launch"])
		if err != nil {
			return unavailable(err)
		}
	}
	if !reflect.DeepEqual(assignment["basis"], input["current_basis"]) {
		return unavailable(fmt.Errorf("Assignment basis is stale"))
	}
	response := map[string]any{"request": request, "launch": launch, "result": nil, "status": "incomplete", "reason": "No received result"}
	if input["result"] == nil {
		return response
	}
	result, err := readArtifact(input["result"])
	if err != nil {
		return unavailable(err)
	}
	if err := validateResult(assignment, result); err != nil {
		return unavailable(err)
	}
	if launch == nil || !reflect.DeepEqual(launch, result["launch"]) {
		return unavailable(fmt.Errorf("Result launch differs from saved host launch evidence"))
	}
	response["result"], response["status"], response["reason"] = result, result["status"], nil
	return response
}
