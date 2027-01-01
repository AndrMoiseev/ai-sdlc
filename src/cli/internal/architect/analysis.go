package architect

import (
	"strings"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/modules"
)

type measurementAnalysis struct {
	rows       map[string][]record
	outcomes   map[string]record
	selections map[string][]record
	gaps       []record
	classEdges edgeWeights
	commits    []record
}

func measurementNumber(value any, reason string) record {
	if value != nil {
		return record{"status": "measured", "value": value}
	}
	if reason == "" {
		reason = "Input is unavailable"
	}
	return record{"status": "unknown", "value": nil, "reason": reason}
}

func mergeRecords(values ...record) record {
	result := record{}
	for _, value := range values {
		for key, item := range value {
			result[key] = item
		}
	}
	return result
}

func (analysis *measurementAnalysis) add(identifier string, row record) {
	analysis.rows[identifier] = append(analysis.rows[identifier], row)
}

func (analysis *measurementAnalysis) addGap(artifact, reason string, details record) {
	gap := record{"reason": reason}
	if artifact != "" {
		gap["artifact"] = artifact
	}
	analysis.gaps = append(analysis.gaps, mergeRecords(gap, details))
}

func (analysis *measurementAnalysis) prepareOutcomes(inputs record) {
	for name, measurement := range catalog {
		status := "complete"
		var reasons []string
		for _, input := range measurement.inputs {
			outcome := object(inputs[input])
			if outcome["status"] != "complete" {
				if outcome["status"] == "error" || status == "error" {
					status = "error"
				} else {
					status = "unavailable"
				}
				reasons = append(reasons, input+": "+str(pickDefault(outcome, "reason", "No source configured")))
			}
		}
		outcome := record{"status": status}
		if len(reasons) > 0 {
			outcome["reason"] = strings.Join(reasons, "; ")
		}
		analysis.outcomes[name] = outcome
	}
}

func prepareMeasurements(config record, declaration *modules.Declaration, sources map[string]record, mappings map[string]string, mappingGaps []record, raw map[string]string, artifacts, policy record, sourceError error) (*measurementAnalysis, error) {
	analysis := &measurementAnalysis{rows: map[string][]record{}, outcomes: map[string]record{}, gaps: []record{}}
	for _, gap := range mappingGaps {
		analysis.gaps = append(analysis.gaps, mergeRecords(record{"artifact": "mapping"}, gap))
	}
	meta := func(name string) record { return object(artifacts[name]) }
	parsed := func(name string, err error) {
		if err != nil {
			metadata := meta(name)
			metadata["status"], metadata["reason"] = "error", err.Error()
		}
	}
	var err error
	if text, found := raw["dependencies"]; found {
		analysis.classEdges, err = parseDependencies(text, str(meta("dependencies")["format"]), stringsOf(config["package_prefixes"]), stringsOf(config["exclude_classes"]))
		parsed("dependencies", err)
	}
	if text, found := raw["history"]; found {
		analysis.commits, err = parseHistory(text, meta("history"))
		parsed("history", err)
	}
	for _, name := range keys(artifacts) {
		if spec := meta(name); spec["status"] != "complete" {
			analysis.addGap(name, str(pickDefault(spec, "reason", "Source is unavailable")), nil)
		}
	}
	sourceOutcomes := record{"status": "complete"}
	if len(sources) == 0 && !truthy(config["source_roots"]) {
		sourceOutcomes = record{"status": "unavailable", "reason": "No source population supplied"}
	}
	if sourceError != nil {
		sourceOutcomes = record{"status": "error", "reason": sourceError.Error()}
		analysis.addGap("sources", sourceError.Error(), nil)
	}
	mappingOutcomes := record{"status": "complete"}
	if len(mappings) == 0 && !truthy(config["class_directories"]) && !truthy(config["class_files"]) {
		mappingOutcomes = record{"status": "unavailable", "reason": "No JVM-to-source mapping supplied"}
	}
	if len(mappingGaps) > 0 && len(mappings) == 0 {
		mappingOutcomes = record{"status": "error", "reason": "JVM-to-source mapping could not be resolved"}
	}
	analysis.prepareOutcomes(mergeRecords(artifacts, record{"sources": sourceOutcomes, "mapping": mappingOutcomes}))
	packages := map[string][]string{}
	maxDepth := 0
	for _, path := range declaration.ModulePaths() {
		maxDepth = max(maxDepth, len(path))
	}
	fileModules := map[string][]string{}
	for _, file := range keys(sources) {
		source := sources[file]
		pkg := str(source["package"])
		modulePath := declaration.PackagePath(pkg)
		fileModules[file] = modulePath
		packages[pkg] = append(packages[pkg], file)
		analysis.add("source-files/file", record{"file": file, "package": pkg, "language": source["language"], "module_path": modulePath})
	}
	for name, path := range mappings {
		origin := "JVM SourceFile"
		if _, found := object(config["class_files"])[name]; found {
			origin = "explicit"
		}
		analysis.add("class-files/class", record{"class": name, "file": path, "source": origin})
	}
	if analysis.classEdges != nil {
		packageEdges := aggregate(analysis.classEdges, func(name string) (string, bool) { return packageOf(name), true })
		emitGraph(analysis, "class", analysis.classEdges, nil, 0)
		emitGraph(analysis, "package", packageEdges, nil, 0)
		emitModuleGraphs(analysis, packageEdges, declaration, packages, maxDepth)
		emitModuleViews(analysis, packageEdges, declaration, policy)
	}
	missing := map[string]bool{}
	for pair := range analysis.classEdges {
		for _, class := range []string{pair.from, pair.to} {
			if mappings[class] == "" {
				missing[class] = true
			}
		}
	}
	if len(missing) > 0 {
		analysis.addGap("mapping", "Dependency classes without a source mapping", record{"classes": keys(missing)})
	}
	if meta("history")["status"] == "complete" {
		limit := integer(object(object(policy["measurements"])["history"])["maximum_changeset_size"])
		analysis.emitHistory(sources, mappings, fileModules, maxDepth, limit, len(missing)+len(mappingGaps) == 0)
	}
	for identifier := range catalog {
		if err := sortedMeasurementRows(identifier, analysis.rows[identifier]); err != nil {
			return nil, err
		}
	}
	analysis.selections = prepareSelections(analysis, artifacts, policy)
	return analysis, nil
}

