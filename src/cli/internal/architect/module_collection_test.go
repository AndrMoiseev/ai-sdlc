package architect

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/modules"
)

const shopDeclaration = `basePackage: shop
modules:
  sales:
    compositionRoot: wiring
    modules:
      orders:
        modules:
          internal.rules: {flavor: domainModel}
      invoices: {}
  shared: {kind: shared}
  empty: {}
`

func TestCollectRequiresProjectDeclaration(t *testing.T) {
	// Only the real collection entry point verifies the root path, that failure
	// precedes the build/import and that the same audit can be retried after repair.
	root, err := resolve(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	realHome, err := filepath.EvalSymlinks(home)
	if err != nil {
		t.Fatal(err)
	}
	paths, err := resolveAuditPaths(root, "2026-11-29T12-00-00Z")
	if err != nil {
		t.Fatal(err)
	}
	output := paths.AuditDir
	if !within(output, realHome) || within(output, root) || !within(paths.Report, root) {
		t.Fatalf("incorrect audit paths for HOME=%q (resolved to %q): %+v", home, realHome, paths)
	}
	if _, err := auditDirectory(root, filepath.Dir(paths.Report)); err == nil {
		t.Fatal("accepted intermediate audit output in the project")
	}
	if _, err := auditDirectory(filepath.Join(root, "other"), output); err == nil {
		t.Fatal("accepted an audit for a different checkout")
	}
	config := filepath.Join(output, "collection-input.json")
	if err := saveJSONTo(config, record{"modules": record{}}); err != nil {
		t.Fatal(err)
	}
	for _, flags := range [][]string{nil, {"focused"}, {"focused", "fresh"}} {
		args := options{"config": {config}, "output": {output}}
		for _, flag := range flags {
			args[flag] = nil
		}
		err := collectCommand(root, args, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "Создайте файл modules.yaml") || collectionStarted(output) {
			t.Fatalf("missing declaration, flags %v: %v", flags, err)
		}
	}
	args := options{"config": {config}, "output": {output}, "focused": nil}
	path := filepath.Join(root, "modules.yaml")
	if err := os.WriteFile(path, []byte("basePackage: shop\nmodules: [sales]"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := collectCommand(root, args, io.Discard); err == nil || !strings.Contains(err.Error(), "/modules") || collectionStarted(output) {
		t.Fatalf("invalid declaration: %v", err)
	}
	const projectDeclaration = shopDeclaration + "team: commerce\n"
	if err := os.WriteFile(path, []byte(projectDeclaration), 0600); err != nil {
		t.Fatal(err)
	}
	if err := collectCommand(root, args, io.Discard); err == nil || !strings.Contains(err.Error(), "modules") {
		t.Fatalf("audit configuration accepted a second module declaration: %v", err)
	}
	if err := saveJSONTo(config, record{}); err != nil {
		t.Fatal(err)
	}
	var summary strings.Builder
	if err := collectCommand(root, args, &summary); err != nil {
		t.Fatal(err)
	}
	var result struct{ Warnings []struct{ RuleID string } }
	if err := json.Unmarshal([]byte(summary.String()), &result); err != nil || len(result.Warnings) != 1 || result.Warnings[0].RuleID != "UNKNOWN_FIELD" {
		t.Fatalf("missing declaration warning: %s (%v)", summary.String(), err)
	}
	if exists(filepath.Join(root, "memory")) {
		t.Fatal("collection wrote audit materials to the checkout")
	}
	manifest, err := readObject(filepath.Join(output, "collection.json"))
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := os.ReadFile(filepath.Join(output, str(object(manifest["parameters"])["module_declaration"])))
	if err != nil || string(snapshot) != projectDeclaration {
		t.Fatalf("collection declaration differs from project input: %v", err)
	}
	// Only the real checkout can expose a project-relative link that actually
	// reads a private file via a symlink. A failed check must leave no report.
	if err := os.Symlink(config, filepath.Join(root, "notes")); err != nil {
		t.Fatal(err)
	}
	draft := filepath.Join(output, "report-draft.md")
	if err := os.WriteFile(draft, []byte("[notes](../../../../notes)"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := publishReport(paths); err == nil || !strings.Contains(err.Error(), "shared project file") || exists(filepath.Join(root, "memory")) {
		t.Fatal("published a private link or created the report directory before validation")
	}
	if err := os.WriteFile(draft, []byte("# Modules\n\n[tree](#modules)"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := publishReport(paths); err != nil {
		t.Fatal(err)
	}
	if err := publishReport(paths); err == nil {
		t.Fatal("overwrote the project report")
	}
}

func shopSources(t *testing.T) (*modules.Declaration, map[string]record) {
	t.Helper()
	declaration, err := modules.Kotlin.ParseDeclaration([]byte(shopDeclaration))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]record{}
	for file, pkg := range map[string]string{
		"Rule.kt": "shop.sales.orders.internal.rules.impl", "Order.kt": "shop.sales.orders.internal.other",
		"Invoice.kt": "shop.sales.invoices", "Wire.kt": "shop.sales.wiring",
		"Shared.kt": "shop.shared", "Main.kt": "shop", "Legacy.kt": "shop.salesforce",
	} {
		files[file] = record{"package": pkg, "language": ".kt"}
	}
	return declaration, files
}

func requireFields(t *testing.T, row, want record) {
	t.Helper()
	for field, value := range want {
		if actual, ok := row[field]; !ok || !reflect.DeepEqual(actual, value) {
			t.Fatalf("%s: got %v, want %v in %v", field, actual, value, row)
		}
	}
}

func TestCollectedMeasurementsAtEveryDeclaredDepth(t *testing.T) {
	declaration, files := shopSources(t)
	policy, err := loadPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string]string{}
	for file, row := range files {
		classes[str(row["package"])+"."+strings.TrimSuffix(file, ".kt")] = file
	}
	raw := map[string]string{
		"dependencies": "from,to\n" + strings.Join([]string{
			"shop.sales.orders.internal.rules.impl.Rule,shop.sales.invoices.Invoice",
			"shop.sales.invoices.Invoice,shop.sales.orders.internal.rules.impl.Rule",
			"shop.sales.orders.internal.other.Order,shop.sales.orders.internal.rules.impl.Rule",
			"shop.sales.orders.internal.rules.impl.Rule,shop.shared.Shared",
			"shop.shared.Shared,shop.sales.wiring.Wire",
			"shop.Main,shop.sales.orders.internal.rules.impl.Rule",
		}, "\n"),
		"history": "\x00abc\x002026-11-28\x00\nM\x00Rule.kt\x00M\x00Invoice.kt\x00\x00def\x002026-11-29\x00\nM\x00Order.kt\x00M\x00Shared.kt\x00",
	}
	artifacts := record{"dependencies": record{"status": "complete", "format": "class-csv"}, "history": record{"status": "complete", "format": "git-log"}}
	analysis, err := prepareMeasurements(record{"package_prefixes": []string{"shop"}}, declaration, files, classes, nil, raw, artifacts, policy, nil)
	if err != nil {
		t.Fatal(err)
	}
	row := func(metric string, key record) record {
		t.Helper()
		for _, entry := range analysis.rows[metric] {
			if reflect.DeepEqual(pick(entry, keys(key)), key) {
				return entry
			}
		}
		t.Fatalf("missing %s %v in %v", metric, key, analysis.rows[metric])
		return nil
	}
	rule := "sales.orders.internal.rules"
	requireFields(t, row("source-files/file", record{"file": "Rule.kt"}), record{"module_path": []string{"sales", "sales.orders", rule}})
	requireFields(t, row("source-files/file", record{"file": "Legacy.kt"}), record{"module_path": []string(nil)})
	requireFields(t, row("coupling/module-pair", record{"depth": 1, "left": "sales", "right": "shared"}),
		record{"left_frequency": 2, "right_frequency": 1, "shared": 1, "value": 66})
	requireFields(t, row("coupling/module-pair", record{"depth": 2, "left": "sales.invoices", "right": "sales.orders"}),
		record{"left_frequency": 1, "right_frequency": 2, "shared": 1})
	requireFields(t, row("coupling/module-pair", record{"depth": 3, "left": "sales.invoices", "right": rule}),
		record{"left_frequency": 1, "right_frequency": 1, "shared": 1, "value": 100})
	requireFields(t, row("cohesion/module", record{"module": "sales"}), record{"internal": 3, "boundary": 3})
	requireFields(t, row("cohesion/module", record{"module": "sales.orders"}), record{"internal": 1, "boundary": 4})
	requireFields(t, row("cohesion/module", record{"module": rule}), record{"internal": 0, "boundary": 5})
	requireFields(t, row("cohesion/module", record{"module": "empty"}), record{"status": "not_applicable"})
	for _, cycle := range []struct {
		depth   int
		members []string
		files   []string
	}{
		{1, []string{"sales", "shared"}, []string{"Invoice.kt", "Order.kt", "Rule.kt", "Shared.kt", "Wire.kt"}},
		{2, []string{"sales.invoices", "sales.orders"}, []string{"Invoice.kt", "Order.kt", "Rule.kt"}},
		{3, []string{"sales.invoices", rule}, []string{"Invoice.kt", "Rule.kt"}},
	} {
		key := record{"depth": cycle.depth, "members": cycle.members}
		ref := reference("cyclic-components/module", row("cyclic-components/module", key))
		requireFields(t, ref, record{"key": key})
		signal := ""
		for _, candidate := range analysis.selections["signals"] {
			refs := candidate["references"].([]record)
			if len(refs) == 1 && reflect.DeepEqual(refs[0], ref) {
				signal = str(candidate["signal"])
			}
		}
		var scope []string
		for _, group := range analysis.selections["candidate-groups"] {
			for _, seed := range group["signals"].([]record) {
				if object(seed["key"])["signal"] == signal {
					scope = stringsOf(object(group["scope"])["files"])
				}
			}
		}
		if !slices.Equal(scope, cycle.files) {
			t.Fatalf("cycle at depth %d: files %v, want %v", cycle.depth, scope, cycle.files)
		}
	}
	requireFields(t, row("fan-out/module", record{"depth": 1, "node": "empty"}), record{"value": 0})
	requireFields(t, row("dependencies/module", record{"depth": 3, "from": "sales.orders", "to": rule}), record{"value": 1})
}

func TestSubtreeArchitectureIndicators(t *testing.T) {
	declaration, files := shopSources(t)
	policy, err := loadPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	history := record{"format": "git-history", "since": "2000-01-01", "until": todayUTC().Format("2006-01-02")}
	artifacts := record{"history": history}
	pair := func(a, b string, shared int) record {
		return record{"left": a, "right": b, "average_frequency": 7, "shared": shared, "value": shared * 100 / 7, "live_production": true}
	}
	analysis := &measurementAnalysis{classEdges: edgeWeights{{"r", "i"}: 1, {"i", "r"}: 1, {"m", "r"}: 1, {"r", "s"}: 1, {"r2", "s"}: 1},
		rows: map[string][]record{"coupling/file-pair": {pair("Rule.kt", "Invoice.kt", 7), pair("Rule.kt", "Shared.kt", 6), pair("Order.kt", "Shared.kt", 1)}}}
	mappings := map[string]string{"m": "Main.kt", "r": "Rule.kt", "r2": "Rule.kt", "i": "Invoice.kt", "s": "Shared.kt"}
	result, err := architectureIndicators(nil, declaration, files, mappings, artifacts, policy, analysis)
	if err != nil {
		t.Fatal(err)
	}
	requireFields(t, object(result["project"]), record{"internal_edges": 4, "cyclic_files": 2, "internal_pairs": 2})
	modules := object(result["modules"])
	requireFields(t, object(modules["sales"]), record{"internal_edges": 2, "incoming_edges": 1, "outgoing_edges": 1, "internal_pairs": 1, "boundary_pairs": 1})
	requireFields(t, object(modules["sales.orders.internal.rules"]), record{"internal_edges": 0, "incoming_edges": 2, "outgoing_edges": 2, "boundary_pairs": 2, "cyclic_files": 1})
	requireFields(t, object(modules["empty"]), record{"internal_edges": 0, "boundary_pairs": 0})
	rendered, err := renderStatus(result, keys(modules))
	if err != nil || !strings.Contains(rendered, "| sales | 2 | 1 | 1 | 2 |") {
		t.Fatalf("rendered status: %s %v", rendered, err)
	}
	delete(mappings, "r")
	if _, err := architectureIndicators(nil, declaration, files, mappings, artifacts, policy, analysis); err == nil {
		t.Fatal("Unmapped dependency endpoint")
	}
}
