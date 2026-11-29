package architect

import (
	"fmt"
	"io"
)

func runMetrics(command string, args options, stdin io.Reader, stdout io.Writer) error {
	root, err := resolve(".")
	if err != nil {
		return err
	}
	switch command {
	case "policy":
		return policyCommand(root, args, stdout)
	case "collection-settings":
		value, err := projectCollection(root)
		if err != nil {
			return err
		}
		return printJSON(stdout, value, false)
	case "configure":
		return configure(root, args, stdin, stdout)
	case "collect":
		return collectCommand(root, args, stdout)
	case "evidence":
		return evidenceCommand(root, args, stdout)
	case "rank":
		return rankCommand(root, args, stdout)
	case "status":
		return statusCommand(root, args, stdout)
	default:
		return fmt.Errorf("Unknown metrics command: %s", command)
	}
}

func saveMetricJSON(path, repository string, value any) error {
	output, err := reportOutput(path, repository, false)
	if err != nil {
		return err
	}
	if exists(output) {
		return fmt.Errorf("Output already exists: %s; choose a new name", output)
	}
	data, err := encodeJSON(value, true)
	if err != nil {
		return err
	}
	return writeText(output, data, true, true)
}
