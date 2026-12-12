package setup

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/agent"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/instructions"
	"github.com/pmezard/go-difflib/difflib"
)

const agentDescription = "SDD worker for an explicitly assigned specification or implementation role."

var (
	sha256Pattern  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	linesWithEnd   = regexp.MustCompile(`[^\r\n\v\f\x1c-\x1e\x{85}\x{2028}\x{2029}]*(?:\r\n|[\r\n\v\f\x1c-\x1e\x{85}\x{2028}\x{2029}]|$)`)
	tomlAssignment = regexp.MustCompile(`^[ \t]*([A-Za-z0-9_-]+|"(?:[^"\\\r\n]|\\.)*"|'[^'\r\n]*')[ \t]*=[ \t]*`)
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
		if !objectFields(request, "inspection_file", "inspection_sha256", "agents") {
			return nil, errors.New("Use inspection_file with inspection_sha256 and agents only")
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
		request = object{"inspection": inspection, "agents": request["agents"]}
	}
	return makePlan(request)
}

func decide(value, current, fallback any, label string) (any, error) {
	choice := asObject(value)
	if choice == nil {
		return nil, fmt.Errorf("Explicit decision required for %s", label)
	}
	action := asString(choice["action"])
	if !slices.Contains([]string{"keep", "default", "set"}, action) {
		return nil, fmt.Errorf("Invalid decision for %s", label)
	}
	fields := []string{"action"}
	if action == "set" {
		fields = append(fields, "value")
	}
	if !objectFields(choice, fields...) {
		return nil, fmt.Errorf("Unexpected fields for %s", label)
	}
	switch action {
	case "default":
		current = fallback
	case "set":
		current = choice["value"]
	}
	if current != nil && !textValue(current) {
		return nil, fmt.Errorf("Invalid value for %s", label)
	}
	return current, nil
}

func profileDecisions(request object, names []string) (object, error) {
	if !objectFields(request, "inspection", "agents") {
		return nil, errors.New("Request requires inspection and agents only")
	}
	agentChoices := asObject(request["agents"])
	if !objectFields(agentChoices, names...) {
		return nil, fmt.Errorf("Choose a CLI for exactly these profiles: %s", strings.Join(names, ", "))
	}
	return agentChoices, nil
}

