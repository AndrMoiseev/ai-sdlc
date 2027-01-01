package modules

import (
	"slices"
	"strings"
	"testing"
)

func TestSharedDependencies(t *testing.T) {
	const source = `basePackage: shop
modules:
  identifiers: {kind: shared}
  money: {kind: shared}
  pricing:
    kind: shared
    allowedDependencies: [money]
    modules:
      money: {}
      taxes:
        kind: shared
        allowedDependencies: [money]
        modules:
          rates: {}
      adapter: {inheritParentDependencies: true, kind: service}
`
	d, err := Kotlin.ParseDeclaration([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	nodes := make(map[string]diagramModule)
	for _, node := range d.Diagram().Modules {
		nodes[node.FullName] = node
	}
	const pricing = "/modules/pricing"
	want := []diagramDependency{{"/modules/money", pricing}, {pricing + "/modules/money", pricing + "/modules/taxes"}}
	for _, name := range []string{"pricing.taxes", "pricing.taxes.rates"} {
		node := nodes[name]
		if !node.InheritParentDependencies || !slices.Equal(node.Dependencies, want) {
			t.Errorf("unexpected grants for %s: %+v", name, node)
		}
	}
	if node := nodes["pricing.adapter"]; node.Kind != service || !node.InheritParentDependencies {
		t.Errorf("explicit kind override: %+v", node)
	}
	from := d.classify("Rate", "shop.pricing.taxes.rates")
	issue := d.boundary(from, d.classify("ID", "shop.identifiers"))
	if issue == nil || issue.RuleID != "MISSING_DEPENDENCY" || len(issue.Related) != 2 || issue.Related[0].Pointer != pricing ||
		!strings.Contains(issue.Message, "allowedDependencies у pricing.") {
		t.Fatalf("expected a suggestion at the level of the shared siblings: %+v", issue)
	}
}

func TestDiagramUsesResolvedGrantsAndDeclarationParents(t *testing.T) {
	const source = `basePackage: com.shop
compositionRoot: start
modules:
  sales:
    implementationRoot: internal
    flavor: domainComponent
    purpose: Продажи
    questions: ["Кто определяет ставку?", "Почему здесь округляют цену?"]
    exports: [api]
    allowedDependencies: [catalog, vendor.pay]
    modules:
      orders:
        inheritParentDependencies: true
        allowedDependencies: [vendor.pay]
        compositionRoot: wiring
        modules:
          db.sql: {inheritParentDependencies: true}
  catalog: {exports: []}
  log:
    kind: service
    modules:
      db.sql: {flavor: persistence}
external:
  vendor.pay: {kind: service, flavor: client, questions: ["Кто повторяет запрос?"]}
  sales.orders: {kind: shared}
`
	d, err := Kotlin.ParseDeclaration([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	diagram := d.Diagram()
	nodes := make(map[string]diagramModule)
	for _, node := range diagram.Modules {
		nodes[node.ID] = node
	}
	if diagram.BasePackage != "com.shop" || len(nodes) != 10 {
		t.Fatalf("incomplete diagram: %+v", diagram)
	}
	const sales = "/modules/sales"
	const orders = sales + "/modules/orders"
	parent, leaf := nodes[sales], nodes[orders+"/modules/db.sql"]
	if !slices.Equal(parent.Questions, []string{"Кто определяет ставку?", "Почему здесь округляют цену?"}) ||
		len(nodes[orders].Questions) != 0 || !slices.Equal(nodes["/external/vendor.pay"].Questions, []string{"Кто повторяет запрос?"}) {
		t.Fatalf("questions: %+v", diagram.Modules)
	}
	if parent.Flavor != "domainComponent" || parent.Purpose != "Продажи" || parent.ImplementationRoot != "internal" ||
		parent.Line != 4 || !slices.Equal(parent.Exports, []string{"api"}) {
		t.Fatalf("description: %+v", parent)
	}
	if leaf.Parent != orders || leaf.Name != "db.sql" || leaf.FullName != "sales.orders.db.sql" ||
		leaf.Package != "com.shop.sales.internal.orders.db.sql" || leaf.Kind != regular || leaf.Flavor != "" ||
		!leaf.InheritParentDependencies || leaf.Exports != nil {
		t.Fatalf("nested module: %+v", leaf)
	}
	want := []diagramDependency{{"/external/vendor.pay", orders}, {"/modules/catalog", sales}}
	if !slices.Equal(leaf.Dependencies, want) || !slices.Equal(nodes[orders].Dependencies, want) {
		t.Fatalf("resolution: %+v", diagram.Modules)
	}
	if other := nodes["/modules/log/modules/db.sql"]; other.Kind != service || other.Flavor != "persistence" {
		t.Fatalf("inherited kind: %+v", other)
	}
	if ext := nodes["/external/sales.orders"]; !ext.External || ext.Package != "sales.orders" || ext.Kind != shared {
		t.Fatalf("external module: %+v", ext)
	}
	for _, id := range []string{"/compositionRoot", orders + "/compositionRoot", "/modules/catalog"} {
		node := nodes[id]
		if node.Exports == nil || len(node.Exports) != 0 || node.CompositionRoot != (node.Name != "catalog") {
			t.Fatalf("expected empty public API: %+v", node)
		}
	}
}

func TestExternalAliasResolvesToOnePackage(t *testing.T) {
	const source = `basePackage: shop
external:
  com.vendor.bank.sdk: {kind: service, alias: bankSdk}
modules:
  sales:
    allowedDependencies: [bankSdk, com.vendor.bank.sdk]
    modules:
      bankSdk: {}
      client: {allowedDependencies: [bankSdk, .bankSdk]}
      inherited: {inheritParentDependencies: true}
`
	d, err := Kotlin.ParseDeclaration([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	const sales = "/modules/sales"
	const client = sales + "/modules/client"
	const sdk = "/external/com.vendor.bank.sdk"
	nodes := make(map[string]diagramModule)
	for _, node := range d.Diagram().Modules {
		nodes[node.ID] = node
	}
	if ext := nodes[sdk]; len(nodes) != 5 || ext.Alias != "bankSdk" || ext.Package != "com.vendor.bank.sdk" ||
		ext.FullName != ext.Package || !ext.External {
		t.Fatalf("unexpected library: %+v", nodes)
	}
	for _, id := range []string{sales, sales + "/modules/inherited"} {
		if got := nodes[id].Dependencies; !slices.Equal(got, []diagramDependency{{sdk, sales}}) {
			t.Errorf("expected one grant to the library for %s, got %+v", id, got)
		}
	}
	want := []diagramDependency{{sdk, client}, {sales + "/modules/bankSdk", client}}
	if got := nodes[client].Dependencies; !slices.Equal(got, want) {
		t.Errorf("expected sibling and library, got %+v", got)
	}
	if got := d.dependencyName(d.packages["shop.sales.client"], d.external["com.vendor.bank.sdk"]); got != ".bankSdk" {
		t.Errorf("suggested dependency %q would not select the library by alias", got)
	}
}

func TestNestedKindAndInheritedDependencies(t *testing.T) {
	const source = `basePackage: shop
external:
  vendor.sdk: {kind: service}
modules:
  catalog: {}
  sales:
    allowedDependencies: [catalog, vendor.sdk]
    modules:
      vendor.sdk: {kind: service}
      payment:
        kind: service
        inheritParentDependencies: true
        allowedDependencies: [vendor.sdk]
        modules:
          http: {inheritParentDependencies: true}
      adapter: {allowedDependencies: [.vendor.sdk]}
`
	d, err := Kotlin.ParseDeclaration([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	const sales = "/modules/sales"
	const payment = sales + "/modules/payment"
	want := []diagramDependency{{"/external/vendor.sdk", sales}, {sales + "/modules/vendor.sdk", payment}}
	nodes := make(map[string]diagramModule)
	for _, node := range d.Diagram().Modules {
		nodes[node.ID] = node
	}
	for _, id := range []string{payment, payment + "/modules/http"} {
		if node := nodes[id]; node.Kind != service || !slices.Equal(node.Dependencies, want) {
			t.Errorf("unexpected kind or permissions for %s: %+v", id, node)
		}
	}
	const adapter = sales + "/modules/adapter"
	if got := nodes[adapter].Dependencies; !slices.Equal(got, []diagramDependency{{"/external/vendor.sdk", adapter}}) {
		t.Errorf("expected the external package, got %+v", got)
	}
}
