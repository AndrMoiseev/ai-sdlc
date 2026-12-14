// Package apply implements the deterministic execution API of sdd.
package apply

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

//go:embed help.json
var helpCatalogue []byte

func Run(command string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sdd skill apply "+command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	var request string
	if command == "help" {
		flags.String("operation", "", "Describe this operation")
		flags.String("event", "", "Describe this event type")
	} else {
		flags.StringVar(&request, "request", "", "JSON file containing the operation arguments")
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || (command != "help" && request == "") {
		flags.Usage()
		return 2
	}
	var result any
	var err error
	if command == "help" {
		selectors := mapping{}
		flags.Visit(func(f *flag.Flag) { selectors[f.Name] = f.Value.String() })
		result, err = describe(selectors)
	} else {
		var params mapping
		params, err = readArguments(request)
		if err == nil {
			result, err = dispatch(command, params, stdout)
		}
	}
	reply := mapping{"ok": true, "result": result}
	exitCode, indent := 0, "  "
	if err != nil {
		code := "invalid_request"
		if refused, ok := err.(rejection); ok {
			code = refused.code
		}
		reply = mapping{"ok": false, "code": code, "message": err.Error()}
		exitCode, indent = 1, ""
	}
	raw, err := jsonBytes(reply, indent)
	if err == nil {
		_, err = stdout.Write(append(raw, '\n'))
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return exitCode
}

func readArguments(path string) (mapping, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fileError(err, path)
	}
	value, err := decode(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf}))
	if err != nil {
		return nil, err
	}
	params := object(value)
	if params == nil {
		return nil, fmt.Errorf("Expected a JSON object containing operation arguments")
	}
	return params, nil
}

func describe(args mapping) (any, error) {
	if args["operation"] != nil && args["event"] != nil {
		return nil, reject("help_selector", "Select one operation or event")
	}
	value, err := decode(helpCatalogue)
	if err != nil {
		return nil, err
	}
	catalogue := object(value)
	for _, selector := range []string{"operation", "event"} {
		if args[selector] == nil {
			continue
		}
		name := str(args[selector])
		result, exists := object(catalogue[selector+"s"])[name]
		if !exists {
			return nil, reject("help_unknown", "Unknown "+selector+": "+pythonText(args[selector]))
		}
		return result, nil
	}
	return catalogue["index"], nil
}

func dispatch(name string, args mapping, stdout io.Writer) (any, error) {
	if err := validateOperationArguments(name, args); err != nil {
		return nil, err
	}
	switch name {
	case "validate":
		return validate(".", args)
	case "initialize":
		return initialize(args, validate)
	case "initialize-from-spec2":
		return initialize(args, validateSpec2)
	}
	directory, err := fieldString(args, "directory")
	if err != nil {
		return nil, err
	}
	switch name {
	case "event":
		return applyEventAndRender(directory, args["event"])
	case "recover-lock":
		return recoverLock(directory)
	case "serve-dashboard":
		port := 0
		if raw, exists := args["port"]; exists {
			var ok bool
			port, ok = integer(raw)
			if !ok || port < 0 || port > 65535 {
				return nil, fmt.Errorf("Expected an integer port between 0 and 65535")
			}
		}
		return serve(directory, port, stdout)
	case "stop-dashboard":
		return stopServer(directory)
	}
	view := "compact"
	if value, exists := args["view"]; exists {
		view = str(value)
	}
	if name == "read" && view != "compact" && view != "full" {
		return nil, reject("read_view", "Expected full or compact")
	}
	e, err := openExecution(directory)
	if err != nil {
		return nil, err
	}
	switch name {
	case "read":
		if view == "full" {
			return e.manifest, nil
		}
		return e.compact()
	case "audit":
		return e.audit()
	case "read-object":
		if _, err := e.compact(); err != nil {
			return nil, err
		}
		return e.readObject(args["reference"])
	case "read-explorer-basis":
		return e.assignmentBasis(args)
	case "list-available-tasks":
		state, err := e.schedulerState()
		if err != nil {
			return nil, err
		}
		return available(state), nil
	case "render-dashboard":
		return e.render()
	case "resolve-agent":
		return e.resolveAgent(args)
	}
	panic("unreachable operation")
}

type operationArguments struct {
	required, optional string
}

var argumentsByOperation = map[string]operationArguments{
	"validate":              {"instruction", "change work_kind"},
	"initialize":            {"instruction", "change work_kind isolation"},
	"initialize-from-spec2": {"instruction isolation", "change work_kind"},
	"list-available-tasks":  {"directory", ""},
	"resolve-agent":         {"directory kind", "parent_model parent_effort"},
	"read":                  {"directory", "view"},
	"audit":                 {"directory", ""},
	"read-object":           {"directory reference", ""},
	"read-explorer-basis":   {"directory kind", "task_id stage"},
	"event":                 {"directory event", ""},
	"render-dashboard":      {"directory", ""},
	"recover-lock":          {"directory", ""},
	"serve-dashboard":       {"directory", "port"},
	"stop-dashboard":        {"directory", ""},
}

func validateOperationArguments(operation string, args mapping) error {
	spec, exists := argumentsByOperation[operation]
	if !exists {
		return fmt.Errorf("Unknown apply command %q", operation)
	}
	required := strings.Fields(spec.required)
	allowed := append(strings.Fields(spec.optional), required...)
	for _, key := range sortedKeys(args) {
		if !includes(allowed, key) {
			return fmt.Errorf("%s: unexpected argument %q", operation, key)
		}
	}
	var missing []string
	for _, key := range required {
		if _, exists := args[key]; !exists {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%s: missing required arguments: %s", operation, strings.Join(missing, ", "))
	}
	return nil
}

func pythonText(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	return pythonRepr(value)
}

func pythonRepr(value any) string {
	return pythonRecord(value, "")
}

func pythonRecord(value any, field string) string {
	switch value := value.(type) {
	case string:
		return pythonQuote(value)
	case nil:
		return "None"
	case bool:
		if value {
			return "True"
		}
		return "False"
	case mapping:
		items := []string{}
		for _, key := range projectionKeys(value, field) {
			items = append(items, pythonQuote(key)+": "+pythonRecord(value[key], key))
		}
		return "{" + strings.Join(items, ", ") + "}"
	case []any:
		items := []string{}
		for _, item := range value {
			items = append(items, pythonRecord(item, field))
		}
		return "[" + strings.Join(items, ", ") + "]"
	default:
		return fmt.Sprint(value)
	}
}
