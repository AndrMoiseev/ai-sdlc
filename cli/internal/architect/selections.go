package architect

import (
	"fmt"
	"sort"
	"strings"
)

func supportedPair(row, policy record) bool {
	thresholds := object(object(policy["signals"])["coupling"])
	return numeric(row["average_frequency"]) >= numeric(thresholds["minimum_average_frequency"]) &&
		numeric(row["shared"]) >= numeric(thresholds["minimum_shared_commits"]) &&
		numeric(row["value"]) >= numeric(thresholds["minimum_degree"])
}

type candidateGroup struct {
	identity string
	scope    record
	attached []record
	families record
	context  []record
	score    int
	result   record
}

type selectionIndex struct {
	packages           map[string][]string
	classes            map[string]string
	filePackages       map[string]string
	owners             map[string][]string
	byDepth            map[int]map[string][]string
	cohesion, affinity map[string]record
	groups             map[string]*candidateGroup
}

func indexSelections(analysis *measurementAnalysis) *selectionIndex {
	index := &selectionIndex{
		packages: map[string][]string{}, classes: map[string]string{}, filePackages: map[string]string{},
		owners: map[string][]string{}, byDepth: map[int]map[string][]string{},
		cohesion: map[string]record{}, affinity: map[string]record{}, groups: map[string]*candidateGroup{},
	}
	for _, row := range analysis.rows["source-files/file"] {
		file, pkg := str(row["file"]), str(row["package"])
		index.filePackages[file] = pkg
		index.packages[pkg] = append(index.packages[pkg], file)
		index.owners[pkg] = stringsOf(row["module_path"])
	}
	for _, row := range analysis.rows["class-files/class"] {
		index.classes[str(row["class"])] = str(row["file"])
	}
	for _, row := range analysis.rows["cohesion/module"] {
		index.cohesion[str(row["module"])] = reference("cohesion/module", row)
	}
	for _, row := range analysis.rows["external-affinity/package"] {
		index.affinity[str(row["package"])] = reference("external-affinity/package", row)
	}
	return index
}

// Project each package only once at a given depth. A parent can own files
// directly while its child is an independent node at the same depth.
func (index *selectionIndex) projection(depth int) map[string][]string {
	if index.byDepth[depth] == nil {
		projected := map[string][]string{}
		for pkg, path := range index.owners {
			if owner := moduleAtDepth(path, depth); owner != "" {
				projected[owner] = append(projected[owner], pkg)
			}
		}
		index.byDepth[depth] = projected
	}
	return index.byDepth[depth]
}

// Group a boundary by owners and a possible extraction by its participating
// packages. Repeated signals must not expand and serialize entire subtrees.
func (index *selectionIndex) group(level string, members []string, depth int, ref record) *candidateGroup {
	pkgs, mods, unowned, files := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	var unresolved []string
	for _, member := range members {
		switch level {
		case "module", "module-pair":
			mods[member] = true
		case "package":
			pkgs[member] = true
		case "class", "file-pair":
			file := member
			if level == "class" {
				file = index.classes[member]
			}
			if pkg, known := index.filePackages[file]; known {
				pkgs[pkg] = true
			} else {
				unresolved = append(unresolved, member)
			}
			if file != "" {
				files[file] = true
			}
		}
	}
	for _, pkg := range keys(pkgs) {
		path, known := index.owners[pkg]
		switch {
		case !known:
			unresolved = append(unresolved, pkg)
		case len(path) == 0:
			unowned[pkg] = true
		default:
			mods[path[len(path)-1]] = true
			depth = max(depth, len(path))
		}
	}
	kind := "internal"
	names := keys(mods)
	switch {
	case len(unresolved) > 0:
		kind = "unknown"
	case len(unowned) > 0:
		kind = "uncovered"
	case len(mods) > 1:
		kind = "boundary"
		for _, name := range names {
			if len(index.projection(depth)[name]) == 0 {
				unresolved = append(unresolved, name)
				kind = "unknown"
			}
		}
	}
	var key string
	switch kind {
	case "unknown":
		key = keyText(ref)
	case "boundary":
		key = keyText(record{"modules": names, "depth": depth})
	default:
		key = keyText(record{"packages": keys(pkgs)})
	}
	if group := index.groups[key]; group != nil {
		return group
	}
	if kind == "boundary" {
		for _, name := range names {
			for _, pkg := range index.projection(depth)[name] {
				pkgs[pkg] = true
			}
		}
	}
	group := &candidateGroup{families: record{}, context: []record{}}
	for _, name := range names {
		if ref := index.cohesion[name]; ref != nil {
			group.context = append(group.context, ref)
		}
	}
	for _, pkg := range keys(pkgs) {
		for _, file := range index.packages[pkg] {
			files[file] = true
		}
		if ref := index.affinity[pkg]; ref != nil {
			group.context = append(group.context, ref)
		}
	}
	group.scope = record{"kind": kind, "modules": names, "packages": keys(pkgs), "files": keys(files), "uncovered_packages": keys(unowned)}
	if kind == "boundary" {
		group.scope["depth"] = depth
	}
	if len(unresolved) > 0 {
		group.scope["unresolved_objects"] = unresolved
		group.scope["measurement_objects"] = []record{ref}
	}
	index.groups[key] = group
	return group
}

