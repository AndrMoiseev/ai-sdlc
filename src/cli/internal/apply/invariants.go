package apply

import (
	"slices"
	"strings"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
)

func modelTrees(plan *spec.CheckedPlan, id string) map[string]string {
	var trees map[string]string
	for name, model := range plan.Models {
		if slices.Contains(model.Invariants, id) {
			if trees == nil {
				trees = map[string]string{}
			}
			trees[name] = model.Tree
		}
	}
	return trees
}

// Compare the immutable tree submitted for acceptance, not any checkout.
// Leave failed results recordable so the orchestrator can add a correction.
func checkProjectRules(project, tip string, plan *spec.CheckedPlan, results []assessmentResult) error {
	checked := map[string]bool{}
	for _, r := range results {
		id := r.Criterion
		if r.Outcome != "passed" || len(plan.Counterexamples[id]) == 0 {
			continue
		}
		file := "sdd/invariants/" + id + ".md"
		mode, err := gitRun(project, "ls-tree", "--format=%(objectmode)", tip, "--", file)
		if err != nil || !strings.HasPrefix(mode, "100") {
			return notReady("expected regular file %s at %s", file, tip)
		}
		body, err := gitRun(project, "cat-file", "blob", tip+":"+file)
		if err != nil {
			return notReady("cannot read %s at %s: %v", file, tip, err)
		}
		if err := plan.CheckInvariant(id, []byte(body)); err != nil {
			return notReady("%s: %v", file, err)
		}
		for name, expected := range modelTrees(plan, id) {
			if checked[name] {
				continue
			}
			path := "sdd/models/" + name
			tree, err := gitRun(project, "rev-parse", "--verify", tip+":"+path)
			if err != nil || tree != expected {
				return notReady("%s: expected checked model %s for %s", path, expected, id)
			}
			checked[name] = true
		}
	}
	return nil
}
