package modules

import (
	"slices"
	"strings"
	"testing"
)

func TestGoAssembly(t *testing.T) {
	const source = `external:
  github.com/acme/sdk/v2: {kind: service, alias: sdk, exports: [public]}
modules:
  modules:
    exports: [".", api]
    implementationRoot: internal
    modules:
      parser: {exports: []}
      validation: {compositionRoot: wiring}
  caller: {allowedDependencies: [modules, sdk]}
  common: {kind: shared, modules: {adapter: {kind: service}}}
  bank: {kind: service, modules: {client: {kind: regular}}}
  other: {}
stack: go
`
	d, err := ParseDeclaration([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	d.bindGoModule("example.org/app")
	for _, tc := range []struct{ from, to, rule string }{
		{"modules", "modules/internal/parser", ""},
		{"modules", "modules/internal/validation/wiring", ""},
		{"modules", "modules/helper", ""},
		{"modules", "other", "MISSING_DEPENDENCY"},
		{"modules", "github.com/acme/sdk/v2/public", "MISSING_DEPENDENCY"},
		{"modules/api", "modules/internal/parser", "EXPORT_TO_INTERNAL"},
		{"modules/helper", "modules/internal/parser", "TARGET_NOT_EXPORTED"},
		{"caller", "modules", ""},
		{"caller", "modules/api/v2", ""},
		{"caller", "modules/helper", "TARGET_NOT_EXPORTED"},
		{"caller", "modules/internal/parser", "MODULE_NOT_VISIBLE"},
		{"caller", "github.com/acme/sdk/v2/public", ""},
		{"caller", "github.com/acme/sdk/v2/private", "TARGET_NOT_EXPORTED"},
		{"common", "common/adapter", "SHARED_TO_SERVICE"},
		{"bank", "bank/client", "SERVICE_TO_REGULAR"},
		{"modules/internal/validation", "modules/internal/parser", "TARGET_NOT_EXPORTED"},
		{"modules/internal/validation/wiring", "github.com/acme/sdk/v2/public", ""},
		{"modules/internal/validation/wiring", "github.com/acme/sdk/v2/private", "TARGET_NOT_EXPORTED"},
		{"other", "modules", "MISSING_DEPENDENCY"},
	} {
		t.Run(tc.from+" to "+tc.to, func(t *testing.T) {
			packages := []goPackage{{ImportPath: "example.org/app/internal/" + tc.from, Imports: []string{tc.to}}}
			if !strings.HasPrefix(tc.to, "github.com/") {
				packages[0].Imports[0] = "example.org/app/internal/" + tc.to
				packages = append(packages, goPackage{ImportPath: "example.org/app/internal/" + tc.to})
			}
			issues, stats, err := d.checkGo("", packages)
			if err != nil || stats.Dependencies != 1 || stats.UncoveredPackages != 0 {
				t.Fatal(stats, err)
			}
			if tc.rule == "" && len(issues) != 0 || tc.rule != "" && (len(issues) != 1 || issues[0].RuleID != tc.rule) {
				t.Fatalf("want %q, got %+v", tc.rule, issues)
			}
		})
	}
}

func TestGoStartupAndExplicitAssembly(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		source := "stack: go\nimplementationRoot: .\nmodules:\n  sales:\n    modules: {payment: {exports: []}}\n"
		if explicit {
			source += "    compositionRoot: wire\ncompositionRoot: app\n"
		}
		d, err := ParseDeclaration([]byte(source))
		if err != nil {
			t.Fatal(err)
		}
		main := codeElement{startup: true}
		pkg := func(s string) codeElement { return d.classify(s, s) }
		for _, pair := range [][2]codeElement{{main, pkg("sales")}, {pkg("sales"), pkg("sales/payment")}} {
			issue := d.boundary(pair[0], pair[1])
			if (issue != nil) != explicit {
				t.Errorf("explicit=%t, got %+v", explicit, issue)
			}
		}
		if explicit && (d.boundary(main, pkg("app")) != nil || d.boundary(pkg("sales/wire"), pkg("sales/payment")) != nil) {
			t.Fatal("explicit composition denied")
		}
		if got := d.boundary(pkg("sales"), main); got == nil || got.RuleID != "STARTUP_INBOUND" {
			t.Fatal(got)
		}
	}
}

func TestGoPathsAndCycles(t *testing.T) {
	d, err := ParseDeclaration([]byte(`stack: go
modules:
  sales:
    allowedDependencies: [catalog]
    implementationRoot: internal
    modules:
      orders: {inheritParentDependencies: true}
  catalog: {}
`))
	if err != nil {
		t.Fatal(err)
	}
	d.bindGoModule("example.org/shop/v2")
	diagram := d.Diagram()
	orders := diagram.Modules[1]
	if diagram.Stack != "go" || orders.Package != "example.org/shop/v2/internal/sales/internal/orders" ||
		orders.FullName != "sales.orders" || !slices.Equal(orders.Dependencies, []diagramDependency{{"/modules/catalog", "/modules/sales"}}) {
		t.Fatal(diagram)
	}
	if d.PackagePath("example.org/shop/v2/internal/salesman") != nil {
		t.Fatal("partial segment matched")
	}
	catalog := diagram.Modules[2].Package
	issues, stats, err := d.checkGo("", []goPackage{
		{ImportPath: orders.Package, Imports: []string{catalog, "fmt"}},
		{ImportPath: catalog},
		{ImportPath: catalog + "/search", Imports: []string{diagram.Modules[0].Package}},
		{ImportPath: diagram.Modules[0].Package},
		{ImportPath: diagram.BasePackage + "/cmd/tool", Name: "main", Imports: []string{orders.Package}},
		{ImportPath: diagram.BasePackage + "/legacy"},
	})
	if err != nil || stats != (goStatistics{6, 1, 3}) || len(issues) != 2 || issues[0].RuleID != "MISSING_DEPENDENCY" || issues[1].RuleID != "CYCLIC_DEPENDENCY" {
		t.Fatal(issues, stats, err)
	}
}

func TestGoInvalidInput(t *testing.T) {
	for _, bad := range []string{
		"basePackage: jvm", "implementationRoot: ../bad",
		"modules: {a: {exports: [../bad]}}",
		"external: {example.org/a//b: {kind: service}}",
		"modules: {a: {modules: {b: {}}, exports: [b]}}",
		"modules: {a: {allowedDependencies: [b]}, b: {allowedDependencies: [a]}}",
	} {
		if _, err := ParseDeclaration([]byte("stack: go\n" + bad)); err == nil {
			t.Error(bad)
		}
	}
	if got, err := goModulePath("// comment\nmodule \"example.org/app/v2\" // ok\n"); err != nil || got != "example.org/app/v2" {
		t.Fatal(got, err)
	}
	for _, bad := range []string{"", "module ../other", "module a\nmodule b"} {
		if _, err := goModulePath(bad); err == nil {
			t.Error(bad)
		}
	}
	for _, bad := range []string{"", "{", `{"Name":"a","ImportPath":"a","Incomplete":true}`, `{"DepsErrors":[{"Err":"failed"}]}`} {
		if _, err := decodeGoPackages(strings.NewReader(bad)); err == nil {
			t.Error(bad)
		}
	}
}

func TestGoMainExternalVisibility(t *testing.T) {
	d, err := ParseDeclaration([]byte(`stack: go
external:
  example.net/common: {kind: shared, exports: [api]}
  example.net/service: {kind: service}
`))
	if err != nil {
		t.Fatal(err)
	}
	d.bindGoModule("example.org/app")
	issues, stats, err := d.checkGo("", []goPackage{{Name: "main", ImportPath: d.base, Imports: []string{
		"example.net/common/api", "example.net/common/private", "example.net/service", "example.net/other",
	}}})
	if err != nil || stats.Dependencies != 3 || len(issues) != 2 || issues[0].Target != "example.net/common/private" || issues[1].Target != "example.net/service" {
		t.Fatal(issues, stats, err)
	}
}
