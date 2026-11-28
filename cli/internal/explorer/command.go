package explorer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

const usage = "Usage: sdd explorer <validate|create-directory|save-request|save-artifact|save-result|recover> --request FILE"

var requestFields = map[string]string{
	"validate":         "assignment, capabilities",
	"create-directory": "excluded_roots (absolute paths)",
	"save-request":     "directory, assignment, selection, capabilities",
	"save-artifact":    "directory, name, value",
	"save-result":      "directory, assignment, result",
	"recover":          "request, launch, result (artifact references), current_basis",
}

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && args[0] == "--help" {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if len(args) == 2 && args[1] == "--help" && requestFields[args[0]] != "" {
		fmt.Fprintf(stdout, "Usage: sdd explorer %s --request FILE\nJSON fields: %s\n", args[0], requestFields[args[0]])
		return 0
	}
	if len(args) != 3 || requestFields[args[0]] == "" || args[1] != "--request" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	raw, err := os.ReadFile(args[2])
	var result any
	if err == nil {
		var request map[string]any
		request, err = decodeObject(raw)
		if err == nil {
			result, err = dispatch(args[0], request)
		}
	}
	if err == nil {
		err = json.NewEncoder(stdout).Encode(result)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if gate, ok := result.(Gate); ok && !gate.Ready {
		return 1
	}
	return 0
}

func decodeObject(raw []byte) (map[string]any, error) {
	if !utf8.Valid(raw) {
		return nil, fmt.Errorf("Invalid UTF-8 JSON")
	}
	decoder := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})))
	decoder.UseNumber()
	var obj map[string]any
	if err := decoder.Decode(&obj); err != nil {
		return nil, err
	}
	if obj == nil {
		return nil, fmt.Errorf("Expected a JSON object")
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("Expected one JSON object")
	}
	return obj, nil
}

func dispatch(command string, request map[string]any) (any, error) {
	directory, _ := request["directory"].(string)
	assignment, _ := request["assignment"].(map[string]any)
	switch command {
	case "create-directory":
		return createDirectory(request["excluded_roots"])
	case "save-artifact":
		name, _ := request["name"].(string)
		value, ok := request["value"]
		if !ok {
			return nil, fmt.Errorf("Artifact requires a value")
		}
		return writeArtifact(directory, name, value)
	case "recover":
		return recoverAssignment(request), nil
	}
	if err := Validate(assignment); err != nil {
		return nil, err
	}
	id := assignment["id"].(string)
	if command == "save-result" {
		result, _ := request["result"].(map[string]any)
		if err := validateResult(assignment, result); err != nil {
			return nil, err
		}
		return writeArtifact(directory, id+".result.json", result)
	}
	observations, _ := request["capabilities"].(map[string]any)
	gate, err := Capabilities(assignment["kind"].(string), observations)
	if command == "validate" || err != nil || !gate.Ready {
		return gate, err
	}
	for _, output := range assignment["outputs"].([]any) {
		inside, err := within(output.(string), directory)
		if err != nil || !inside {
			return nil, fmt.Errorf("Explorer outputs must stay in its absolute temporary directory")
		}
	}
	selection, _ := request["selection"].(map[string]any)
	if len(selection) == 0 {
		return nil, fmt.Errorf("Preserve resolver selection evidence")
	}
	return writeArtifact(directory, id+".request.json", map[string]any{
		"assignment": assignment, "selection": selection, "capabilities": observations,
	})
}
