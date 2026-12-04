package architect

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
)

type option struct {
	name     string
	count    int // zero is a switch, negative means one or more values
	required bool
}

var metricsOptions = map[string][]option{
	"read-policy":              {{"defaults", 0, false}, {"collection", 1, false}, {"get", 1, false}, {"output", 1, false}},
	"read-collection-settings": {},
	"configure-collection":     {{"input", 1, false}, {"output", 1, true}},
	"collect-metrics":          {{"config", 1, true}, {"output", 1, true}, {"fresh", 0, false}, {"focused", 0, false}},
	"read-evidence":            {{"collection", 1, true}, {"output", 1, true}, {"group", 1, false}, {"files", -1, false}, {"co-change", 2, false}, {"dependencies", -1, false}},
	"show-project-status":      {{"collection", 1, true}},
	"rank-recommendations":     {{"collection", 1, true}, {"recommendations", 1, true}, {"output", 1, true}, {"markdown", 1, false}},
}

type options map[string][]string

func (o options) get(name string) string {
	if len(o[name]) > 0 {
		return o[name][0]
	}
	return ""
}

func (o options) has(name string) bool {
	_, ok := o[name]
	return ok
}

func parseOptions(args []string, schema []option) (options, error) {
	parsed := options{}
	for len(args) > 0 {
		argument, rest := args[0], args[1:]
		flag, explicitValue, inline := strings.Cut(argument, "=")
		if !strings.HasPrefix(flag, "--") {
			return nil, fmt.Errorf("unrecognized arguments: %s", argument)
		}
		found := false
		for _, spec := range schema {
			if flag != "--"+spec.name {
				continue
			}
			found = true
			values := []string{}
			if inline {
				if spec.count == 0 {
					return nil, fmt.Errorf("argument %s: ignored explicit argument %q", flag, explicitValue)
				}
				values = append(values, explicitValue)
			} else {
				for len(rest) > 0 && !strings.HasPrefix(rest[0], "--") && (spec.count < 0 || len(values) < spec.count) {
					values, rest = append(values, rest[0]), rest[1:]
				}
			}
			if spec.count < 0 && len(values) == 0 {
				return nil, fmt.Errorf("argument %s: expected at least one argument", flag)
			}
			if spec.count >= 0 && len(values) != spec.count {
				if spec.count == 1 {
					return nil, fmt.Errorf("argument %s: expected one argument", flag)
				}
				return nil, fmt.Errorf("argument %s: expected %d arguments", flag, spec.count)
			}
			parsed[spec.name] = values
			break
		}
		if !found {
			return nil, fmt.Errorf("unrecognized arguments: %s", argument)
		}
		args = rest
	}
	var missing []string
	for _, spec := range schema {
		if spec.required && !parsed.has(spec.name) {
			missing = append(missing, "--"+spec.name)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("the following arguments are required: %s", strings.Join(missing, ", "))
	}
	return parsed, nil
}

// Run executes a measurement or audit state operation.
func Run(command string, args []string, stdout, stderr io.Writer) int {
	schema, metrics := metricsOptions[command]
	if !metrics {
		schema = []option{{"report-dir", 1, true}}
		switch command {
		case "write-audit-state":
			schema = append(schema, option{"input", 1, false})
		case "read-audit-state", "check-audit-state":
		default:
			printDiagnostic(stderr, "Unknown audit command: "+command)
			return 2
		}
	}
	usage := "Usage: sdd skill architect " + command + " [-h]"
	for _, spec := range schema {
		flag := "--" + spec.name
		if spec.count != 0 {
			flag += " " + strings.ToUpper(strings.ReplaceAll(spec.name, "-", "_"))
		}
		if !spec.required {
			flag = "[" + flag + "]"
		}
		usage += " " + flag
	}
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	parsed, err := parseOptions(args, schema)
	if err == nil && metrics {
		if command == "read-policy" && parsed.has("defaults") && parsed.has("collection") {
			err = fmt.Errorf("argument --collection: not allowed with argument --defaults")
		}
		if command == "read-evidence" {
			var selected string
			for _, query := range []string{"group", "files", "co-change", "dependencies"} {
				if parsed.has(query) {
					if selected != "" {
						err = fmt.Errorf("argument --%s: not allowed with argument --%s", query, selected)
						break
					}
					selected = query
				}
			}
			if selected == "" {
				err = fmt.Errorf("one of the arguments --group --files --co-change --dependencies is required")
			}
		}
	}
	if err != nil {
		printDiagnostic(stderr, usage)
		printDiagnostic(stderr, fmt.Sprintf("sdd skill architect %s: error: %s", command, err))
		return 2
	}
	if !metrics {
		var code int
		code, err = runAuditState(command, parsed, os.Stdin, stdout)
		if err != nil {
			printDiagnostic(stderr, "Audit state error: "+err.Error())
			return 1
		}
		return code
	}
	if err := runMetrics(command, parsed, os.Stdin, stdout); err != nil {
		printDiagnostic(stderr, "sdd-architect: "+err.Error())
		return 2
	}
	return 0
}

func printDiagnostic(writer io.Writer, diagnostic string) {
	text := diagnostic + "\n"
	if runtime.GOOS == "windows" {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	fmt.Fprint(writer, text)
}
