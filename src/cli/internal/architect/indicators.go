package architect

import (
	"fmt"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/modules"
)

// File edges and supported pairs are computed once project-wide. A link
// between siblings is external to both children and internal to their parent.
func architectureIndicators(config record, declaration *modules.Declaration, sources map[string]record, mappings map[string]string, artifacts, policy record, analysis *measurementAnalysis) (record, error) {
	history := object(artifacts["history"])
	params := object(object(policy["measurements"])["history"])
	today := todayUTC()
	since, err := time.Parse(time.DateOnly, str(history["since"]))
	until, untilErr := time.Parse(time.DateOnly, str(history["until"]))
	if history["format"] != "git-history" || err != nil || untilErr != nil || since.After(today.AddDate(0, 0, -integer(params["history_days"]))) || until.Before(today) {
		return nil, fmt.Errorf("History does not cover the configured observation window")
	}
	if len(mappings) == 0 {
		return nil, fmt.Errorf("No production JVM classes mapped to sources")
	}
	edges := edgeWeights{}
	for pair := range analysis.classEdges {
		from, to := mappings[pair.from], mappings[pair.to]
		if sources[from] == nil || sources[to] == nil {
			return nil, fmt.Errorf("Incomplete JVM source mapping for %s -> %s", pair.from, pair.to)
		}
		if from != to {
			edges[edge{from, to}] = 1
		}
	}
	paths := map[string][]string{}
	summaries := record{}
	newSummary := func() record {
		return record{"internal_edges": 0, "incoming_edges": 0, "outgoing_edges": 0, "cyclic_files": 0, "internal_pairs": 0, "boundary_pairs": 0}
	}
	project := newSummary()
	for _, path := range declaration.ModulePaths() {
		summaries[path[len(path)-1]] = newSummary()
	}
	for file, source := range sources {
		paths[file] = declaration.PackagePath(str(source["package"]))
	}
	inc := func(summary record, key string) { summary[key] = integer(summary[key]) + 1 }
	count := func(from, to, internal, outgoing, incoming string) {
		inc(project, internal)
		left, right := paths[from], paths[to]
		common := 0
		for common < min(len(left), len(right)) && left[common] == right[common] {
			inc(object(summaries[left[common]]), internal)
			common++
		}
		for _, name := range left[common:] {
			inc(object(summaries[name]), outgoing)
		}
		for _, name := range right[common:] {
			inc(object(summaries[name]), incoming)
		}
	}
	for pair := range edges {
		count(pair.from, pair.to, "internal_edges", "outgoing_edges", "incoming_edges")
	}
	for _, group := range components(newAdjacency(nil, edges, false), newAdjacency(nil, edges, true)) {
		if len(group) < 2 {
			continue
		}
		for _, file := range group {
			inc(project, "cyclic_files")
			for _, module := range paths[file] {
				inc(object(summaries[module]), "cyclic_files")
			}
		}
	}
	for _, row := range analysis.rows["coupling/file-pair"] {
		if row["live_production"] == true && supportedPair(row, policy) {
			count(str(row["left"]), str(row["right"]), "internal_pairs", "boundary_pairs", "boundary_pairs")
		}
	}
	for _, row := range analysis.rows["cohesion/module"] {
		object(summaries[str(row["module"])])["cohesion"] = pick(row, []string{"internal", "boundary", "value", "status"})
	}
	return record{"schema_version": 2, "collected_at": isoNow(), "scope": collectionParameters(config), "tools": artifacts,
		"history": params, "coupling": object(policy["signals"])["coupling"], "project": project, "modules": summaries}, nil
}
