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
  common: {kind: shared, exports: [api], compositionRoot: wiring}
  bank:
    kind: service
    flavor: client
    exports: [api]
    compositionRoot: wiring
    allowedDependencies: [bankSdk]
    modules:
      http: {allowedDependencies: [logging, org.transport], inheritParentDependencies: true}
  logging: {kind: service}
external:
  com.vendor.sdk: {kind: service, alias: bankSdk, exports: [api]}
  org.money: {kind: shared, exports: [types]}
  org.transport: {kind: service}
`

func TestServiceDependencies(t *testing.T) {
	d, err := Kotlin.ParseDeclaration([]byte(banking))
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

func TestNestedModuleAccess(t *testing.T) {
	const input = `basePackage: shop
modules:
  sales:
    exports: [api]
    implementationRoot: internal
    modules:
      checkout:
        exports: [api]
        modules:
          orders:
            modules:
              submit:
                allowedDependencies: [bank]
                compositionRoot: wiring
                modules:
                  retry: {inheritParentDependencies: true}
              preview: {}
              discounts: {kind: shared, modules: {rules: {}}}
          bank:
            kind: service
            exports: [api]
            modules:
              http: {}
              cache: {kind: shared}
              client: {kind: regular}
          money: {kind: shared, exports: [api], modules: {codec: {}}}
          tax: {kind: shared, allowedDependencies: [money]}
          units: {kind: shared}
      returns: {}
  catalog: {allowedDependencies: [sales]}
`
	d, err := Kotlin.ParseDeclaration([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	const checkout = "sales.internal.checkout."
	for _, tc := range []struct{ from, to, rule string }{
		{checkout + "orders.submit", "bank.api", ""},
		{checkout + "orders.submit.retry", "bank.api", ""},
		{checkout + "orders.submit.wiring", "bank.api", ""},
		{checkout + "orders.preview", "bank.api", "MISSING_DEPENDENCY"},
		{checkout + "orders.submit", "bank.hidden", "TARGET_NOT_EXPORTED"},
		{checkout + "orders.submit", "bank.http", "MODULE_NOT_VISIBLE"},
		{checkout + "orders.submit", "money.api", ""},
		{checkout + "orders.discounts", "money.api", ""},
		{checkout + "orders.discounts.rules", "money.api", ""},
		{checkout + "orders.discounts", "money.hidden", "TARGET_NOT_EXPORTED"},
		{checkout + "orders.discounts", "bank.api", "SHARED_TO_SERVICE"},
		{checkout + "bank.cache", "money.api", ""},
		{checkout + "money.codec", "units", "MISSING_DEPENDENCY"},
		{checkout + "orders.preview", "money.hidden", "TARGET_NOT_EXPORTED"},
		{checkout + "api", "money.api", "EXPORT_TO_INTERNAL"},
		{checkout + "bank.http", "money.api", ""},
		{checkout + "bank.http", "bank.api", ""},
		{checkout + "bank.http", "api", "SERVICE_TO_REGULAR"},
		{checkout + "bank.cache", "bank.api", "SHARED_TO_SERVICE"},
		{checkout + "money.codec", "api", "SHARED_TO_REGULAR"},
		{checkout + "money.codec", "money.api", ""},
		{checkout + "money.codec", "money.hidden", "TARGET_NOT_EXPORTED"},
		{checkout + "bank.client", "bank.cache", ""},
		{checkout + "bank.http", "orders", "SERVICE_TO_REGULAR"},
		{checkout + "bank.client", "orders", "MISSING_DEPENDENCY"},
		{checkout + "money.codec", "orders", "SHARED_TO_REGULAR"},
		{checkout + "units", "money.api", "MISSING_DEPENDENCY"},
		{checkout + "tax", "money.api", ""},
		{"sales.internal.returns", "money.api", "MODULE_NOT_VISIBLE"},
		{"sales.internal.returns", "bank.api", "MODULE_NOT_VISIBLE"},
		{"catalog", "money.api", "MODULE_NOT_VISIBLE"},
		{"catalog", "bank.api", "MODULE_NOT_VISIBLE"},
	} {
		got := d.boundary(d.classify("A", "shop."+tc.from), d.classify("B", "shop."+checkout+tc.to))
		if got == nil && tc.rule != "" || got != nil && got.RuleID != tc.rule {
			t.Errorf("%s → %s: want %q, got %+v", tc.from, tc.to, tc.rule, got)
		}
	}
}

func TestDependencyNamesResolveWithinDeclaringModule(t *testing.T) {
	const input = `basePackage: shop
modules:
  log: {kind: service}
  sales:
    implementationRoot: internal
    modules:
      log: {kind: service}
      orders:
        allowedDependencies: [log]
        modules:
          log: {kind: service}
          submit: {allowedDependencies: [log, .log], inheritParentDependencies: true}
          preview: {allowedDependencies: [.sales.log]}
          retry:
            modules:
              once: {allowedDependencies: [log]}
      audit.v2: {kind: service}
      report:
        modules:
          summary: {allowedDependencies: [.sales.audit.v2]}
  support:
    modules:
      log: {}
      report: {allowedDependencies: [log]}
  catalog: {allowedDependencies: [log]}
