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
	case "audit-paths":
		paths, err := resolveAuditPaths(root, args.get("id"))
		if err != nil {
			return err
		}
		return printJSON(stdout, paths, false)
	case "publish-report":
		paths, err := auditDirectory(root, args.get("report-dir"))
		if err != nil {
			return err
		}
		if err := publishReport(paths); err != nil {
			return err
		}
		return printJSON(stdout, record{"report": paths.Report}, false)
	case "read-policy":
		return policyCommand(root, args, stdout)
	case "configure-collection":
		return configure(root, args, stdin, stdout)
	case "collect-metrics":
		return collectCommand(root, args, stdout)
	case "read-evidence":
		return evidenceCommand(root, args, stdout)
	case "show-project-status":
		return statusCommand(root, args, stdout)
	default:
		return fmt.Errorf("Unknown metrics command: %s", command)
	}
}

func saveMetricJSON(path, repository string, value any) error {
	output, err := auditFile(repository, path)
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
	return writeText(output, data, true)
}
