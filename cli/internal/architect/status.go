package architect

import (
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
)

func statusCommand(root string, args options, stdout io.Writer) error {
	paths, err := collectionPaths(root, args.get("collection"))
	if err != nil {
		return err
	}
	audit := paths.AuditDir
	collection, err := readObject(filepath.Join(audit, "collection.json"))
	if err != nil {
		return err
	}
	if collection["route"] != "full" || collection["status"] != "complete" {
		return fmt.Errorf("Publish status only after a complete full audit")
	}
	for name := range artifactFormats {
		if object(object(collection["artifacts"])[name])["status"] != "complete" {
			return fmt.Errorf("Missing complete measurement source: %s", name)
		}
	}
	destination := paths.StatusDir
	if _, err := checkedReport(paths, paths.Report); err != nil {
		return fmt.Errorf("check report.md before status publication: %w", err)
	}
	artifact := object(collection["architecture_indicators"])
	if artifact["status"] != "complete" {
		return fmt.Errorf("Aggregate calculations are incomplete")
	}
	artifactPath, ok := artifact["path"]
	if !ok {
		return fmt.Errorf("'path'")
	}
	path, err := resolve(joinPath(audit, filepath.FromSlash(str(artifactPath))))
	if err != nil {
		return err
	}
	if !within(path, audit) {
		return fmt.Errorf("Aggregate input must be inside the selected audit")
	}
	doc, err := readDocument(path, "")
	if err != nil {
		return err
	}
	value := object(doc.value)
	if value == nil {
		return fmt.Errorf("expected a JSON object")
	}
	relative, _ := filepath.Rel(destination, audit)
	value["audit"] = filepath.ToSlash(relative)
	report, err := filepath.Rel(destination, paths.Report)
	if err != nil {
		return err
	}
	value["report"] = filepath.ToSlash(report)
	moduleOrder := keys(object(value["modules"]))
	markdown, err := renderStatus(value, moduleOrder)
	if err != nil {
		return err
	}
	encoded, err := encodeJSON(value, true)
	if err != nil {
		return err
	}
	guide, err := assets.ReadFile("assets/status-indicators.md")
	if err != nil {
		return err
	}
	output := record{}
	for _, item := range []struct{ key, name string }{{"json", "status.json"}, {"markdown", "status.md"}, {"guide", "status-indicators.md"}} {
		path := filepath.Join(destination, item.name)
		resolved, err := resolve(path)
		if err != nil {
			return err
		}
		if resolved != path {
			return fmt.Errorf("Status output redirected by a symlink")
		}
		output[item.key] = path
	}
	if err := writeText(str(output["guide"]), guide, false); err != nil {
		return err
	}
	if err := writeText(str(output["json"]), encoded, false); err != nil {
		return err
	}
	if err := writeText(str(output["markdown"]), []byte(markdown), false); err != nil {
		return err
	}
	return printJSON(stdout, output, false)
}

var templateVariable = regexp.MustCompile(`\$([A-Za-z_][A-Za-z0-9_]*)`)

func statusTemplate(name string, substitutions record) (string, error) {
	data, err := assets.ReadFile("assets/" + name)
	if err != nil {
		return "", err
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	var missing string
	text = templateVariable.ReplaceAllStringFunc(text, func(variable string) string {
		key := variable[1:]
		value, found := substitutions[key]
		if !found && missing == "" {
			missing = key
		}
		return display(value)
	})
	if missing != "" {
		return "", fmt.Errorf("%s", quoted(missing))
	}
	return text, nil
}

func statusPercent(value any) string {
	if value == nil {
		return "Неприменимо"
	}
	return fmt.Sprintf("%.1f%%", 100*numeric(value))
}

func statusLabel(value string) string {
	return strings.NewReplacer("|", `\|`, "\n", " ").Replace(value)
}

func tableRow(cells ...any) string {
	parts := make([]string, 0, len(cells))
	for _, cell := range cells {
		parts = append(parts, display(cell))
	}
	return "| " + strings.Join(parts, " | ") + " |"
}

func renderStatus(value record, moduleOrder []string) (string, error) {
	if integer(value["schema_version"]) != 2 || object(value["project"]) == nil || object(value["modules"]) == nil {
		return "", fmt.Errorf("Expected project and module architecture indicators")
	}
	rows := []string{}
	appendRow := func(label string, row record) error {
		for _, field := range []string{"internal_edges", "incoming_edges", "outgoing_edges", "cyclic_files", "internal_pairs", "boundary_pairs"} {
			if _, ok := decimal(row[field]); !ok {
				return fmt.Errorf("Missing %s for %s", field, label)
			}
		}
		cohesion := "—"
		if metric := object(row["cohesion"]); metric != nil {
			cohesion = statusPercent(metric["value"])
		}
		rows = append(rows, tableRow(statusLabel(label), row["internal_edges"], row["incoming_edges"], row["outgoing_edges"],
			row["cyclic_files"], cohesion, row["internal_pairs"], row["boundary_pairs"]))
		return nil
	}
	if err := appendRow("Весь проект", object(value["project"])); err != nil {
		return "", err
	}
	for _, name := range moduleOrder {
		if err := appendRow(name, object(object(value["modules"])[name])); err != nil {
			return "", err
		}
	}
	history := object(object(value["tools"])["history"])
	return statusTemplate("status.template.md", record{"report": (&url.URL{Path: str(value["report"])}).EscapedPath(), "collected_at": value["collected_at"],
		"since": history["since"], "until": history["until"], "rows": strings.Join(rows, "\n")})
}
