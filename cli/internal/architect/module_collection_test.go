package architect

import (
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/modules"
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
	output := filepath.Join(root, "memory", "tech-debt", "audits", "2026-11-29T12-00-00Z")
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
	if err := os.WriteFile(path, []byte(shopDeclaration), 0600); err != nil {
		t.Fatal(err)
	}
	if err := collectCommand(root, args, io.Discard); err == nil || !strings.Contains(err.Error(), "modules") {
		t.Fatalf("audit configuration accepted a second module declaration: %v", err)
	}
	if err := saveJSONTo(config, record{}); err != nil {
		t.Fatal(err)
	}
	if err := collectCommand(root, args, io.Discard); err != nil {
		t.Fatal(err)
	}
	manifest, err := readObject(filepath.Join(output, "collection.json"))
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := os.ReadFile(filepath.Join(output, str(object(manifest["parameters"])["module_declaration"])))
	if err != nil || string(snapshot) != shopDeclaration {
		t.Fatalf("collection declaration differs from project input: %v", err)
	}
}

func shopSources(t *testing.T) (*modules.Declaration, map[string]record) {
	t.Helper()
	declaration, err := modules.ParseDeclaration([]byte(shopDeclaration))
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
		"history": "--abc--2026-11-28--test\n2\t0\tRule.kt\n1\t0\tInvoice.kt\n--def--2026-11-29--test\n1\t0\tOrder.kt\n1\t0\tShared.kt\n",
	}
	artifacts := record{"dependencies": record{"status": "complete", "format": "class-csv"}, "history": record{"status": "complete"}}
	analysis, err := prepareMeasurements(record{"package_prefixes": []string{"shop"}}, declaration, files, classes, nil, raw, artifacts, policy, nil, ".")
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
	requireFields(t, row("activity/module", record{"module": "sales"}), record{"value": 2})
	requireFields(t, row("added-lines/module", record{"module": "sales"}), record{"value": 4})
	requireFields(t, row("activity/module", record{"module": rule}), record{"value": 1})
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
			for _, seed := range group["seed_signals"].([]record) {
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

func TestSubtreeQualityAndRepositoryStatistics(t *testing.T) {
	declaration, files := shopSources(t)
	policy, err := loadPolicy("")
	if err != nil {
		t.Fatal(err)
	}
	parameters := object(object(policy["measurements"])["quality_indicators"])
	parameters["clone_tokens"], parameters["history_minimum_shared"], parameters["history_minimum_average"] = 2, 1, 1
	tokens := map[string]string{"Rule.kt": "abcd", "Invoice.kt": "ab", "Order.kt": "o", "Wire.kt": "w", "Shared.kt": "cd", "Main.kt": "m", "Legacy.kt": "l"}
	var sizes []record
	for file, sequence := range tokens {
		var values []any
		for index, token := range sequence {
			values = append(values, record{"type": "identifier", "text": string(token), "start": index})
		}
		files[file]["tokens"] = values
		sizes = append(sizes, record{"Location": file, "Lines": 1, "Code": 1, "Comment": 0, "Blank": 0})
	}
	asOf, _ := isotime("2026-11-29")
	commits := []record{
		{"date": "2026-11-28", "changes": record{"Rule.kt": record{}, "Invoice.kt": record{}}},
		{"date": "2026-11-29", "changes": record{"Order.kt": record{}, "Shared.kt": record{}}},
	}
	edges := edgeWeights{{"Rule.kt", "Invoice.kt"}: 1, {"Main.kt", "Rule.kt"}: 1, {"Rule.kt", "Shared.kt"}: 1}
	project, results, err := qualityIndicators(files, edges, declaration, nil, map[sourceLine]bool{{"Rule.kt", 1}: true, {"Invoice.kt", 1}: false}, commits, parameters, asOf)
	if err != nil {
		t.Fatal(err)
	}
	requireFields(t, project, record{"files": 7})
	sales := object(results["sales"])
	requireFields(t, sales, record{"files": 4, "tokens": 8})
	requireFields(t, object(sales["duplication"]), record{"tokens": 4})
	requireFields(t, object(sales["history"]), record{"observations": 2, "coupled_files": 2})
	requireFields(t, object(object(sales["coverage"])["line"]), record{"numerator": 1, "denominator": 2})
	requireFields(t, object(sales["boundary"]), record{"incoming_edges": 1, "outgoing_edges": 1, "cross_module_coupled_tokens": 1, "cross_module_duplicate_tokens": 2})
	rule := object(results["sales.orders.internal.rules"])
	requireFields(t, object(rule["duplication"]), record{"tokens": 0})
	requireFields(t, object(rule["boundary"]), record{"cross_module_coupled_tokens": 4, "cross_module_duplicate_tokens": 4})
	requireFields(t, object(results["sales.wiring"]), record{"files": 1})
	requireFields(t, object(results["empty"]), record{"files": 0, "Q": nil})
	scc, err := encodeJSON([]record{{"Name": "Kotlin", "Files": sizes}}, false)
	if err != nil {
		t.Fatal(err)
	}
	full, stats, _, err := projectStatistics(string(scc), nil, declaration, files, ".", ".")
	if err != nil {
		t.Fatal(err)
	}
	requireFields(t, object(full["total"]), record{"Files": 7})
	for name, count := range map[string]int{"sales": 4, "sales.orders": 2, "sales.orders.internal.rules": 1, "sales.wiring": 1, "empty": 0} {
		requireFields(t, object(object(stats[name])["total"]), record{"Files": count, "Code": count})
	}
}
