package architect

import (
	"reflect"
	"slices"
	"testing"
)

func TestInvestigationIncludesBoundariesAndExtractions(t *testing.T) {
	policy, err := loadPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	object(policy["investigation"])["candidate_group_limit"] = 3
	source := func(file, pkg, module string) record {
		var path []string
		if module != "" {
			path = []string{module}
		}
		return record{"file": file, "package": pkg, "module_path": path}
	}
	pair := func(left, right string) record {
		return record{"left": left, "right": right, "average_frequency": 8, "shared": 6, "value": 75}
	}
	analysis := measurementAnalysis{rows: map[string][]record{
		"source-files/file":           {source("a", "a", "A"), source("b", "b", "B"), source("c", "b", "B"), source("d", "d", ""), source("e", "e", "E")},
		"dependencies/package":        {{"from": "a", "to": "b"}, {"from": "d", "to": "a"}, {"from": "a", "to": "e"}},
		"cohesion/module":             {{"module": "B"}},
		"external-affinity/package":   {{"package": "b"}},
		"coupling/file-pair":          {pair("b", "c"), pair("a", "e")},
		"implicit-coupling/file-pair": {pair("b", "c")},
		"coupling/module-pair":        {mergeRecords(pair("A", "B"), record{"depth": 1})},
	}, outcomes: map[string]record{}}
	for name := range analysis.rows {
		analysis.outcomes[name] = record{"status": "complete"}
	}
	selected := prepareSelections(&analysis, nil, policy)
	groups := selected["candidate-groups"]
	if len(groups) != 4 {
		t.Fatalf("unexpected groups: %v", groups)
	}
	kinds := map[string]string{}
	for _, group := range groups {
		scope := object(group["scope"])
		kind := str(scope["kind"])
		kinds[str(group["group"])] = kind
		switch kind {
		case "boundary":
			if len(object(group["evidence_families"])) != 2 {
				t.Fatalf("module evidence: %v", group)
			}
			if slices.Equal(stringsOf(scope["modules"]), []string{"A", "B"}) && len(group["context"].([]record)) != 2 {
				t.Fatal("missing cohesion and external affinity")
			}
		case "internal":
			if !slices.Equal(stringsOf(scope["files"]), []string{"b", "c"}) || len(object(group["evidence_families"])) != 1 {
				t.Fatalf("same-package pair: %v", group)
			}
		case "uncovered":
			requireFields(t, scope, record{"uncovered_packages": []string{"d"}})
		default:
			t.Fatalf("unexpected scope: %v", scope)
		}
	}
	seen := map[string]bool{}
	for _, row := range selected["investigation-queue"] {
		if row["selected"] == true {
			id := str(object(object(row["candidate_group"])["key"])["group"])
			seen[kinds[id]] = true
		}
	}
	if !reflect.DeepEqual(keys(seen), []string{"boundary", "internal", "uncovered"}) {
		t.Fatalf("missed boundary questions: %v", seen)
	}
}

func TestCollectionUsesTwoSources(t *testing.T) {
	if !slices.Equal(keys(artifactFormats), []string{"dependencies", "history"}) {
		t.Fatal(artifactFormats)
	}
	config := record{"source_roots": []any{"src"}, "package_prefixes": []any{"shop"}, "class_directories": []any{"build/classes"}, "scope": record{"gradle_projects": []any{":"}}}
	if err := validateConfiguration(config); err != nil {
		t.Fatal(err)
	}
	if err := validateCollectionScope(config); err != nil {
		t.Fatal(err)
	}
	for name, metric := range catalog {
		for _, input := range metric.inputs {
			if !slices.Contains([]string{"sources", "mapping", "dependencies", "history"}, input) {
				t.Fatalf("%s requires %s", name, input)
			}
		}
	}
}