`
	d, err := Kotlin.ParseDeclaration([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	const orders = "sales.internal.orders"
	for _, tc := range []struct{ from, to, missing string }{
		{orders, "sales.internal.log", ""},
		{orders, "log", ".log"},
		{orders + ".submit", "log", ""},
		{orders + ".submit", "sales.internal.log", ""},
		{orders + ".submit", orders + ".log", ""},
		{orders + ".preview", "sales.internal.log", ""},
		{orders + ".preview", orders + ".log", "log"},
		{orders + ".retry.once", orders + ".log", ""},
		{orders + ".retry.once", "sales.internal.log", ".sales.log"},
		{"sales.internal.report.summary", "sales.internal.audit.v2", ""},
		{"support.report", "support.log", ""},
		{"support.report", "log", ".log"},
		{"catalog", "log", ""},
	} {
		got := d.boundary(d.classify("A", "shop."+tc.from), d.classify("B", "shop."+tc.to))
		if tc.missing == "" {
			if got != nil {
				t.Errorf("%s → %s: unexpected violation %+v", tc.from, tc.to, got)
			}
			continue
		}
		if got == nil || got.RuleID != "MISSING_DEPENDENCY" || !strings.Contains(got.Message, `"`+tc.missing+`"`) {
			t.Errorf("%s → %s: expected suggestion %q, got %+v", tc.from, tc.to, tc.missing, got)
		}
	}
}

func TestExternalDependencies(t *testing.T) {
	d, err := Kotlin.ParseDeclaration([]byte(banking))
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
	if err != nil || stats != (jvmStatistics{Classes: 4, Dependencies: 10}) || len(issues) != 3 {
		t.Fatalf("issues=%+v stats=%v err=%v", issues, stats, err)
	}
	for i, rule := range []string{"MISSING_DEPENDENCY", "TARGET_NOT_EXPORTED", "TARGET_NOT_EXPORTED"} {
		if issues[i].RuleID != rule || issues[i].Location.Line != i+5 {
			t.Errorf("expected %s at line %d, got %+v", rule, i+5, issues[i])
		}
	}
	if issues[0].TargetModule != "com.vendor.sdk" || issues[0].SourceModule != "sales.payment" ||
		!strings.Contains(issues[0].Message, `"bankSdk"`) ||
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

func TestExternalExportsRespectModuleKind(t *testing.T) {
	d, err := Kotlin.ParseDeclaration([]byte(banking))
	if err != nil {
		t.Fatal(err)
	}
	const input = `sdd-archunit,1
class,Bootstrap,shop.bootstrap
class,Wiring,shop.common.wiring
class,Common,shop.common
class,Main,shop
external,Bootstrap,org.transport.Connection,Bootstrap.kt,1,construct
external,Common,org.money.types.Amount,Common.kt,2,construct
external,Wiring,org.money.types.Amount,Wiring.kt,3,construct
external,Bootstrap,com.vendor.sdk.internal.Token,Bootstrap.kt,4,hidden
external,Wiring,org.money.private.Helper,Wiring.kt,5,hidden
external,Common,com.vendor.sdk.api.Config,Common.kt,6,service
external,Wiring,com.vendor.sdk.api.Config,Wiring.kt,7,service
external,Main,org.transport.Connection,Main.kt,8,startup
end,4,8
`
	issues, _, err := d.checkFacts(strings.NewReader(input))
	want := []string{"TARGET_NOT_EXPORTED", "TARGET_NOT_EXPORTED", "SHARED_TO_SERVICE", "SHARED_TO_SERVICE", "STARTUP_TARGET"}
	if err != nil || len(issues) != len(want) {
		t.Fatalf("issues=%+v err=%v", issues, err)
	}
	for i, rule := range want {
		if issues[i].RuleID != rule || issues[i].Location.Line != i+4 {
			t.Errorf("expected %s at line %d, got %+v", rule, i+4, issues[i])
		}
	}
}

func TestExternalFactsRequireKnownEndpoints(t *testing.T) {
	d, err := Kotlin.ParseDeclaration([]byte(banking))
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range []string{
		"external,Unknown,com.vendor.sdk.api.Request",
		"external,App,com.vendor.sdk2.Request",
		"external,App,bankSdk.api.Request",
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
	_, issues := Kotlin.parseDeclaration([]byte(input))
	if len(issues) != 1 || issues[0].RuleID != "CYCLIC_DEPENDENCY" ||
		!strings.Contains(issues[0].Message, "bank → logging → bank") ||
		issues[0].Location.Pointer != "/modules/logging/modules/audit/allowedDependencies/0" ||
		len(issues[0].Related) != 1 || issues[0].Related[0].Pointer != "/modules/bank/modules/http/allowedDependencies/0" {
		t.Fatalf("missing service cycle: %+v", issues)
	}
}
