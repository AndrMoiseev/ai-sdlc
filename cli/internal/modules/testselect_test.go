package modules

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func selectFixture(t *testing.T) *Declaration {
	t.Helper()
	d, issues := parseDeclaration([]byte(shop))
	if len(issues) != 0 {
		t.Fatal(issues)
	}
	return d
}

func selectTests(t *testing.T, named, paths []string, dependents bool) TestSelection {
	t.Helper()
	hasTests := func(pkg string) bool {
		return !strings.Contains(pkg, "empty") && !strings.Contains(pkg, "identifiers")
	}
	selection, unknown := selectFixture(t).SelectTests("test", named, paths, dependents, hasTests)
	if len(unknown) != 0 {
		t.Fatalf("unknown modules: %s", unknown)
	}
	return selection
}

func TestSelectTestsDependentsAreTransitive(t *testing.T) {
	// sales depends on catalog; orders inherits the permission of sales.
	selection := selectTests(t, []string{"catalog"}, nil, true)
	if !slices.Equal(selection.Changed, []string{"catalog"}) {
		t.Fatalf("changed: %s", selection.Changed)
	}
	if !slices.Equal(selection.Dependents, []string{"sales"}) {
		t.Fatalf("dependents: %s", selection.Dependents)
	}
}

func TestSelectTestsSharedModuleAffectsEveryone(t *testing.T) {
	// Access to the exported API of a shared module is automatic for every
	// non-shared module. common also declares the permission explicitly.
	selection := selectTests(t, []string{"identifiers"}, nil, true)
	if !slices.Equal(selection.Dependents, []string{"bootstrap", "catalog", "common", "empty", "sales"}) {
		t.Fatalf("dependents: %s", selection.Dependents)
	}
}

func TestSelectTestsNestedModuleSelectsItsTopLevel(t *testing.T) {
	selection := selectTests(t, []string{"sales.orders.internal.a"}, nil, true)
	if !slices.Equal(selection.Changed, []string{"sales"}) {
		t.Fatalf("changed: %s", selection.Changed)
	}
	if len(selection.Dependents) != 0 {
		t.Fatalf("dependents: %s", selection.Dependents)
	}
}

func TestSelectTestsNoDependents(t *testing.T) {
	selection := selectTests(t, []string{"catalog"}, nil, false)
	if !slices.Equal(selection.Changed, []string{"catalog"}) || len(selection.Dependents) != 0 {
		t.Fatalf("selection: %+v", selection)
	}
}

func TestSelectTestsPaths(t *testing.T) {
	selection := selectTests(t, nil, []string{
		"app/src/main/kotlin/com/shop/sales/orders/api/Foo.kt",
		"app/src/test/kotlin/com/shop/catalog/CatalogTest.kt",
		"cli/src/main/java/com/shop/common/codec/Helper.java",
		"app/src/main/kotlin/com/shop/legacy/util/Bar.kt",
		"docs/examples/shop.md",
		"app/src/main/kotlin/com/other/Outside.kt",
		"app/src/main/resources/shop.conf",
	}, true)
	if !slices.Equal(selection.Changed, []string{"catalog", "common", "sales"}) {
		t.Fatalf("changed: %s", selection.Changed)
	}
	// common is shared: its change reaches every non-shared top level,
	// including the composition root bootstrap.
	if !slices.Equal(selection.Dependents, []string{"bootstrap", "empty"}) {
		t.Fatalf("dependents: %s", selection.Dependents)
	}
	if !slices.Equal(selection.Unowned, []string{"legacy"}) {
		t.Fatalf("unowned: %s", selection.Unowned)
	}
	// Files under a source root without an owning module stay outside
	// the selection, are reported and switch it to the full suite.
	if !slices.Equal(selection.Unmatched, []string{
		"app/src/main/kotlin/com/other/Outside.kt",
		"app/src/main/resources/shop.conf",
	}) {
		t.Fatalf("unmatched: %s", selection.Unmatched)
	}
	if !selection.Full || len(selection.Patterns) != 0 {
		t.Fatalf("full: %+v", selection)
	}
}

