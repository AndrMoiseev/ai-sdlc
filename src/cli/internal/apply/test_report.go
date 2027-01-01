package apply

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"
)

type testResult struct {
	Suite   string `json:"suite"`
	Test    string `json:"test"`
	Outcome string `json:"outcome"`
}

// Never expose a valid-looking subset of an incomplete or ambiguous report.
func parseTestReport(format string, data []byte) ([]testResult, error) {
	if !utf8.Valid(data) {
		return nil, errors.New("test report is not UTF-8")
	}
	var tests []testResult
	var err error
	switch format {
	case "go-json":
		tests, err = goTestReport(data)
	case "junit-xml":
		tests, err = junitTestReport(data)
	case "sdd-json":
		var raw []byte
		if raw, err = canonical(data); err == nil {
			report, decodeErr := decode[struct {
				Tests []testResult `json:"tests"`
			}](raw)
			tests, err = report.Tests, decodeErr
		}
	default:
		return nil, fmt.Errorf("unknown test report format %q", format)
	}
	if err != nil {
		return nil, fmt.Errorf("invalid %s report: %w", format, err)
	}
	if len(tests) == 0 {
		return nil, errors.New("test report contains no tests")
	}
	slices.SortFunc(tests, func(a, b testResult) int {
		return cmp.Or(cmp.Compare(a.Suite, b.Suite), cmp.Compare(a.Test, b.Test))
	})
	for i, r := range tests {
		if blank(r.Suite) || blank(r.Test) {
			return nil, errors.New("test result requires suite and test")
		}
		if i > 0 && tests[i-1].Suite == r.Suite && tests[i-1].Test == r.Test {
			return nil, fmt.Errorf("duplicate result for %q in %q", r.Test, r.Suite)
		}
		switch r.Outcome {
		case "passed", "failed", "skipped", "error", "flaky":
		default:
			return nil, fmt.Errorf("invalid outcome %q for %q in %q", r.Outcome, r.Test, r.Suite)
		}
	}
	return tests, nil
}
