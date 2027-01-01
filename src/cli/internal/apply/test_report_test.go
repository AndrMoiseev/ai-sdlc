package apply

import (
	"slices"
	"strings"
	"testing"
)

func TestParseTestReport(t *testing.T) {
	const goEvents = `{"Action":"start","Package":"cart"}
{"Action":"run","Package":"cart","Test":"TestTotal"}
{"Action":"start","Package":"tax"}
{"Action":"run","Package":"cart","Test":"TestTotal/round"}
{"Action":"pause","Package":"cart","Test":"TestTotal/round"}
{"Action":"run","Package":"tax","Test":"TestTotal"}
{"Action":"attr","Package":"tax","Test":"TestTotal","Key":"x","Value":"y"}
{"Action":"skip","Package":"tax","Test":"TestTotal"}
{"Action":"pass","Package":"tax"}
{"Action":"cont","Package":"cart","Test":"TestTotal/round"}
{"Action":"output","Package":"cart","Test":"TestTotal/round","Output":"total 12"}
{"Action":"pass","Package":"cart","Test":"TestTotal/round"}
{"Action":"run","Package":"cart","Test":"TestTotal/empty"}
{"Action":"fail","Package":"cart","Test":"TestTotal/empty"}
{"Action":"fail","Package":"cart","Test":"TestTotal"}
{"Action":"fail","Package":"cart"}
{"Action":"start","Package":"cmd"}
{"Action":"skip","Package":"cmd"}
`
	const xmlCases = `<?xml version="1.0" encoding="UTF-8"?>
<testsuites tests="5" failures="1" errors="1" skipped="1">
  <testsuite name="pytest">
    <testcase classname="cart" name="test_total[round]"><properties/></testcase>
    <testcase classname="cart" name="test_total[empty]"><failure>wrong</failure></testcase>
    <testcase classname="cart" name="test_limit"><skipped type="pytest.xfail"/></testcase>
    <testcase classname="cart" name="test_setup"><error message="setup"/></testcase>
  </testsuite>
  <testsuite name="tax" tests="1" failures="0">
    <testcase name="total &amp; tax"><flakyFailure/><flakyFailure/></testcase>
    <system-out>log</system-out>
  </testsuite>
</testsuites>`
	for _, tc := range []struct {
		format string
		data   string
		want   []testResult
	}{
		{"go-json", goEvents, []testResult{
			{"cart", "TestTotal/empty", "failed"},
			{"cart", "TestTotal/round", "passed"},
			{"tax", "TestTotal", "skipped"},
		}},
		{"go-json", `{"Package":"cart","Action":"start"}
{"Package":"cart","Action":"run","Test":"TestTotal"}
{"Package":"cart","Action":"run","Test":"TestTotal/empty"}
{"Package":"cart","Action":"skip","Test":"TestTotal/empty"}
{"Package":"cart","Action":"pass","Test":"TestTotal"}
{"Package":"cart","Action":"pass"}`, []testResult{{"cart", "TestTotal/empty", "skipped"}}},
		{"junit-xml", xmlCases, []testResult{
			{"cart", "test_limit", "skipped"},
			{"cart", "test_setup", "error"},
			{"cart", "test_total[empty]", "failed"},
			{"cart", "test_total[round]", "passed"},
			{"tax", "total & tax", "flaky"},
		}},
		{"junit-xml", `<testsuite name="cart"><testcase name="zero"><skipped/></testcase></testsuite>`, []testResult{{"cart", "zero", "skipped"}}},
		{"sdd-json", `{"tests":[{"suite":"cart","test":"limit","outcome":"passed"}]}`, []testResult{{"cart", "limit", "passed"}}},
	} {
		got, err := parseTestReport(tc.format, []byte(tc.data))
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %+v, %v, want %+v", tc.format, got, err, tc.want)
		}
	}
}

func TestParseTestReportRejectsPartialEvidence(t *testing.T) {
	const goStart = `{"Package":"pkg","Action":"start"}
{"Package":"pkg","Action":"run","Test":"T"}
`
	const goEnd = `{"Package":"pkg","Action":"pass","Test":"T"}
{"Package":"pkg","Action":"pass"}`
	const junit = `<testsuite name="s"><testcase name="t"/></testsuite>`
	const record = `{"suite":"s","test":"t","outcome":"passed"}`
	const adapter = `{"tests":[` + record + `]}`
	for _, tc := range []struct{ format, data string }{
		{"other", adapter},
		{"sdd-json", `{"tests":[]}`},
		{"sdd-json", adapter + adapter},
		{"sdd-json", `{"tests":[` + record + `,` + record + `]}`},
		{"sdd-json", strings.Replace(adapter, `"passed"`, `"failed","outcome":"passed"`, 1)},
		{"sdd-json", strings.Replace(adapter, `"passed"`, `"ok"`, 1)},
		{"sdd-json", strings.Replace(adapter, `"s"`, `" "`, 1)},
		{"sdd-json", strings.Replace(adapter, `"suite"`, `"Suite"`, 1)},
		{"sdd-json", strings.Replace(adapter, `"suite"`, `"extra":true,"suite"`, 1)},
		{"go-json", goStart},
		{"go-json", `{"Package":"pkg","Action":"start"}
{"Package":"pkg","Action":"pass"}`},
		{"go-json", goEnd},
		{"go-json", goStart + `{"Package":"pkg","Action":"pass"}`},
		{"go-json", goStart + strings.Replace(goEnd, "pass", "fail", 1)},
		{"go-json", goStart + goEnd + "\n" + goStart + goEnd},
		{"go-json", goStart + goEnd + "\n" + `{"Action":"start","Package":"missing"}`},
		{"go-json", goStart + goEnd + "\n" + `{"Action":"build-fail","ImportPath":"pkg"}`},
		{"go-json", goStart + strings.ReplaceAll(goEnd, `"pass"`, `"fail","FailedBuild":"pkg"`)},
		{"go-json", goStart + strings.Replace(goEnd, `"pass"`, `"fail","Action":"pass"`, 1)},
		{"go-json", goStart + goEnd + "\n{"},
		{"go-json", goStart + `{"Action":"output","Package":"pkg","Output":"ok  \tpkg\t(cached)\n"}` + "\n" + goEnd},
		{"go-json", goStart + `{"Action":"output","Package":"pkg","Output":"panic: missing"}` + "\n" + strings.ReplaceAll(goEnd, "pass", "fail")},
		{"junit-xml", `<testsuite name="s"/>`},
		{"junit-xml", junit + junit},
		{"junit-xml", junit + "trailing"},
		{"junit-xml", strings.TrimSuffix(junit, "</testsuite>")},
		{"junit-xml", strings.Replace(junit, "testsuite ", `testsuite tests="2" `, 1)},
		{"junit-xml", strings.Replace(junit, "/>", "><error/><failure/></testcase>", 1)},
		{"junit-xml", strings.Replace(junit, "/>", "><ignored/></testcase>", 1)},
		{"junit-xml", strings.Replace(junit, "/>", ` name="u"/>`, 1)},
		{"junit-xml", strings.Replace(junit, "/>", `/><testcase name="t"/>`, 1)},
		{"junit-xml", `<!DOCTYPE testsuite>` + junit},
	} {
		if got, err := parseTestReport(tc.format, []byte(tc.data)); err == nil || got != nil {
			t.Errorf("%s: accepted incomplete or malformed data %s: results %+v, error %v", tc.format, tc.data, got, err)
		}
	}
}