func TestSelectTestsConfigChangeRunsEverything(t *testing.T) {
	selection := selectTests(t, nil, []string{"app/src/main/resources/shop.conf"}, true)
	if len(selection.Changed) != 0 || len(selection.Unowned) != 0 {
		t.Fatalf("modules: %+v", selection)
	}
	if !slices.Equal(selection.Unmatched, []string{"app/src/main/resources/shop.conf"}) {
		t.Fatalf("unmatched: %s", selection.Unmatched)
	}
	if !selection.Full || len(selection.Patterns) != 0 {
		t.Fatalf("full: %+v", selection)
	}
}

func TestSelectTestsPatternsAndSkipped(t *testing.T) {
	selection := selectTests(t, []string{"catalog", "empty"}, nil, true)
	if !slices.Equal(selection.Patterns, []string{"com.shop.catalog.*", "com.shop.sales.*"}) {
		t.Fatalf("patterns: %s", selection.Patterns)
	}
	if !slices.Equal(selection.Skipped, []string{"empty"}) {
		t.Fatalf("skipped: %s", selection.Skipped)
	}
}

func TestSelectTestsSharedFanOutOnlyForSharedChanges(t *testing.T) {
	const mixed = `basePackage: com.app
compositionRoot: bootstrap
modules:
  dict: {kind: shared, exports: [api]}
  core:
    modules:
      domain: {kind: shared}
      service: {allowedDependencies: [dict]}
  consumer: {allowedDependencies: [core]}
`
	d, issues := parseDeclaration([]byte(mixed))
	if len(issues) != 0 {
		t.Fatal(issues)
	}
	hasTests := func(string) bool { return true }
	// A change inside the regular submodule does not concern the users of the shared sibling.
	selection, _ := d.SelectTests("test", []string{"core.service"}, nil, true, hasTests)
	if !slices.Equal(selection.Changed, []string{"core"}) || !slices.Equal(selection.Dependents, []string{"consumer"}) {
		t.Fatalf("nested regular: %+v", selection)
	}
	// Naming the whole top level includes its shared part: everyone may use it.
	selection, _ = d.SelectTests("test", []string{"core"}, nil, true, hasTests)
	if !slices.Equal(selection.Dependents, []string{"bootstrap", "consumer"}) {
		t.Fatalf("whole top: %+v", selection)
	}
	// A path inside the shared module fans out.
	selection, _ = d.SelectTests("test", nil, []string{"app/src/main/kotlin/com/app/core/domain/Type.kt"}, true, hasTests)
	if !slices.Equal(selection.Dependents, []string{"bootstrap", "consumer"}) {
		t.Fatalf("shared path: %+v", selection)
	}
}

func TestScanTestRootsAndHasTestClasses(t *testing.T) {
	root := t.TempDir()
	sources := map[string]string{
		"app/src/test/kotlin/com/shop/sales/SalesTest.kt":      "package com.shop.sales",
		"app/src/test/kotlin/com/shop/sales/OrderHelper.kt":    "package com.shop.sales",
		"lib/src/test/java/com/shop/billing/BillingTests.java": "package com.shop.billing",
		"app/build/generated/ComShop.java":                     "// build output",
	}
	for rel, content := range sources {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	roots := scanTestRoots(root)
	slices.Sort(roots)
	if len(roots) != 2 {
		t.Fatalf("roots: %s", roots)
	}
	if !hasTestClasses(roots, "com.shop.sales") {
		t.Fatal("sales has a test class")
	}
	if !hasTestClasses(roots, "com.shop.billing") {
		t.Fatal("billing has a test class")
	}
	if hasTestClasses(roots, "com.shop.catalog") {
		t.Fatal("catalog has no tests")
	}
}

func TestSelectTestsUnknownModules(t *testing.T) {
	_, unknown := selectFixture(t).SelectTests("test", []string{"nope", "catalog"}, nil, true, func(string) bool { return true })
	if !slices.Equal(unknown, []string{"nope"}) {
		t.Fatalf("unknown: %s", unknown)
	}
}
