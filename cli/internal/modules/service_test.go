package modules

import (
	"strings"
	"testing"
)

const banking = `basePackage: shop
compositionRoot: bootstrap
modules:
  sales:
    exports: [api]
    implementationRoot: internal
    modules:
      payment:
        flavor: applicationLogic
        allowedDependencies: [bank]
        modules:
          inherited: {inheritParentDependencies: true}
          private: {}
      other: {flavor: adapter}
  common: {kind: shared, exports: [api]}
  bank:
    kind: service
    flavor: client
    exports: [api]
    compositionRoot: wiring
    allowedDependencies: [com.vendor.sdk]
    modules:
      http: {allowedDependencies: [logging, org.transport], inheritParentDependencies: true}
  logging: {kind: service}
external:
  com.vendor.sdk: {kind: service, exports: [api]}
  org.money: {kind: shared, exports: [types]}
  org.transport: {kind: service}
`

func TestServiceDependencies(t *testing.T) {
	d, err := ParseDeclaration([]byte(banking))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ from, to, rule string }{
		{"sales.internal.payment", "bank.api", ""},
		{"sales.internal.payment.inherited", "bank.api", ""},
		{"sales.internal.payment.private", "bank.api", "MISSING_DEPENDENCY"},
		{"sales.internal.other", "bank.api", "MISSING_DEPENDENCY"},
		{"sales.internal.payment", "bank.hidden", "TARGET_NOT_EXPORTED"},
		{"sales.internal.payment", "bank.http", "MODULE_NOT_VISIBLE"},
		{"sales.internal.payment", "bank.wiring", "COMPOSITION_ROOT_ACCESS"},
		{"bank.http", "logging", ""},
		{"bank", "logging", "MISSING_DEPENDENCY"},
		{"bank.http", "common.api", ""},
		{"bank", "common.hidden", "TARGET_NOT_EXPORTED"},
		{"bank.http", "sales.api", "SERVICE_TO_REGULAR"},
		{"bank.wiring", "sales.api", "SERVICE_TO_REGULAR"},
	} {
		got := d.boundary(d.classify("A", "shop."+tc.from), d.classify("B", "shop."+tc.to))
		if got == nil && tc.rule != "" || got != nil && got.RuleID != tc.rule {
			t.Errorf("%s → %s: want %q, got %+v", tc.from, tc.to, tc.rule, got)
		}
	}
}

func TestExternalDependencies(t *testing.T) {
	d, err := ParseDeclaration([]byte(banking))
	if err != nil {
		t.Fatal(err)
	}
	const input = `sdd-archunit,1
class,Client,shop.bank.http
class,Wiring,shop.bank.wiring
class,Adapter,shop.sales.internal.payment
class,Bootstrap,shop.bootstrap
dependency,Wiring,Client,Wiring.kt,3,wire
external,Client,com.vendor.sdk.api.v2.Request,Client.kt,1,call
external,Client,org.transport.Connection,Client.kt,2,local permission
external,Wiring,com.vendor.sdk.api.Config,Wiring.kt,2,config
external,Client,org.money.types.Amount,Client.kt,3,signature
external,Adapter,org.money.types.Amount,Adapter.kt,4,signature
external,Adapter,com.vendor.sdk.api.Request,Adapter.kt,5,direct SDK call
external,Client,com.vendor.sdk.internal.Token,Client.kt,6,hidden
external,Adapter,org.money.private.Helper,Adapter.kt,7,hidden
external,Bootstrap,com.vendor.sdk.api.Config,Bootstrap.kt,8,config
end,4,10
`
	issues, stats, err := d.checkFacts(strings.NewReader(input))
	if err != nil || stats != (statistics{Classes: 4, Dependencies: 10}) || len(issues) != 4 {
		t.Fatalf("issues=%+v stats=%v err=%v", issues, stats, err)
	}
	for i, rule := range []string{"MISSING_DEPENDENCY", "TARGET_NOT_EXPORTED", "TARGET_NOT_EXPORTED", "MISSING_DEPENDENCY"} {
		if issues[i].RuleID != rule || issues[i].Location.Line != i+5 {
			t.Errorf("expected %s at line %d, got %+v", rule, i+5, issues[i])
		}
	}
	if issues[0].TargetModule != "com.vendor.sdk" || issues[0].SourceModule != "sales.payment" ||
		len(issues[0].Related) != 2 || len(issues[1].Related) != 2 ||
		issues[0].Related[1].Pointer != "/external/com.vendor.sdk" ||
		issues[1].Related[0].Pointer != "/external/com.vendor.sdk/exports" ||
		issues[1].Related[1].Pointer != "/modules/bank/allowedDependencies/0" {
		t.Fatalf("incorrect module name or YAML position: %+v", issues)
	}
	report, err := DependencyReport([]byte(input))
	if err != nil || string(report) != "from,to\nWiring,Client\n" || d.PackagePath("com.vendor.sdk.api") != nil {
		t.Fatalf("external class in the application audit: %q, %v", report, err)
	}
	for _, path := range d.ModulePaths() {
		if len(path) == 0 || d.external[path[0]] != nil {
			t.Errorf("unexpected module in the application audit: %v", path)
		}
	}
}

func TestExternalFactsRequireKnownEndpoints(t *testing.T) {
	d, err := ParseDeclaration([]byte(banking))
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range []string{
		"external,Unknown,com.vendor.sdk.api.Request",
		"external,App,com.vendor.sdk2.Request",
		"external,App,Request",
		"external,App,shop.bank.Client",
		"dependency,App,com.vendor.sdk.api.Request",
	} {
		input := "sdd-archunit,1\nclass,App,shop.sales\nclass,shop.bank.Client,shop.bank\n" + edge + ",Test.kt,5,call\nend,2,1\n"
		if _, _, err := d.checkFacts(strings.NewReader(input)); err == nil {
			t.Errorf("accepted malformed edge %q", edge)
		}
	}
}

func TestDeclaredCycleThroughNestedServiceConsumers(t *testing.T) {
	const input = `basePackage: shop
modules:
  bank:
    kind: service
    modules:
      http: {allowedDependencies: [logging]}
  logging:
    kind: service
    modules:
      audit: {allowedDependencies: [bank]}
`
	_, issues := parseDeclaration([]byte(input))
	if len(issues) != 1 || issues[0].RuleID != "CYCLIC_DEPENDENCY" ||
		!strings.Contains(issues[0].Message, "bank → logging → bank") ||
		issues[0].Location.Pointer != "/modules/logging/modules/audit/allowedDependencies/0" ||
		len(issues[0].Related) != 1 || issues[0].Related[0].Pointer != "/modules/bank/modules/http/allowedDependencies/0" {
		t.Fatalf("missing service cycle: %+v", issues)
	}
}
