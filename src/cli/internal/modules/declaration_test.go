package modules

import (
	"slices"
	"strings"
	"testing"
)

// The fixture follows the tree in the CLI module reference. Keep rule permutations in memory;
// real JVM/Gradle coverage belongs to the single packaging smoke test.
const shop = `basePackage: com.shop
compositionRoot: bootstrap
modules:
  identifiers: {kind: shared, exports: [api]}
  common:
    kind: shared
    flavor: technicalComponent
    exports: [api]
    allowedDependencies: [identifiers]
    compositionRoot: wiring
    modules:
      codec: {exports: [api]}
  catalog: {exports: [api]}
  sales:
    flavor: domainComponent
    exports: [api]
    allowedDependencies: [catalog]
    compositionRoot: wiring
    modules:
      orders:
        exports: [api]
        allowedDependencies: [pricing]
        inheritParentDependencies: true
        modules:
          internal.a: {allowedDependencies: [internal.b]}
          internal.b: {inheritParentDependencies: true}
      pricing: {flavor: domainModel}
  empty: {exports: []}
`

func TestModuleAccess(t *testing.T) {
	for _, stack := range []Stack{Java, Kotlin} {
		t.Run(string(stack), func(t *testing.T) { testJVMAccess(t, stack) })
	}
}

func testJVMAccess(t *testing.T, stack Stack) {
	d, issues := stack.parseDeclaration([]byte(shop))
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	class := func(pkg string) codeElement {
		if pkg != "" {
			pkg = "." + pkg
		}
		return d.classify("Class", "com.shop"+pkg)
	}
	for _, tc := range []struct{ from, to, want string }{
		{"sales.orders", "catalog.api", ""}, {"sales.pricing", "catalog.api", "MISSING_DEPENDENCY"},
		{"sales.orders.internal.b", "catalog.api", ""}, {"sales.orders.internal.a", "catalog.api", "MISSING_DEPENDENCY"},
		{"sales.orders.internal.a", "sales.orders.internal.b", ""}, {"sales.orders.internal.b", "sales.orders.internal.a", "MISSING_DEPENDENCY"},
		{"sales.orders.internal.c", "sales.pricing.rules", ""}, {"sales.orders.internal", "sales.pricing", ""},
		{"sales.orders", "catalog.internal", "TARGET_NOT_EXPORTED"}, {"sales.orders", "empty", "TARGET_NOT_EXPORTED"},
		{"sales.orders.internal.a", "sales.api", ""}, {"sales.pricing", "sales.api", ""},
		{"sales.api", "sales.orders.api", "EXPORT_TO_INTERNAL"}, {"common.api", "common.internal", "EXPORT_TO_INTERNAL"},
		{"sales.internal", "sales.api", ""}, {"sales.api", "sales.api.v2", ""},
		{"sales.pricing", "common.api", ""}, {"common.codec", "identifiers.api", ""}, {"identifiers", "common.api", "MISSING_DEPENDENCY"},
		{"common.codec", "catalog.api", "SHARED_TO_REGULAR"}, {"sales.pricing", "common.codec.api", "MODULE_NOT_VISIBLE"},
		{"sales.wiring", "sales.orders.internal.b", ""}, {"sales.wiring", "catalog.api", ""}, {"sales.wiring", "catalog.internal", "TARGET_NOT_EXPORTED"},
		{"sales.orders", "sales.wiring", "COMPOSITION_ROOT_ACCESS"}, {"sales.wiring", "common.wiring", "COMPOSITION_ROOT_ACCESS"},
		{"common.wiring", "common.codec.internal", ""}, {"common.wiring", "identifiers.api", ""},
		{"bootstrap", "sales.wiring", ""}, {"bootstrap", "catalog.internal", ""}, {"bootstrap", "", "STARTUP_INBOUND"},
		{"", "common.wiring", ""}, {"", "bootstrap", ""}, {"", "common.api", "STARTUP_TARGET"},
		{"", "legacy", "STARTUP_TARGET"}, {"legacy", "", "STARTUP_INBOUND"}, {"legacy", "sales.orders.internal.a", ""},
		{"sales.pricing", "legacy", ""}, {"legacy", "sales.wiring", ""}, {"sales.legacy", "catalog.api", ""},
		{"salesman", "sales.orders.internal.a", ""}, {"sales.orders.internal.ab", "sales.pricing", ""},
	} {
		t.Run(tc.from+"->"+tc.to, func(t *testing.T) {
			got := d.boundary(class(tc.from), class(tc.to))
			if got == nil && tc.want != "" || got != nil && got.RuleID != tc.want {
				t.Fatalf("want %q, got %+v", tc.want, got)
			}
		})
	}
}

