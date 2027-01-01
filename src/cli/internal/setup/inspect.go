package setup

import (
	"errors"
	"slices"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
)

// Increment when changes to setup rules invalidate earlier inspections.
const roleContractVersion = 9

type profileFiles map[string]*settingsDocument

func settingsRoots(root string) (string, string, error) {
	project, err := projectDirectory(root, "project_root must be a directory")
	if err != nil {
		return "", "", err
	}
	home, err := agent.UserRoot()
	if err != nil {
		return "", "", err
	}
	if home == project {
		return "", "", errors.New("the project and user settings must have different roots")
	}
	return project, home, nil
}

func readProfileFiles(root string) (profileFiles, error) {
	project, home, err := settingsRoots(root)
	if err != nil {
		return nil, err
	}
	user, err := settingsFile(home)
	if err != nil {
		return nil, err
	}
	local, err := settingsFile(project)
	if err != nil {
		return nil, err
	}
	return profileFiles{"user": user, "project": local}, nil
}

func inspectCommand(_ arguments) (object, error) {
	files, err := readProfileFiles(".")
	if err != nil {
		return nil, err
	}
	return files.inspection(), nil
}

func (files profileFiles) row(name string) object {
	row := object{}
	for level, setting := range agent.ProfileLevels(name, files["user"].Settings, files["project"].Settings) {
		fields := setting.Fields()
		fields["source"] = setting.Source
		fields["explicit"] = setting.Source == level
		row[level] = fields
	}
	return row
}

func (files profileFiles) inspection() object {
	agents, roles, settings := object{}, object{}, object{}
	for role, name := range agent.RoleProfiles() {
		roles[role] = name
		if _, ok := agents[name]; !ok {
			agents[name] = files.row(name)
		}
	}
	invalid := []string{}
	for _, scope := range []string{"user", "project"} {
		file := files[scope]
		settings[scope] = object{"path": file.path, "sha256": file.Source["sha256"]}
		if file.Reconfigure {
			invalid = append(invalid, scope)
		}
	}
	result := object{
		"schema_version": 1, "project_root": files["project"].root, "host": "herdr",
		"roles": roles, "agents": agents, "reconfigure_profiles": invalid,
		"apply":    files["project"].applySummary(),
		"evidence": object{"settings": settings, "role_contract_version": roleContractVersion},
	}
	result["snapshot"] = identity(result)
	return result
}

func sortedUnique(values []string) []string {
	result := append([]string{}, values...)
	slices.Sort(result)
	return slices.Compact(result)
}
