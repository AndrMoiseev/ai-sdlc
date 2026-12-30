package apply

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestReportCommandEnvironment(t *testing.T) {
	got := withoutGitEnvironment([]string{"GIT_WORK_TREE=/original", "PWD=/copy", "PATH=/bin", "GIT_INDEX_FILE=/original/index"})
	if !slices.Equal(got, []string{"PWD=/copy", "PATH=/bin"}) {
		t.Fatal(got)
	}
}

func TestCheckReportContract(t *testing.T) {
	cmd := checkCommand{Argv: []string{"check"}, Cwd: ".", Conditions: []string{}, Success: map[string]json.RawMessage{}}
	list := checkList{Sources: []string{"CI"}, Scope: "all", Commands: []checkCommand{cmd}}
	for _, format := range []string{"go-json", "junit-xml", "sdd-json", "", "text"} {
		list.Commands[0].Report = &testReport{Format: format, Compare: true}
		valid := format != "" && format != "text"
		if err := list.validate(); valid != (err == nil) {
			t.Errorf("format %q: %v", format, err)
		}
	}
	list.Commands[0].Report = &testReport{Format: "sdd-json"}
	list.Commands[0].Success["result"] = encode(true)
	if list.validate() == nil {
		t.Error("accepted multiple ways to interpret stdout")
	}
}

func TestCaptureCompleteReport(t *testing.T) {
	report := testReport{Format: "sdd-json"}
	payload := []byte(`{"tests":[{"suite":"billing","test":"total","outcome":"passed"}]}`)
	output := capture{limit: len(payload), complete: true}
	output.Write(payload)
	tests, err := report.read(context.Background(), output, reportDirectory{})
	if err != nil || len(tests) != 1 || tests[0].Test != "total" {
		t.Fatal(tests, err)
	}
	output.Write([]byte(" "))
	output.Write(payload)
	if _, err := report.read(context.Background(), output, reportDirectory{}); err == nil {
		t.Fatal("accepted incomplete output ending in valid JSON")
	}
}

func TestCollectJUnitReports(t *testing.T) {
	start := time.Unix(42, 0)
	report := func(name string) *fstest.MapFile {
		return &fstest.MapFile{ModTime: start, Data: []byte(`<testsuite name="orders" tests="1"><testcase classname="orders" name="` + name + `"/></testsuite>`)}
	}
	files := fstest.MapFS{"first.xml": report("create"), "other/second.xml": report("cancel"), "output.log": {}}
	tests, err := readJUnitReports(context.Background(), files, start)
	if err != nil || len(tests) != 2 || tests[0].Test != "create" || tests[1].Test != "cancel" {
		t.Fatal(tests, err)
	}
	stale := report("previous")
	stale.ModTime = start.Add(-time.Second)
	for label, extra := range map[string]*fstest.MapFile{
		"ambiguous": report("create"),
		"stale":     stale,
		"symlink":   {Mode: fs.ModeSymlink, Data: []byte("first.xml")},
		"pipe":      {Mode: fs.ModeNamedPipe},
		"malformed": {ModTime: start, Data: []byte("<testsuite>")},
	} {
		files["other/third.xml"] = extra
		if rows, err := readJUnitReports(context.Background(), files, start); err == nil || len(rows) != 0 {
			t.Errorf("%s report gave partial results: %v, %v", label, rows, err)
		}
	}
	if _, err := readJUnitReports(context.Background(), fstest.MapFS{}, start); err == nil {
		t.Fatal("accepted missing reports")
	}
}

func TestReportOutcomeAndJournal(t *testing.T) {
	for _, tc := range []struct {
		outcome string
		wantOK  bool
	}{
		{"passed", true}, {"skipped", true}, {"flaky", false}, {"failed", false}, {"error", false},
	} {
		results := []testResult{
			{Suite: "orders", Test: "create", Outcome: "passed"},
			{Suite: "orders", Test: "cancel", Outcome: tc.outcome},
		}
		var r commandResult
		err := r.recordTests(results, nil)
		if (err == nil) != tc.wantOK || r.ReportError != "" || len(r.Tests) != 2 || r.Tests[1].Outcome != tc.outcome {
			t.Errorf("outcome %s: %v, %v", tc.outcome, r, err)
		}
		if strings.Contains(string(encode(r)), "orders") {
			t.Errorf("journal includes the complete report: %s", encode(r))
		}
	}
	var skipped commandResult
	if skipped.recordTests([]testResult{{Suite: "orders", Test: "cancel", Outcome: "skipped"}}, nil) == nil || skipped.ReportError != "" {
		t.Fatal("an all-skipped suite is valid but cannot pass")
	}
	var malformed commandResult
	if malformed.recordTests(nil, errors.New(strings.Repeat("failure", 512))) == nil || len(malformed.ReportError) == 0 || len(malformed.ReportError) > 512 {
		t.Fatal("invalid report needs a bounded diagnostic")
	}
}