func makePlan(request object) (object, error) {
	presets := agent.ProfilePresets()
	names := keys(presets)
	agentChoices, err := profileDecisions(request, names)
	if err != nil {
		return nil, err
	}
	previous := asObject(request["inspection"])
	inputs := asObject(previous["inputs"])
	if inputs == nil {
		return nil, errors.New("Provide the inspect result")
	}
	if !equal(asObject(previous["evidence"])["role_contract_version"], roleContractVersion) {
		return nil, errors.New("Profile setup contract changed. Inspect again and reconcile choices")
	}
	current, err := inspectProject(asString(inputs["project_root"]), asString(inputs["user_agent_dir"]))
	if err != nil {
		return nil, err
	}
	if !equal(previous, current) {
		return nil, errors.New("Project or agent catalog changed; inspect again and reconcile choices")
	}
	project := asString(current["project_root"])
	operations, warnings := []object{}, []string{}
	addOperation := func(relative, after string) error {
		path, err := safeTarget(project, relative)
		if err != nil {
			return err
		}
		before, err := optionalBytes(path)
		if err != nil || bytes.Equal(before, []byte(after)) {
			return err
		}
		beforeText := string(unbom(before))
		if !utf8.Valid(before) {
			if relative != settingsPath {
				return fmt.Errorf("Invalid UTF-8 in %s", path)
			}
			// JSON cannot carry the original bytes as text. Keep them recoverable
			// in the plan and continue to check the hash of the actual file.
			beforeText = "base64:" + base64.StdEncoding.EncodeToString(before) + "\n"
			warnings = append(warnings, settingsPath+" is not UTF-8. The plan shows the original bytes in Base64.")
		}
		diff, err := difflib.GetUnifiedDiffString(difflib.UnifiedDiff{
			A: diffLines(beforeText), B: diffLines(after), Context: 3, FromFile: relative, ToFile: relative,
		})
		if err != nil {
			return err
		}
		var beforeValue, beforeHash any
		if before != nil {
			beforeValue, beforeHash = beforeText, digest(before)
		}
		operations = append(operations, object{"path": filepath.ToSlash(relative), "before_sha256": beforeHash,
			"before": beforeValue, "after": after, "after_sha256": digest([]byte(after)), "diff": diff})
		return nil
	}
	file, err := settingsFile(project)
	if err != nil {
		return nil, err
	}
	if !equal(file.Source, asObject(current["evidence"])["settings"]) {
		return nil, errors.New("Project settings changed. Inspect again")
	}
	if file.Reconfigure {
		warnings = append(warnings, "Project settings do not match the current format. Review the replacement of "+settingsPath+".")
	}
	selectedAgents := object{}
	commands := make(map[string]agent.Command, len(names))
	for _, name := range names {
		profile := asObject(asObject(current["agents"])[name])
		preset := presets[name]
		decision := asObject(agentChoices[name])
		cli := asString(decision["cli"])
		if cli != agent.CodexCLI {
			command, err := agent.ParseCommand(decision)
			if err != nil {
				return nil, fmt.Errorf("profile %s: %w", name, err)
			}
			commands[name] = command
			row := command.Fields()
			row["roles"] = preset.Roles
			selectedAgents[name] = row
			continue
		}
		commands[name] = agent.Command{CLI: cli}
		if !objectFields(decision, "cli", "model", "effort") {
			return nil, fmt.Errorf("Codex profile %s requires only cli, model and effort", name)
		}
		entry := asObject(profile["codex"])
		defaults := preset.Codex
		scope := entry["scope"]
		for _, field := range []string{"model", "effort"} {
			choice := asObject(decision[field])
			if choice == nil {
				return nil, fmt.Errorf("Decision missing for %s.%s", name, field)
			}
			if choice["action"] == "keep" {
				if scope == "missing" {
					return nil, fmt.Errorf("%s.%s is missing; accept its default or choose a value", name, field)
				}
				if entry[field] == nil {
					return nil, fmt.Errorf("%s.%s is unset; accept its default or explicitly choose inheritance with null", name, field)
				}
			}
		}
		model, err := decide(decision["model"], entry["model"], defaults["model"], name+".model")
		if err != nil {
			return nil, err
		}
		effort, err := decide(decision["effort"], entry["effort"], defaults["effort"], name+".effort")
		if err != nil {
			return nil, err
		}
		if err := agent.ValidateModelSettings(asString(model), asString(effort)); err != nil {
			return nil, fmt.Errorf("profile %s: %w", name, err)
		}
		row := object{"roles": preset.Roles, "cli": cli, "model": model, "effort": effort, "scope": scope}
		selectedAgents[name] = row
		if scope != "missing" && model == entry["model"] && effort == entry["effort"] {
			continue
		}
		row["scope"] = "project"
		var relative string
		var raw []byte
		if scope == "project" {
			relative, err = filepath.Rel(project, asString(entry["path"]))
			if err != nil {
				return nil, err
			}
		} else {
			relative = filepath.Join(".codex", "agents", name+".toml")
			target, err := safeTarget(project, relative)
			if err != nil {
				return nil, err
			}
			existing, err := optionalBytes(target)
			if err != nil {
				return nil, err
			}
			if existing != nil {
				return nil, fmt.Errorf("Agent filename already occupied: %s", relative)
			}
		}
		if path := asString(entry["path"]); path != "" {
			raw, err = os.ReadFile(path)
			if err != nil {
				return nil, fileError(err)
			}
		}
		after, err := renderAgent(raw, name, asString(model), asString(effort))
		if err != nil {
			return nil, err
		}
		if err := addOperation(relative, after); err != nil {
			return nil, err
		}
		if scope == "user" {
			warnings = append(warnings, name+": create a project override; personal definition remains unchanged")
		}
	}
	if after, changed := file.renderProfiles(commands); changed {
		if err := addOperation(settingsPath, after); err != nil {
			return nil, err
		}
	}
	result := object{"schema_version": 1, "request": request, "operations": operations, "selected_agents": selectedAgents, "warnings": warnings}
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

func renderAgent(raw []byte, name, model, effort string) (string, error) {
	if model == "inherit" {
		model = ""
	}
	if raw == nil {
		raw = []byte("name = " + jsonText(name, false, nil) + "\ndescription = " + jsonText(agentDescription, false, nil) +
			"\ndeveloper_instructions = " + jsonText(instructions.AgentProfile(), false, nil) + "\n")
	}
	content := editTOMLProfile(string(unbom(raw)), model, effort)
	data, err := parseAgent([]byte(content), name)
	if err != nil {
		return "", err
	}
	for key, value := range map[string]string{"model": model, "model_reasoning_effort": effort} {
		actual, present := data[key]
		if value == "" && present || value != "" && actual != value {
			return "", fmt.Errorf("Rendered Codex profile does not apply %s for %s", key, name)
		}
	}
	return content, nil
}
func editTOMLProfile(content, model, effort string) string {
	var result strings.Builder
	expected := map[string]string{"model": model, "model_reasoning_effort": effort}
	blankStart := 0
	offset := 0
	for offset < len(content) {
		begin := offset
		remaining := content[begin:]
		if strings.HasPrefix(strings.TrimLeft(remaining, " \t"), "[") {
			break
		}
		offset = tomlStatementEnd(content, begin)
		statement := content[begin:offset]
		match := tomlAssignment.FindStringSubmatchIndex(statement)
		if match != nil {
			key := tomlKey(statement[match[2]:match[3]])
			if value, exists := expected[key]; exists {
				delete(expected, key)
				if value != "" {
					valueEnd := tomlStringEnd(statement, match[1])
					result.WriteString(statement[:match[1]])
					result.WriteString(jsonText(value, false, nil))
					result.WriteString(statement[valueEnd:])
					blankStart = result.Len()
				}
				continue
			}
		}
		result.WriteString(statement)
		if strings.TrimSpace(statement) != "" {
			blankStart = result.Len()
		}
	}
	prior := result.String()
	var insertion strings.Builder
	for _, key := range []string{"model", "model_reasoning_effort"} {
		if value := expected[key]; value != "" {
			fmt.Fprintf(&insertion, "%s = %s\n", key, jsonText(value, false, nil))
		}
	}
	if insertion.Len() == 0 {
		return prior + content[offset:]
	}
	before, trailing := prior[:blankStart], prior[blankStart:]
	if before != "" && !strings.HasSuffix(before, "\n") {
		before += "\n"
	}
	if trailing == "" && offset < len(content) {
		trailing = "\n"
	}
	return before + insertion.String() + trailing + content[offset:]
}

func tomlKey(raw string) string {
	switch raw[0] {
	case '\'':
		return raw[1 : len(raw)-1]
	case '"':
		key, _ := strconv.Unquote(raw)
		return key
	default:
		return raw
	}
}

// The original profile has already been parsed. Scan its statements to locate
// the profile fields while preserving comments, unrelated values and tables.
func tomlStatementEnd(text string, start int) int {
	depth := 0
	for offset := start; offset < len(text); {
		switch text[offset] {
		case '"', '\'':
			offset = tomlStringEnd(text, offset)
			continue
		case '#':
			if end := strings.IndexByte(text[offset:], '\n'); end >= 0 {
				offset += end
				continue
			}
			return len(text)
		case '[', '{':
			depth++
		case ']', '}':
			depth--
		case '\n':
			if depth == 0 {
				return offset + 1
			}
		}
		offset++
	}
	return len(text)
}

func tomlStringEnd(text string, start int) int {
	if start >= len(text) {
		return len(text)
	}
	quote := text[start]
	multiline := start+2 < len(text) && text[start+1] == quote && text[start+2] == quote
	offset := start + 1
	if multiline {
		offset += 2
	}
	for offset < len(text) {
		if text[offset] == '\\' && quote == '"' {
			offset += 2
			continue
		}
		if text[offset] != quote {
			offset++
			continue
		}
		if !multiline {
			return offset + 1
		}
		end := offset + 1
		for end < len(text) && text[end] == quote {
			end++
		}
		if end-offset >= 3 {
			return end
		}
		offset = end
	}
	return len(text)
}

func planSummary(plan object) object {
	request := asObject(plan["request"])
	inspection := asObject(request["inspection"])
	operations := []object{}
	for _, row := range plan["operations"].([]object) {
		operations = append(operations, object{"path": row["path"], "diff": row["diff"]})
	}
	return object{"project_root": inspection["project_root"], "host": inspection["host"], "plan_id": plan["plan_id"],
		"selected_agents": plan["selected_agents"], "warnings": plan["warnings"], "operations": operations}
}
