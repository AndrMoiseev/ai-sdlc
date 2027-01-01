package modules

import (
	"slices"
	"strings"
	"testing"
)

func TestDeclaredDependencyCycles(t *testing.T) {
	const yaml = `basePackage: shop
modules:
  identifiers: {kind: shared, allowedDependencies: [common]}
  common: {kind: shared, allowedDependencies: [identifiers, identifiers]}
  sales:
    allowedDependencies: [common]
    modules:
      orders: {allowedDependencies: [pricing.rules], inheritParentDependencies: true}
      pricing.rules: {allowedDependencies: [returns]}
      returns: {allowedDependencies: [orders]}
      bank: {kind: service, modules: {http: {allowedDependencies: [logging]}}}
      logging: {kind: service, modules: {audit: {allowedDependencies: [.sales.bank]}}}
  logging: {kind: service}
  report: {allowedDependencies: [sales, common]}
`
	_, issues := Kotlin.parseDeclaration([]byte(yaml))
	want := map[string][]string{
		"common → identifiers → common": {
			"/modules/common/allowedDependencies/0",
			"/modules/identifiers/allowedDependencies/0",
		},
		"sales.orders → sales.pricing.rules → sales.returns → sales.orders": {
			"/modules/sales/modules/orders/allowedDependencies/0",
			"/modules/sales/modules/pricing.rules/allowedDependencies/0",
			"/modules/sales/modules/returns/allowedDependencies/0",
		},
		"sales.bank → sales.logging → sales.bank": {
			"/modules/sales/modules/bank/modules/http/allowedDependencies/0",
			"/modules/sales/modules/logging/modules/audit/allowedDependencies/0",
		},
	}
	if len(issues) != len(want) {
		t.Fatalf("expected %d independent cycles, got %+v", len(want), issues)
	}
	for chain, pointers := range want {
		i := slices.IndexFunc(issues, func(d diagnostic) bool {
			return d.RuleID == "CYCLIC_DEPENDENCY" && strings.Contains(d.Message, chain)
		})
		if i < 0 {
			t.Fatalf("missing cycle %s in %+v", chain, issues)
		}
		issue := issues[i]
		var got []string
		for _, at := range append(slices.Clone(issue.Related), *issue.Location) {
			if at.File != "modules.yaml" || at.Line == 0 || at.Column == 0 {
				t.Fatalf("missing YAML position: %+v", at)
			}
			got = append(got, at.Pointer)
		}
		if !slices.Equal(got, pointers) {
			t.Errorf("%s: got pointers %v, want %v", chain, got, pointers)
		}
	}
}

func TestJVMDependencyCycles(t *testing.T) {
	d, err := Kotlin.ParseDeclaration([]byte(shop))
	if err != nil {
		t.Fatal(err)
	}
	const facts = `sdd-archunit,1
class,Order,com.shop.sales.orders
class,Sale,com.shop.sales.api
class,Item,com.shop.catalog.api
class,Product,com.shop.catalog.api
class,Wiring,com.shop.sales.wiring
class,Legacy,com.shop.legacy
dependency,Wiring,Order,Wiring.kt,1,wires order
dependency,Order,Sale,Order.kt,2,uses parent API
dependency,Order,Item,Order.kt,7,uses catalog
dependency,Order,Item,Order.kt,9,uses catalog again
dependency,Item,Product,Catalog.kt,3,uses product
dependency,Product,Item,Catalog.kt,4,uses item
dependency,Product,Legacy,Catalog.kt,5,uses uncovered code
dependency,Legacy,Sale,Legacy.kt,1,uses sales
`
	issues, _, err := d.checkFacts(strings.NewReader(facts + "end,6,8\n"))
	if err != nil || len(issues) != 0 {
		t.Fatalf("expected acyclic modules, got %+v, %v", issues, err)
	}

	// Different classes on each side close a module cycle through the sales subtree.
	const reverse = "dependency,Product,Sale,Catalog.kt,11,uses sales directly\n"
	issues, stats, err := d.checkFacts(strings.NewReader(facts + reverse + "end,6,9\n"))
	if err != nil || stats != (jvmStatistics{Classes: 6, UncoveredClasses: 1, Dependencies: 9}) {
		t.Fatalf("unexpected statistics %+v, %v", stats, err)
	}
	i := slices.IndexFunc(issues, func(d diagnostic) bool { return d.RuleID == "CYCLIC_DEPENDENCY" })
	missingPermission := slices.ContainsFunc(issues, func(d diagnostic) bool { return d.RuleID == "MISSING_DEPENDENCY" })
	if len(issues) != 2 || i < 0 || !missingPermission {
		t.Fatalf("expected both the missing permission and the cycle, got %+v", issues)
	}
	cycle := issues[i]
	if !strings.Contains(cycle.Message, "catalog → sales → catalog") ||
		cycle.Source != "Order" || cycle.Target != "Item" || cycle.Evidence != "uses catalog" ||
		cycle.SourceModule != "sales.orders" || cycle.TargetModule != "catalog" ||
		*cycle.Location != (location{File: "Order.kt", Line: 7}) ||
		!slices.Equal(cycle.Related, []location{{File: "Catalog.kt", Line: 11}}) {
		t.Fatalf("incorrect cycle evidence: %+v", cycle)
	}

	const parentCall = "dependency,Sale,Wiring,Sale.kt,14,calls wiring\n"
	issues, _, err = d.checkFacts(strings.NewReader(facts + parentCall + "end,6,9\n"))
	if err != nil || !slices.ContainsFunc(issues, func(d diagnostic) bool {
		return d.RuleID == "CYCLIC_DEPENDENCY" && strings.Contains(d.Message, "sales → sales.wiring → sales.orders → sales")
	}) {
		t.Fatalf("missing cycle through the parent's own code and its composition root: %+v, %v", issues, err)
	}
}