func TestImplementationRoot(t *testing.T) {
	const input = `basePackage: shop
modules:
  sales:
    exports: [api]
    compositionRoot: wiring
    modules:
      orders:
        allowedDependencies: [pricing.rules]
        exports: [api]
        implementationRoot: impl.v2
        modules:
          api: {inheritParentDependencies: true}
      pricing.rules: {exports: [api]}
    implementationRoot: internal
`
	d, err := Kotlin.ParseDeclaration([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	for pkg, want := range map[string][]string{
		"sales.api":                         {"sales"},
		"sales.internal":                    {"sales"},
		"sales.orders":                      {"sales"},
		"sales.wiring":                      {"sales"},
		"sales.internal.wiring":             {"sales", "sales.wiring"},
		"sales.internal.orders.api":         {"sales", "sales.orders"},
		"sales.internal.orders.impl.v2.api": {"sales", "sales.orders", "sales.orders.api"},
		"sales.internal.pricing.rules.api":  {"sales", "sales.pricing.rules"},
	} {
		if got := d.PackagePath("shop." + pkg); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", pkg, got, want)
		}
	}

	const facts = `sdd-archunit,1
class,Main,shop
class,Sale,shop.sales.api
class,Wiring,shop.sales.internal.wiring
class,Order,shop.sales.internal.orders.impl.v2.api
class,Price,shop.sales.internal.pricing.rules.api
class,Secret,shop.sales.internal.pricing.rules.hidden
dependency,Main,Wiring,Main.kt,1,start
dependency,Wiring,Secret,Wiring.kt,2,construct
dependency,Order,Sale,Order.kt,2,implement ancestor API
dependency,Order,Price,Order.kt,3,use inherited permission
dependency,Order,Secret,Order.kt,4,access private class
end,6,5
`
	issues, _, err := d.checkFacts(strings.NewReader(facts))
	if err != nil || len(issues) != 1 {
		t.Fatalf("issues=%+v err=%v", issues, err)
	}
	v := issues[0]
	if v.RuleID != "TARGET_NOT_EXPORTED" || v.SourceModule != "sales.orders.api" || v.TargetModule != "sales.pricing.rules" ||
		len(v.Related) != 2 || v.Related[1].Pointer != "/modules/sales/modules/orders/allowedDependencies/0" {
		t.Fatalf("unexpected diagnostic: %+v", v)
	}
}

func TestModuleFlavorValues(t *testing.T) {
	for _, flavor := range []string{
		"domainComponent", "technicalComponent", "domainModel", "applicationLogic", "businessProcess",
		"client", "adapter", "persistence", "port", "presentation",
	} {
		input := "basePackage: shop\nmodules: {sales: {flavor: " + flavor + "}}"
		if _, issues := Kotlin.parseDeclaration([]byte(input)); len(issues) != 0 {
			t.Errorf("flavor %q: %+v", flavor, issues)
		}
	}
}

func TestExternalAliasConflicts(t *testing.T) {
	for _, tc := range []struct {
		yaml, rule, pointer, related string
	}{
		{"external:\n  com.pay: {kind: shared, alias: sdk}\n  org.pay: {kind: service, alias: sdk}",
			"DUPLICATE_ALIAS", "/external/org.pay/alias", "/external/com.pay/alias"},
		{"external:\n  com.pay: {kind: service, alias: org.pay}\n  org.pay: {kind: shared}",
			"OVERLAPPING_MODULES", "/external/com.pay/alias", "/external/org.pay"},
		{"external: {com.pay: {kind: service, alias: sdk}}\nmodules: {sdk: {}}",
			"OVERLAPPING_MODULES", "/external/com.pay/alias", "/modules/sdk"},
	} {
		_, issues := Kotlin.parseDeclaration([]byte("basePackage: shop\n" + tc.yaml))
		if len(issues) != 1 || issues[0].RuleID != tc.rule || issues[0].Location.Pointer != tc.pointer ||
			len(issues[0].Related) != 1 || issues[0].Related[0].Pointer != tc.related {
			t.Errorf("expected %s at %s with %s, got %+v", tc.rule, tc.pointer, tc.related, issues)
		}
	}
}

func TestUnknownFieldsWarnWithoutChangingTheRules(t *testing.T) {
	for stack, header := range map[Stack]string{Go: "", Python: "", Java: "basePackage: shop", Kotlin: "basePackage: shop"} {
		input := header + `
owner: team
modules:
  orders:
    allowedDependencies: [prices]
    x/notes: {kind: typo, allowedDependencies: [missing]}
    modules:
      checkout: {colour: green}
  prices: {}
external:
  vendor: {kind: service, tag: 42}
`
		d, err := stack.ParseDeclaration([]byte(input))
		if err != nil {
			t.Fatal(err)
		}
		diagram := d.Diagram()
		want := []string{"/owner", "/modules/orders/x~1notes", "/modules/orders/modules/checkout/colour", "/external/vendor/tag"}
		if len(diagram.Warnings) != len(want) {
			t.Fatalf("unexpected warnings: %+v", diagram.Warnings)
		}
		for i, w := range diagram.Warnings {
			if w.RuleID != "UNKNOWN_FIELD" || w.Location.Pointer != want[i] || w.Location.Line == 0 || w.Location.Column == 0 {
				t.Fatalf("warning %d: %+v", i, w)
			}
		}
		if !slices.Equal(diagram.Modules[0].Dependencies, []diagramDependency{{"/modules/prices", "/modules/orders"}}) {
			t.Fatal(diagram.Modules)
		}
		var text strings.Builder
		if err := writeReport(&text, "text", report{Status: "passed", Warnings: d.Warnings}); err != nil ||
			!strings.Contains(text.String(), "Предупреждение [UNKNOWN_FIELD] modules.yaml:2:1 #/owner") {
			t.Fatal(text.String(), err)
		}
	}
}

func TestWarningsAndQuestionsDoNotExcuseInvalidDependencies(t *testing.T) {
	d, issues := Kotlin.parseDeclaration([]byte(`basePackage: shop
modules:
  sales:
    questions: ["Почему здесь рассчитывается налог?"]
    note: "проверить"
    allowedDependencies: [missing]
`))
	if len(d.Warnings) != 1 || len(issues) != 1 || issues[0].RuleID != "INVALID_DEPENDENCY" {
		t.Fatal(d.Warnings, issues)
	}
}

func TestInvalidDeclarations(t *testing.T) {
	for _, stack := range []Stack{Java, Kotlin} {
		t.Run(string(stack), func(t *testing.T) { testInvalidJVMDeclarations(t, stack) })
	}
}

func testInvalidJVMDeclarations(t *testing.T, stack Stack) {
	for _, tc := range []struct{ yaml, rule, pointer string }{
		{"{}", "MISSING_BASE_PACKAGE", ""},
		{"modules: {a: {exports: ['.']}}", "INVALID_PACKAGE_NAME", "/modules/a/exports/0"},
		{"basePackage: false", "EXPECTED_STRING", "/basePackage"},
		{"basePackage: !!str {}", "EXPECTED_STRING", "/basePackage"},
		{"modules: []", "EXPECTED_MAPPING", "/modules"},
		{"kind: shared", "INVALID_FIELD", "/kind"},
		{"implementationRoot: internal", "INVALID_FIELD", "/implementationRoot"},
		{"modules: {a: {implementationRoot: null}}", "EXPECTED_STRING", "/modules/a/implementationRoot"},
		{"modules: {a: {implementationRoot: ''}}", "INVALID_PACKAGE_NAME", "/modules/a/implementationRoot"},
		{"modules: {a: {implementationRoot: impl..v2}}", "INVALID_PACKAGE_NAME", "/modules/a/implementationRoot"},
		{"flavor: client", "INVALID_FIELD", "/flavor"},
		{"questions: []", "INVALID_FIELD", "/questions"},
		{"modules: {a: {questions: example}}", "EXPECTED_LIST", "/modules/a/questions"},
		{"modules: {a: {questions: [why, false]}}", "EXPECTED_STRING", "/modules/a/questions/1"},
		{"modules: {a: {questions: ['  ']}}", "EMPTY_QUESTION", "/modules/a/questions/0"},
		{"modules: {a: {note: one, note: two}}", "DUPLICATE_KEY", "/modules/a/note"},
		{"modules: {a: {flavor: projection}}", "INVALID_FLAVOR", "/modules/a/flavor"},
		{"modules: {a: {flavor: DomainModel}}", "INVALID_FLAVOR", "/modules/a/flavor"},
		{"modules: {a: {flavor: [client, adapter]}}", "EXPECTED_STRING", "/modules/a/flavor"},
		{"modules: {a: {kind: other}}", "INVALID_KIND", "/modules/a/kind"},
		{"modules: {a: {kind: external}}", "INVALID_KIND", "/modules/a/kind"},
		{"external: []", "EXPECTED_MAPPING", "/external"},
		{"external: {com.bank: {}}", "MISSING_KIND", "/external/com.bank"},
		{"external: {com.bank: {kind: regular}}", "INVALID_KIND", "/external/com.bank/kind"},
		{"alias: sdk", "INVALID_FIELD", "/alias"},
		{"modules: {a: {alias: sdk}}", "INVALID_FIELD", "/modules/a/alias"},
		{"external: {com.bank: {kind: service, alias: 1}}", "EXPECTED_STRING", "/external/com.bank/alias"},
		{"external: {com.bank: {kind: shared, alias: '  '}}", "INVALID_ALIAS", "/external/com.bank/alias"},
		{"external: {com.bank: {kind: service, alias: .sdk}}", "INVALID_ALIAS", "/external/com.bank/alias"},
		{"external: {com..bank: {kind: shared}}", "INVALID_PACKAGE_NAME", "/external/com..bank"},
		{"external: {com.bank: {kind: service, modules: {}}}", "INVALID_FIELD", "/external/com.bank/modules"},
		{"external: {com.bank: {kind: shared, allowedDependencies: []}}", "INVALID_FIELD", "/external/com.bank/allowedDependencies"},
		{"external: {com.bank: {kind: service}, com.bank.api: {kind: shared}}", "OVERLAPPING_MODULES", "/external/com.bank.api"},
		{"external: {com.bank: {kind: service}}\nmodules: {com.bank: {}}", "OVERLAPPING_MODULES", "/external/com.bank"},
		{"modules: {a: {external: {}}}", "INVALID_FIELD", "/modules/a/external"},
		{"external: {com.bank: {kind: service}}\nmodules: {a: {allowedDependencies: [bank]}}", "INVALID_DEPENDENCY", "/modules/a/allowedDependencies/0"},
		{"modules: {a: {kind: service, allowedDependencies: [b]}, b: {}}", "SERVICE_TO_REGULAR", "/modules/a/allowedDependencies/0"},
		{"modules: {log: {kind: service}, a: {modules: {log: {}, b: {kind: shared, allowedDependencies: [log]}}}}", "SHARED_TO_REGULAR", "/modules/a/modules/b/allowedDependencies/0"},
		{"modules: {a: {modules: {log: {kind: service}}}, b: {allowedDependencies: [.a.log]}}", "INVALID_DEPENDENCY", "/modules/b/allowedDependencies/0"},
		{"modules: {a: {modules: {money: {kind: shared}}}, b: {allowedDependencies: [.a.money]}}", "INVALID_DEPENDENCY", "/modules/b/allowedDependencies/0"},
		{"modules: {a: {modules: {log: {kind: service, allowedDependencies: [.a.log]}}}}", "INVALID_DEPENDENCY", "/modules/a/modules/log/allowedDependencies/0"},
		{"modules: {a: {kind: service, modules: {b: {allowedDependencies: [.a]}}}}", "INVALID_DEPENDENCY", "/modules/a/modules/b/allowedDependencies/0"},
		{"modules: {a: {modules: {b: {allowedDependencies: [.c]}}}, c: {}}", "INVALID_DEPENDENCY", "/modules/a/modules/b/allowedDependencies/0"},
		{"modules: {a: {kind: service, compositionRoot: wire, modules: {b: {allowedDependencies: [.a.wire]}}}}", "INVALID_DEPENDENCY", "/modules/a/modules/b/allowedDependencies/0"},
		{"modules: {a: {allowedDependencies: [..b]}}", "INVALID_PACKAGE_NAME", "/modules/a/allowedDependencies/0"},
		{"modules: {a: {exports: [.api]}}", "INVALID_PACKAGE_NAME", "/modules/a/exports/0"},
		{"modules: {a: {inheritParentDependencies: false}}", "INVALID_FIELD", "/modules/a/inheritParentDependencies"},
		{"modules: {a: {kind: shared, modules: {b: {inheritParentDependencies: false}}}}", "INVALID_FIELD", "/modules/a/modules/b/inheritParentDependencies"},
		{"modules: {a: {modules: {b: {inheritParentDependencies: true, kind: shared}}}}", "INVALID_FIELD", "/modules/a/modules/b/inheritParentDependencies"},
		{"modules: {a: {kind: shared, modules: {b: {allowedDependencies: [money]}}}, money: {kind: shared}}", "INVALID_DEPENDENCY", "/modules/a/modules/b/allowedDependencies/0"},
		{"modules: {a: {modules: {b: {kind: shared, allowedDependencies: [.money]}}}, money: {kind: shared}}", "INVALID_DEPENDENCY", "/modules/a/modules/b/allowedDependencies/0"},
		{"modules: {a: {kind: shared, allowedDependencies: [log]}, log: {kind: service}}", "SHARED_TO_SERVICE", "/modules/a/allowedDependencies/0"},
		{"modules: {a: {kind: shared, allowedDependencies: [sdk]}}\nexternal: {vendor.bank: {kind: service, alias: sdk}}", "SHARED_TO_SERVICE", "/modules/a/allowedDependencies/0"},
		{"modules: {a: {kind: shared, allowedDependencies: [money]}}\nexternal: {vendor.money: {kind: shared, alias: money}}", "INVALID_DEPENDENCY", "/modules/a/allowedDependencies/0"},
		{"modules: {a: {modules: {b: {kind: other}}}}", "INVALID_KIND", "/modules/a/modules/b/kind"},
		{"modules: {a: {modules: {b: {kind: shared, allowedDependencies: [c]}, c: {}}}}", "SHARED_TO_REGULAR", "/modules/a/modules/b/allowedDependencies/0"},
		{"modules: {a: {modules: {b: {kind: service, allowedDependencies: [c]}, c: {}}}}", "SERVICE_TO_REGULAR", "/modules/a/modules/b/allowedDependencies/0"},
		{"modules: {a: {modules: {log: {kind: service}}}, b: {allowedDependencies: [log]}}", "INVALID_DEPENDENCY", "/modules/b/allowedDependencies/0"},
		{"modules: {a: {modules: {b: {inheritParentDependencies: 'true'}}}}", "EXPECTED_BOOLEAN", "/modules/a/modules/b/inheritParentDependencies"},
		{"modules: {a: {}, a: {}}", "DUPLICATE_KEY", "/modules/a"},
		{"modules: {a: {exports: [api], exports: []}}", "DUPLICATE_KEY", "/modules/a/exports"},
		{"modules: {a: {allowedDependencies: [a]}}", "INVALID_DEPENDENCY", "/modules/a/allowedDependencies/0"},
		{"modules: {a: {allowedDependencies: [unknown]}}", "INVALID_DEPENDENCY", "/modules/a/allowedDependencies/0"},
		{"modules: {a: {implementationRoot: internal, modules: {b: {}, c: {allowedDependencies: [internal.b]}}}}", "INVALID_DEPENDENCY", "/modules/a/modules/c/allowedDependencies/0"},
		{"compositionRoot: wiring\nmodules: {a: {allowedDependencies: [wiring]}}", "INVALID_DEPENDENCY", "/modules/a/allowedDependencies/0"},
		{"modules: {a: {kind: shared, allowedDependencies: [b]}, b: {}}", "SHARED_TO_REGULAR", "/modules/a/allowedDependencies/0"},
		{"modules: {a: {exports: [internal], modules: {internal.b: {}}}}", "EXPORT_OVERLAPS_CHILD", "/modules/a/exports/0"},
		{"modules: {a: {exports: [internal], implementationRoot: internal, modules: {b: {}}}}", "EXPORT_OVERLAPS_CHILD", "/modules/a/exports/0"},
		{"modules: {a: {exports: [internal.wiring.api], implementationRoot: internal, compositionRoot: wiring}}", "EXPORT_OVERLAPS_CHILD", "/modules/a/exports/0"},
		{"modules: {a: {exports: [wiring.api], compositionRoot: wiring}}", "EXPORT_OVERLAPS_CHILD", "/modules/a/exports/0"},
		{"compositionRoot: a\nmodules: {a.b: {}}", "OVERLAPPING_MODULES", "/compositionRoot"},
		{"modules: {a..b: {}}", "INVALID_PACKAGE_NAME", "/modules/a..b"},
		{"modules: {a: &a {modules: {b: *a}}}", "RECURSIVE_MODULE", "/modules/a/modules/b"},
		{"modules: {a: {}}\n---\n{}", "INVALID_YAML", ""},
	} {
		t.Run(tc.yaml, func(t *testing.T) {
			input := tc.yaml
			if !strings.HasPrefix(input, "basePackage") && input != "{}" {
				input = "basePackage: com.shop\n" + input
			}
			_, issues := stack.parseDeclaration([]byte(input))
			for _, v := range issues {
				if v.RuleID == tc.rule && v.Location.Pointer == tc.pointer && v.Location.File == "modules.yaml" {
					return
				}
			}
			t.Fatalf("want %s %s, got %+v", tc.rule, tc.pointer, issues)
		})
	}
}

func TestYAMLErrorLocation(t *testing.T) {
	_, issues := Kotlin.parseDeclaration([]byte("basePackage: shop\nmodules: [broken,"))
	if len(issues) != 1 || issues[0].RuleID != "INVALID_YAML" || issues[0].Location.Line != 2 {
		t.Fatalf("missing parser error location: %+v", issues)
	}
}

func TestFactsVerifyCompletenessAndReason(t *testing.T) {
	d, _ := Kotlin.parseDeclaration([]byte(shop))
	facts := "sdd-archunit,1\nclass,A,com.shop.sales.orders\nclass,B,com.shop.catalog.hidden\ndependency,A,B,Order.kt,17,constructor call\n"
	for _, footer := range []string{"", "end,1,1\n", "end,2,0\n", "end,2,1\nclass,C,extra\n"} {
		if _, _, err := d.checkFacts(strings.NewReader(facts + footer)); err == nil {
			t.Fatalf("accepted incomplete/invalid facts with footer %q", footer)
		}
	}
	issues, stats, err := d.checkFacts(strings.NewReader(facts + "end,2,1\n"))
	if err != nil || stats != (jvmStatistics{Classes: 2, Dependencies: 1}) || len(issues) != 1 {
		t.Fatalf("issues=%+v stats=%v err=%v", issues, stats, err)
	}
	v := issues[0]
	if v.RuleID != "TARGET_NOT_EXPORTED" || v.Location.Line != 17 || v.Related[0].Pointer != "/modules/catalog/exports" ||
		v.Related[1].Pointer != "/modules/sales/allowedDependencies/0" || !strings.Contains(v.Message, "уже разрешён") {
		t.Fatalf("missing explanation: %+v", v)
	}
}

func TestGradualAdoption(t *testing.T) {
	d, _ := Kotlin.parseDeclaration([]byte(shop))
	facts := "sdd-archunit,1\nclass,A,other\nclass,B,com.shop\nclass,C,com.shop.legacy\n" +
		"dependency,A,B,Other.kt,1,call\ndependency,C,B,Legacy.kt,1,call\nend,3,2\n"
	issues, stats, err := d.checkFacts(strings.NewReader(facts))
	if err != nil || stats.UncoveredClasses != 2 || len(issues) != 1 || issues[0].RuleID != "STARTUP_INBOUND" || issues[0].Source != "C" {
		t.Fatalf("issues=%+v stats=%+v err=%v", issues, stats, err)
	}
}
