package modules

import (
	"slices"
	"testing"
)

func TestDiagramUsesResolvedGrantsAndDeclarationParents(t *testing.T) {
	const source = `basePackage: com.shop
compositionRoot: start
modules:
  sales:
    implementationRoot: internal
    flavor: domainComponent
    purpose: Продажи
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
  vendor.pay: {kind: service, flavor: client}
  sales.orders: {kind: shared}
`
	d, err := ParseDeclaration([]byte(source))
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
	d, err := ParseDeclaration([]byte(source))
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