func prepareSelections(analysis *measurementAnalysis, artifacts, policy record) map[string][]record {
	index := indexSelections(analysis)
	signals := []record{}
	minimum := integer(object(object(policy["signals"])["cycle"])["minimum_members"])
	for _, identifier := range []string{"dependencies/package", "dependencies/module", "cyclic-components/class", "cyclic-components/package", "cyclic-components/module", "coupling/file-pair", "implicit-coupling/file-pair", "coupling/module-pair"} {
		if analysis.outcomes[identifier]["status"] != "complete" {
			continue
		}
		metric, level, _ := strings.Cut(identifier, "/")
		for _, row := range analysis.rows[identifier] {
			members := stringsOf(row["members"])
			family, condition := "dependency_structure", "direct dependency"
			switch metric {
			case "dependencies":
				members = []string{str(row["from"]), str(row["to"])}
			case "cyclic-components":
				if len(members) < minimum {
					continue
				}
				condition = "dependency cycle"
			default:
				if !supportedPair(row, policy) {
					continue
				}
				family, condition = "change_patterns", "supported co-change"
				members = []string{str(row["left"]), str(row["right"])}
			}
			ref := reference(identifier, row)
			group := index.group(level, members, integer(row["depth"]), ref)
			suitability := "usable"
			for _, name := range catalog[identifier].inputs {
				if meta := object(artifacts[name]); meta != nil && (meta["status"] != "complete" || !truthy(meta["tool"]) || !truthy(meta["command"])) {
					suitability = "limited"
				}
			}
			if row["status"] == "measured_subset" || group.scope["unresolved_objects"] != nil {
				suitability = "limited"
			}
			identity := fmt.Sprintf("signal-%04d", len(signals)+1)
			signal := record{"signal": identity, "family": family, "condition": condition, "references": []record{ref}, "suitability": suitability}
			signals = append(signals, signal)
			group.attached = append(group.attached, signal)
		}
	}
	investigation := object(policy["investigation"])
	candidates, ordered := []record{}, []*candidateGroup{}
	for i, key := range keys(index.groups) {
		group := index.groups[key]
		group.identity = fmt.Sprintf("group-%04d", i+1)
		group.evaluate(index.filePackages, object(investigation["family_points"]))
		ordered = append(ordered, group)
		candidates = append(candidates, group.result)
	}
	return map[string][]record{"signals": signals, "candidate-groups": candidates,
		"investigation-queue": investigationQueue(ordered, integer(investigation["candidate_group_limit"]))}
}

func (group *candidateGroup) evaluate(filePackages map[string]string, points record) {
	refs := []record{}
	limited := []string{}
	for _, signal := range group.attached {
		identity, name := str(signal["signal"]), str(signal["family"])
		ref := selectionReference("signals", "signal", identity)
		refs = append(refs, ref)
		family := object(group.families[name])
		if family == nil {
			family = record{"points": 0, "signals": []record{}}
			group.families[name] = family
		}
		family["points"] = max(integer(family["points"]), integer(points[str(signal["suitability"])]))
		family["signals"] = append(family["signals"].([]record), ref)
		if signal["suitability"] != "usable" {
			limited = append(limited, identity)
		}
	}
	for _, family := range group.families {
		group.score += integer(object(family)["points"])
	}
	paths := stringsOf(group.scope["files"])
	missing := []string{}
	for _, path := range paths {
		if _, found := filePackages[path]; !found {
			missing = append(missing, path)
		}
	}
	limitations := []record{}
	if len(missing) > 0 {
		limitations = append(limitations, record{"reason": "Files are absent from the current source inventory", "files": missing})
	}
	if group.scope["unresolved_objects"] != nil {
		limitations = append(limitations, record{"reason": "Source mapping is incomplete; keep original measurement objects"})
	}
	if len(limited) > 0 {
		limitations = append(limitations, record{"reason": "Limited measurement evidence", "signals": limited})
	}
	group.result = record{"group": group.identity, "scope": group.scope,
		"signals": refs, "evidence_families": group.families, "investigation_score": group.score,
		"source_available": len(paths) > 0 && len(missing) == 0 && group.scope["unresolved_objects"] == nil, "limitations": limitations, "context": group.context}
}

func investigationQueue(groups []*candidateGroup, limit int) []record {
	queue := []record{}
	ordered := append([]*candidateGroup{}, groups...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].score > ordered[j].score })
	// Give each available kind of boundary question a first look before
	// spending the remaining budget on repeated examples of the same kind.
	seen := map[string]bool{}
	first, rest := []*candidateGroup{}, []*candidateGroup{}
	for _, group := range ordered {
		kind := str(group.scope["kind"])
		if !seen[kind] {
			first = append(first, group)
			seen[kind] = true
		} else {
			rest = append(rest, group)
		}
	}
	ordered = append(first, rest...)
	for index, group := range ordered {
		selected := index < limit
		reason := "Investigation budget reached"
		if selected {
			reason = "Selected for boundary analysis"
		}
		queue = append(queue, record{"candidate_group": selectionReference("candidate-groups", "group", group.identity),
			"position": index + 1, "investigation_score": group.score, "selected": selected, "reason": reason,
			"evidence_families": group.families})
	}
	return queue
}