// Members are distinct and sorted so an unordered pair has one key.
func countCoChanges(members []string, frequencies map[string]int, shared edgeWeights) {
	for index, left := range members {
		frequencies[left]++
		for _, right := range members[index+1:] {
			shared[edge{left, right}]++
		}
	}
}

func couplingRow(pair edge, support int, frequencies map[string]int) record {
	left, right := frequencies[pair.from], frequencies[pair.to]
	return record{"left": pair.from, "right": pair.to, "left_frequency": left, "right_frequency": right,
		"shared": support, "average_frequency": float64(left+right) / 2, "value": 200 * support / (left + right), "status": "measured"}
}

// Apply the whole-commit size filter before computing either denominator.
// A commit counts once per module at each projection depth.
func (analysis *measurementAnalysis) emitHistory(sources map[string]record, mappings map[string]string, fileModules map[string][]string, maxDepth, limit int, mappingComplete bool) {
	for _, commit := range analysis.commits {
		files := stringsOf(commit["files"])
		analysis.add("changes/commit", record{"commit": commit["revision"], "date": commit["date"], "changeset_size": len(files), "files": files})
	}
	fileEdges := map[edge]bool{}
	mappedFiles := map[string]bool{}
	for _, file := range mappings {
		mappedFiles[file] = true
	}
	for pair := range analysis.classEdges {
		left, right := mappings[pair.from], mappings[pair.to]
		if left != "" && right != "" {
			fileEdges[edge{left, right}] = true
		}
	}
	for depth := 0; depth <= maxDepth; depth++ {
		frequencies, shared := map[string]int{}, edgeWeights{}
		for _, commit := range analysis.commits {
			files := stringsOf(commit["files"])
			if len(files) > limit {
				continue
			}
			touched := map[string]bool{}
			for _, file := range files {
				if depth == 0 {
					if sources[file] != nil || analysis.outcomes["source-files/file"]["status"] != "complete" {
						touched[file] = true
					}
				} else if name := moduleAtDepth(fileModules[file], depth); name != "" {
					touched[name] = true
				}
			}
			countCoChanges(keys(touched), frequencies, shared)
		}
		for pair, support := range shared {
			row := couplingRow(pair, support, frequencies)
			if depth > 0 {
				row["depth"] = depth
				analysis.add("coupling/module-pair", row)
				continue
			}
			left, right := pair.from, pair.to
			live := sources[left] != nil && sources[right] != nil
			row["live_production"] = live
			if live {
				row["cross_package"] = sources[left]["package"] != sources[right]["package"]
			}
			a, b := fileModules[left], fileModules[right]
			if len(a) > 0 && len(b) > 0 {
				row["cross_module"] = a[len(a)-1] != b[len(b)-1]
			}
			analysis.add("coupling/file-pair", row)
			if live && analysis.classEdges != nil && !fileEdges[pair] && !fileEdges[edge{right, left}] {
				complete := mappingComplete && mappedFiles[left] && mappedFiles[right]
				implicit := mergeRecords(row, record{"mapping_complete": complete})
				if !complete {
					implicit["status"] = "measured_subset"
				}
				analysis.add("implicit-coupling/file-pair", implicit)
			}
		}
	}
}

func todayUTC() time.Time { return time.Now().UTC().Truncate(24 * time.Hour) }
