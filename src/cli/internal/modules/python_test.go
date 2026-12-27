package modules

import (
	"path"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func pythonProject(t *testing.T, yaml string, files ...string) (*Declaration, pythonInventory) {
	t.Helper()
	d, err := Python.ParseDeclaration([]byte(yaml))
	if err != nil {
		t.Fatal(err)
	}
	project := fstest.MapFS{}
	for _, file := range files {
		project[file] = &fstest.MapFile{}
	}
	index, err := d.pythonInventory(project)
	if err != nil {
		t.Fatal(err)
	}
	return d, index
}

func TestPythonDeclaration(t *testing.T) {
	for _, tc := range []struct{ yaml, rule string }{
		{"sourceRoot: /src", "INVALID_SOURCE_ROOT"},
		{"sourceRoot: ../lib", "INVALID_SOURCE_ROOT"},
		{"sourceRoot: [src, lib]", "EXPECTED_STRING"},
		{"basePackage: shop..app", "INVALID_PACKAGE_NAME"},
		{"modules: {one/two: {}}", "INVALID_PACKAGE_NAME"},
		{"modules: {orders: {sourceRoot: src}}", "INVALID_FIELD"},
		{"exclude: tests", "EXPECTED_LIST"},
		{"exclude: [/tests]", "INVALID_EXCLUDE"},
		{"exclude: ['../tests/**']", "INVALID_EXCLUDE"},
		{"exclude: ['a[']", "INVALID_EXCLUDE"},
		{"modules: {a: {exclude: []}}", "INVALID_FIELD"},
		{"modules: {a: {exports: [api], modules: {api.sub: {}}}}", "EXPORT_OVERLAPS_CHILD"},
		{"modules: {a: {exports: [wire.api], compositionRoot: wire}}", "EXPORT_OVERLAPS_CHILD"},
		{"modules: {a: {allowedDependencies: [b]}, b: {allowedDependencies: [a]}}", "CYCLIC_DEPENDENCY"},
		{"external: {bank: {kind: shared}, bank.api: {kind: service}}", "OVERLAPPING_MODULES"},
	} {
		_, issues := Python.parseDeclaration([]byte(tc.yaml))
		if len(issues) != 1 || issues[0].RuleID != tc.rule || issues[0].Location.Line != 1 {
			t.Errorf("%s: want %s, got %+v", tc.yaml, tc.rule, issues)
		}
	}
	for _, stack := range []Stack{Java, Kotlin, Go} {
		if _, err := stack.ParseDeclaration([]byte("sourceRoot: src\nexclude: []")); err == nil || !strings.Contains(err.Error(), "INVALID_FIELD") {
			t.Errorf("%s accepted Python scope: %v", stack, err)
		}
	}
}

func TestPythonScopeAndStartup(t *testing.T) {
	for _, layout := range []struct{ yaml, scope, prefix string }{
		{"basePackage: shop", "shop", "shop."},
		{"sourceRoot: src\nbasePackage: org.shop", "src/org/shop", "org.shop."},
		{"sourceRoot: src", "src", ""},
		{"", ".", ""},
	} {
		for _, assembly := range []string{"bootstrap.py", "bootstrap/main.py"} {
			files := []string{"__init__.py", "__main__.py", "cli.py", "config.py", assembly,
				"orders/__init__.py", "orders/api.py", "orders/service.py", "orders/wiring.py", "legacy/util.py"}
			for i, file := range files {
				files[i] = path.Join(layout.scope, file)
			}
			if layout.scope != "." {
				files = append(files, "outside.py")
			}
			d, index := pythonProject(t, layout.yaml+`
compositionRoot: bootstrap
modules:
  orders: {exports: [api], compositionRoot: wiring}
`, files...)
			diagram := d.Diagram()
			if diagram.Stack != Python || diagram.BasePackage != strings.TrimSuffix(layout.prefix, ".") ||
				diagram.Modules[0].Package != layout.prefix+"orders" || index.stats.Files != 10 {
				t.Fatalf("%s: %+v, %+v", layout.yaml, diagram, index.stats)
			}
			boot := strings.ReplaceAll(strings.TrimSuffix(assembly, ".py"), "/", ".")
			for _, tc := range []struct{ from, to, rule string }{
				{"__main__", "cli", ""}, {"cli", "config", ""},
				{"cli", boot, ""}, {"__main__", "orders.wiring", ""},
				{"cli", "orders.api", "STARTUP_TARGET"}, {"__main__", "legacy.util", "STARTUP_TARGET"},
				{"orders.service", "config", "STARTUP_INBOUND"}, {"legacy.util", "cli", "STARTUP_INBOUND"},
				{boot, "config", "STARTUP_INBOUND"}, {boot, "orders.service", ""},
				{"orders", "orders.wiring", "COMPOSITION_ROOT_ACCESS"},
			} {
				from, ok := index.targets[layout.prefix+tc.from]
				to, found := index.targets[layout.prefix+tc.to]
				issue := d.boundary(from, to)
				if !ok || !found || (issue == nil && tc.rule != "") || (issue != nil && issue.RuleID != tc.rule) {
					t.Errorf("%s, %s: %s -> %s, want %q, got %+v", layout.scope, assembly, tc.from, tc.to, tc.rule, issue)
				}
			}
		}
	}
}

func TestPythonFilesAndPackages(t *testing.T) {
	const yaml = `sourceRoot: src
basePackage: shop
modules:
  orders:
    exports: [".", api, contracts.products]
    implementationRoot: internal
    compositionRoot: wiring
    modules: {returns: {exports: []}}
  sales: {allowedDependencies: [orders]}
`
	d, index := pythonProject(t, yaml, "src/shop/orders/__init__.py", "src/shop/orders/api.py",
		"src/shop/orders/contracts/products/types.py", "src/shop/orders/contracts/categories.py",
		"src/shop/orders/internal/returns/api.py", "src/shop/orders/internal/wiring/setup.py", "src/shop/sales/use.py")
	if got := d.PackagePath("shop.orders.internal.returns.api"); !slices.Equal(got, []string{"orders", "orders.returns"}) {
		t.Fatal(got)
	}
	for _, tc := range []struct{ from, to, rule string }{
		{"sales.use", "orders", ""},
		{"sales.use", "orders.__init__", ""},
		{"sales.use", "orders.api", ""},
		{"sales.use", "orders.contracts.products.types", ""},
		{"sales.use", "orders.contracts.categories", "TARGET_NOT_EXPORTED"},
		{"sales.use", "orders.internal.returns.api", "MODULE_NOT_VISIBLE"},
		{"orders", "orders.contracts.categories", "EXPORT_TO_INTERNAL"},
		{"orders.api", "orders.internal.returns.api", "EXPORT_TO_INTERNAL"},
		{"orders.internal.wiring.setup", "orders.internal.returns.api", ""},
		{"orders.internal.wiring.setup", "sales.use", "MISSING_DEPENDENCY"},
	} {
		from, to := index.targets["shop."+tc.from], index.targets["shop."+tc.to]
		issue := d.boundary(from, to)
		if from.owner == nil || to.owner == nil || (issue == nil && tc.rule != "") || (issue != nil && issue.RuleID != tc.rule) {
			t.Errorf("%s -> %s: want %q, got %+v", tc.from, tc.to, tc.rule, issue)
		}
	}
	for _, tc := range []struct{ file, message string }{
		{"other/shop/foo.py", "src/shop"},
		{"src/shop/orders.py", "нужен пакет"},
		{"src/shop/orders/internal/wiring.py", "неоднозначный"},
	} {
		project := fstest.MapFS{tc.file: {}}
		if tc.message == "неоднозначный" {
			project["src/shop/orders/internal/wiring/__init__.py"] = &fstest.MapFile{}
		}
		if _, err := d.pythonInventory(project); err == nil || !strings.Contains(err.Error(), tc.message) {
			t.Errorf("%s: %v", tc.file, err)
		}
	}
}

func TestPythonInitializerAndExcludedAPI(t *testing.T) {
	for _, tc := range []struct {
		exports, grants     string
		reexport, root, api string
	}{
		{`["."]`, "[]", "EXPORT_TO_INTERNAL", "MISSING_DEPENDENCY", "TARGET_NOT_EXPORTED"},
		{`["."]`, "[catalog]", "EXPORT_TO_INTERNAL", "", "TARGET_NOT_EXPORTED"},
		{`[".", api]`, "[]", "", "MISSING_DEPENDENCY", "MISSING_DEPENDENCY"},
		{`[".", api]`, "[catalog]", "", "", ""},
		{"[api]", "[catalog]", "", "TARGET_NOT_EXPORTED", ""},
		{"[]", "[catalog]", "", "TARGET_NOT_EXPORTED", "TARGET_NOT_EXPORTED"},
	} {
		d, index := pythonProject(t, `exclude: [catalog/api.py]
modules:
  catalog: {exports: `+tc.exports+`}
  sales: {allowedDependencies: `+tc.grants+`}
`, "catalog/__init__.py", "catalog/api.py", "sales/order.py")
		issues, warnings, stats := d.checkPythonImports(index, [][]pythonImport{
			{{Line: 1, Target: "catalog.api", Members: []string{"Product"}}},
			{
				{Line: 2, Target: "catalog", Members: []string{"Product"}},
				{Line: 3, Target: "catalog.__init__"},
				{Line: 4, Target: "catalog", Members: []string{"api"}},
			},
		})
		if len(warnings) != 0 || stats != (pythonStatistics{Files: 2, ExcludedFiles: 1, Dependencies: 4}) {
			t.Fatalf("unexpected selection: %+v, %+v", stats, warnings)
		}
		got := make([]string, 4)
		for _, issue := range issues {
			got[issue.Location.Line-1] = issue.RuleID
		}
		if !slices.Equal(got, []string{tc.reexport, tc.root, tc.root, tc.api}) {
			t.Errorf("exports %s, grants %s: %+v", tc.exports, tc.grants, issues)
		}
	}
}

func TestPythonUnknownImportOnlyWarns(t *testing.T) {
	d, index := pythonProject(t, "modules: {a: {}, b: {allowedDependencies: [a]}}", "a/load.py", "b/api.py")
	issues, warnings, stats := d.checkPythonImports(index, [][]pythonImport{
		{{Line: 8, Column: 5, Dynamic: true, Evidence: "__import__(name)"}},
		{{Line: 9, Target: "a.load"}},
	})
	if len(issues) != 0 || stats.Dependencies != 1 || len(warnings) != 1 ||
		warnings[0].RuleID != "DYNAMIC_IMPORT" || warnings[0].Location.File != "a/load.py" ||
		warnings[0].Location.Line != 8 || warnings[0].Location.Column != 5 {
		t.Fatalf("unexpected dynamic edge: %+v, %+v, %+v", stats, issues, warnings)
	}
}

func TestPythonExcludedTargetsAndExternals(t *testing.T) {
	d, index := pythonProject(t, `sourceRoot: src
basePackage: shop
exclude: ["**/tests/**", "**/conftest.py", "shop/payments/generated/**", "shop/sales/test_order.py"]
modules:
  payments: {kind: service, exports: [api], allowedDependencies: [bank]}
  sales: {allowedDependencies: [payments]}
external:
  bank_sdk: {kind: service, alias: bank, exports: [api]}
  sqlite3: {kind: service}
  decimal: {kind: shared}
`, "src/shop/sales/conftest.py", "src/shop/sales/tests/fakes.py", "src/shop/sales/test_order.py",
		"src/shop/sales/test_drive.py", "src/shop/payments/generated/client.py", "src/shop/payments/adapter.py",
		"src/shop/payments/api.py", "src/shop/sales/readme.txt", "src/outside.py")
	if index.stats != (pythonStatistics{Files: 3, ExcludedFiles: 4}) || index.sources[2].File != "src/shop/sales/test_drive.py" {
		t.Fatalf("unexpected file selection: %+v", index)
	}
	for _, tc := range []struct{ from, target, member, rule string }{
		{"payments.adapter", "shop.payments.generated", "client", ""},
		{"payments.api", "shop.payments.generated.client", "", "EXPORT_TO_INTERNAL"},
		{"sales.test_drive", "shop.payments.generated", "client", "TARGET_NOT_EXPORTED"},
		{"sales.test_drive", "shop.sales.tests", "fakes", ""},
		{"payments.adapter", "bank_sdk", "api", ""},
		{"payments.adapter", "bank_sdk.api", "Client", ""},
		{"payments.adapter", "bank_sdk.internal", "", "TARGET_NOT_EXPORTED"},
		{"sales.test_drive", "bank_sdk.api", "Client", "MISSING_DEPENDENCY"},
		{"sales.test_drive", "sqlite3", "", "MISSING_DEPENDENCY"},
		{"sales.test_drive", "decimal", "Decimal", ""},
	} {
		fact := pythonImport{Target: tc.target}
		if tc.member != "" {
			fact.Members = []string{tc.member}
		}
		targets := d.pythonTargets(index, fact)
		if len(targets) != 1 {
			t.Fatalf("%s: unexpected targets %+v", tc.target, targets)
		}
		from := index.targets["shop."+tc.from]
		issue := d.boundary(from, targets[0])
		if (issue == nil && tc.rule != "") || (issue != nil && issue.RuleID != tc.rule) {
			t.Errorf("%s -> %s: want %q, got %+v", tc.from, tc.target, tc.rule, issue)
		}
	}
	if targets := d.pythonTargets(index, pythonImport{Target: "bank_sdk_extra"}); len(targets) != 0 {
		t.Fatal(targets)
	}
}

func TestPythonGlobSegments(t *testing.T) {
	for _, tc := range []struct {
		pattern, name string
		match         bool
	}{
		{"**/conftest.py", "conftest.py", true},
		{"**/tests/**", "tests/test.py", true},
		{"**/tests/**", "shop/tests/unit/test.py", true},
		{"shop/*/test_?.py", "shop/a/b/test_c.py", false},
		{"shop/**/test_[abc].py", "shop/a/b/test_c.py", true},
		{"shop/tests/**", "shop/other/tests/test.py", false},
		{"**/test/**", "shop/tests/case.py", false},
	} {
		if matchExclude(tc.pattern, tc.name) != tc.match {
			t.Errorf("%s vs %s", tc.pattern, tc.name)
		}
	}
}
