package spec

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var modelName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

// The execution journal needs the Git tree ID, never the model or TLC output.
type FormalModel struct {
	Invariants []string `json:"invariants"`
	Tree       string   `json:"tree"`
}

func (p *preparation) checkModels(report *Report) error {
	referenced := map[string]bool{}
	proposedModels := map[string]bool{}
	for _, req := range report.Requirements {
		for _, name := range req.Models {
			referenced[name] = true
		}
	}
	proposed := filepath.Join(p.root(), "models")
	if err := directory(proposed); err == nil {
		files, err := os.ReadDir(proposed)
		if err != nil {
			return err
		}
		for _, entry := range files {
			if !entry.IsDir() || !referenced[entry.Name()] {
				return fmt.Errorf("models/%s: expected a model directory referenced by an INV", entry.Name())
			}
			proposedModels[entry.Name()] = true
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	for name := range referenced {
		root := filepath.Join(proposed, name)
		if !proposedModels[name] {
			project := filepath.Join(p.key.Project, "sdd", "models")
			if err := directory(project); err != nil {
				return fmt.Errorf("missing model %s: %w", name, err)
			}
			root = filepath.Join(project, name)
		}
		if err := directory(root); err != nil {
			return err
		}
		for _, file := range []string{name + ".tla", name + ".cfg", "README.md"} {
			body, err := readFile(root, file)
			if err != nil {
				return err
			}
			if len(strings.TrimSpace(string(body))) == 0 {
				return fmt.Errorf("empty model file %s/%s", name, file)
			}
		}
	}
	return nil
}

// Prefer the proposed version. An unchanged model remains in the project.
// Resolve both paths in the checked commit, never in a worker's checkout.
func (p *preparation) pinModels(plan *CheckedPlan) error {
	for name, model := range plan.Models {
		proposed := "sdd/changes/" + p.key.Change + "/models/" + name
		project := "sdd/models/" + name
		trees, err := p.git("ls-tree", "-d", "--format=%(objectname) %(path)", plan.Revision, "--", proposed, project)
		if err != nil {
			return err
		}
		for _, line := range strings.Split(trees, "\n") {
			oid, path, _ := strings.Cut(line, " ")
			if path == proposed || path == project && model.Tree == "" {
				model.Tree = oid
			}
		}
		if model.Tree == "" {
			return fmt.Errorf("model %s is missing from the checked revision", name)
		}
		plan.Models[name] = model
	}
	return nil
}
