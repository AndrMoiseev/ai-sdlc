package setup

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
	"github.com/pmezard/go-difflib/difflib"
)

var (
	sha256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
	linesWithEnd  = regexp.MustCompile(`[^\r\n\v\f\x1c-\x1e\x{85}\x{2028}\x{2029}]*(?:\r\n|[\r\n\v\f\x1c-\x1e\x{85}\x{2028}\x{2029}]|$)`)
)

func planCommand(args arguments) (object, error) {
	path := resolve(args.value("request"))
	value, err := readJSON(path)
	if err != nil {
		return nil, err
	}
	request := asObject(value)
	if request == nil {
		return nil, errors.New("Request must be a JSON object")
	}
	_, hasFile := request["inspection_file"]
	_, hasHash := request["inspection_sha256"]
	if hasFile || hasHash {
		if !objectFields(request, "inspection_file", "inspection_sha256", "agents") &&
			!objectFields(request, "inspection_file", "inspection_sha256", "agents", "apply") {
			return nil, errors.New("use inspection_file with inspection_sha256, agents and optional apply")
		}
		source, expected := asString(request["inspection_file"]), asString(request["inspection_sha256"])
		if strings.TrimSpace(source) == "" {
			return nil, errors.New("inspection_file must be a file path")
		}
		if !sha256Pattern.MatchString(expected) {
			return nil, errors.New("inspection_sha256 must be the SHA-256 returned by inspect --output")
		}
		source = resolve(anchored(filepath.Dir(path), source))
		if isDir(source) {
			return nil, errors.New("inspection_file must be a JSON file")
		}
		raw, err := os.ReadFile(source)
		if err != nil {
			return nil, fileError(err)
		}
		if digest(raw) != expected {
			return nil, errors.New("Inspection file changed; inspect again and reconcile choices")
		}
		inspection, err := decodeJSON(raw, nil)
		if err != nil {
			return nil, err
		}
		delete(request, "inspection_file")
		delete(request, "inspection_sha256")
		request["inspection"] = inspection
	}
	return makePlan(".", request)
}

func profileDecision(decision object) (string, *agent.Profile, error) {
	scope := asString(decision["scope"])
	if scope != "user" && scope != "project" {
		return "", nil, errors.New("choose scope user or project explicitly")
	}
	switch decision["action"] {
	case "inherit":
		if objectFields(decision, "scope", "action") {
			return scope, nil, nil
		}
	case "set":
		if objectFields(decision, "scope", "action", "profile") {
			profile, err := agent.ParseProfile(asObject(decision["profile"]))
			return scope, &profile, err
		}
	}
	return "", nil, errors.New("use action set with a complete profile, or inherit without a profile")
}

func makePlan(root string, request object) (object, error) {
	choices := asObject(request["agents"])
	if choices == nil || (!objectFields(request, "inspection", "agents") && !objectFields(request, "inspection", "agents", "apply")) {
		return nil, errors.New("request requires an inspection, an agents object and optional apply")
	}
	limits := asObject(request["apply"])
	if _, present := request["apply"]; present && limits == nil {
		return nil, errors.New("apply must be a project settings object")
	}
	if len(choices) == 0 && len(limits) == 0 {
		return nil, errors.New("choose at least one profile or apply setting")
	}
	files, err := readProfileFiles(root)
	if err != nil {
		return nil, err
	}
	current := files.inspection()
	if !equal(request["inspection"], current) {
		return nil, errors.New("Settings or setup contract changed; inspect again and reconcile choices")
	}

	changed := map[string]bool{}
	selected := object{}
	warnings := []string{}
	roles := asObject(current["roles"])
	for _, name := range keys(choices) {
		if _, ok := asObject(current["agents"])[name]; !ok {
			return nil, fmt.Errorf("unknown SDD profile %q", name)
		}
		decision := asObject(choices[name])
		scope, profile, err := profileDecision(decision)
		if err != nil {
			return nil, fmt.Errorf("profile %s: %w", name, err)
		}
		file := files[scope]
		if file.setProfile(name, profile) || file.Reconfigure {
			changed[scope] = true
		}
		if _, overridden := files["user"].Profiles[name]; scope == "project" && overridden {
			warnings = append(warnings, name+": the user setting overrides the project setting for this user")
		}
		affected := []string{}
		for _, role := range keys(roles) {
			if roles[role] == name {
				affected = append(affected, role)
			}
		}
		row := files.row(name)
		row["roles"], row["scope"], row["action"] = affected, scope, decision["action"]
		selected[name] = row
	}

	project := files["project"]
	if len(limits) > 0 {
		if project.Reconfigure && !changed["project"] {
			return nil, errors.New("an apply change cannot replace invalid project profiles; review project reconfiguration first")
		}
		if value, exists := project.data["apply"]; exists && asObject(value) == nil {
			warnings = append(warnings, "Invalid apply group. Review its replacement in "+project.path+".")
		}
		modified, err := project.setApply(limits)
		if err != nil {
			return nil, err
		}
		if modified {
			changed["project"] = true
		}
	}

	operations := []object{}
	for _, scope := range keys(changed) {
		file := files[scope]
		if file.Reconfigure {
			warnings = append(warnings, "Invalid "+scope+" settings. Review the replacement of "+file.path+".")
		}
		beforeText := string(unbom(file.raw))
		if !utf8.Valid(file.raw) {
			beforeText = "base64:" + base64.StdEncoding.EncodeToString(file.raw) + "\n"
			warnings = append(warnings, file.path+" is not UTF-8. The original bytes are shown in Base64.")
		}
		after := jsonText(file.data, true, file.order) + "\n"
		if scope == "project" {
			if err := parseSettings(file.path, []byte(after)).ApplyError; err != nil {
				return nil, err
			}
		}
		diff, err := difflib.GetUnifiedDiffString(difflib.UnifiedDiff{
			A: diffLines(beforeText), B: diffLines(after), Context: 3, FromFile: file.path, ToFile: file.path,
		})
		if err != nil {
			return nil, err
		}
		var before any
		if file.raw != nil {
			before = beforeText
		}
		operations = append(operations, object{"scope": scope, "path": file.path, "before_sha256": file.Source["sha256"],
			"before": before, "after": after, "after_sha256": digest([]byte(after)), "diff": diff})
	}
	result := object{"schema_version": 1, "request": request, "operations": operations, "selected_agents": selected, "warnings": warnings}
	if len(limits) > 0 {
		result["apply"] = project.applySummary()
	}
	result["plan_id"] = identity(result)
	return result, nil
}

func diffLines(text string) []string {
	result := linesWithEnd.FindAllString(text, -1)
	if len(result) > 0 && result[len(result)-1] == "" {
		return result[:len(result)-1]
	}
	return result
}

func planSummary(plan object) object {
	request := asObject(plan["request"])
	inspection := asObject(request["inspection"])
	operations := []object{}
	for _, row := range plan["operations"].([]object) {
		operations = append(operations, object{"scope": row["scope"], "path": row["path"], "diff": row["diff"]})
	}
	summary := object{"project_root": inspection["project_root"], "host": inspection["host"], "plan_id": plan["plan_id"],
		"selected_agents": plan["selected_agents"], "warnings": plan["warnings"], "operations": operations}
	if limits, present := plan["apply"]; present {
		summary["apply"] = limits
	}
	return summary
}
