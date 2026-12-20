package explorer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

func Run(command string, args []string, stdout, stderr io.Writer) int {
	usage := "Usage: sdd skill shared " + command + " --request FILE"
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintf(stdout, "%s\nJSON fields: assignment, capabilities\n", usage)
		return 0
	}
	if len(args) != 2 || args[0] != "--request" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	raw, err := os.ReadFile(args[1])
	var result Gate
	if err == nil {
		var request map[string]any
		request, err = decodeObject(raw)
		if err == nil {
			result, err = validateAssignment(request)
		}
	}
	if err == nil {
		err = json.NewEncoder(stdout).Encode(result)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if !result.Ready {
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

func validateAssignment(request map[string]any) (Gate, error) {
	assignment, _ := request["assignment"].(map[string]any)
	if err := Validate(assignment); err != nil {
		return Gate{}, err
	}
	observations, _ := request["capabilities"].(map[string]any)
	return Capabilities(assignment["kind"].(string), observations)
}
