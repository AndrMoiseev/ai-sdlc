package apply

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
)

// Compare any counters supplied by the writer to the actual cases. The
// enclosing suites may include nested suites, so record the counts on entry.
type junitSuite struct {
	name   string
	counts map[string]int
}

func junitTestReport(data []byte) ([]testResult, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	var results []testResult
	var stack []junitSuite
	counts := map[string]int{"tests": 0, "failures": 0, "errors": 0, "skipped": 0}
	closed := false
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return results, nil
		}
		if err != nil {
			return nil, err
		}
		switch token := tok.(type) {
		case xml.Directive:
			return nil, errors.New("unsupported XML directive")
		case xml.CharData:
			if len(bytes.TrimSpace(token)) != 0 {
				return nil, errors.New("unexpected text outside JUnit case")
			}
		case xml.StartElement:
			tag := token.Name.Local
			if closed || len(stack) == 0 && tag != "testsuite" && tag != "testsuites" {
				return nil, errors.New("expected one testsuite or testsuites document")
			}
			seen := map[string]bool{}
			for _, a := range token.Attr {
				if seen[a.Name.Local] {
					return nil, fmt.Errorf("duplicate JUnit attribute %q", a.Name.Local)
				}
				seen[a.Name.Local] = true
			}
			var suiteName string
			if len(stack) > 0 {
				suiteName = stack[len(stack)-1].name
			}
			switch tag {
			case "testsuite", "testsuites":
				suite := junitSuite{suiteName, map[string]int{}}
				for _, a := range token.Attr {
					key := a.Name.Local
					if key == "name" && !blank(a.Value) {
						suite.name = a.Value
					}
					if n, ok := counts[key]; ok {
						expected, err := strconv.Atoi(a.Value)
						if err != nil || expected < 0 {
							return nil, fmt.Errorf("invalid JUnit %s count", key)
						}
						suite.counts[key] = n + expected
					}
				}
				stack = append(stack, suite)
			case "testcase":
				r, err := junitCaseResult(d, token, suiteName)
				if err != nil {
					return nil, err
				}
				results = append(results, r)
				counts["tests"]++
				switch r.Outcome {
				case "failed":
					counts["failures"]++
				case "error":
					counts["errors"]++
				case "skipped":
					counts["skipped"]++
				}
			case "properties", "system-out", "system-err":
				if err := d.Skip(); err != nil {
					return nil, err
				}
			default:
				return nil, fmt.Errorf("unsupported JUnit element %q", tag)
			}
		case xml.EndElement:
			suite := stack[len(stack)-1]
			for key, expected := range suite.counts {
				if counts[key] != expected {
					return nil, fmt.Errorf("inconsistent %s count in JUnit suite %q", key, suite.name)
				}
			}
			stack = stack[:len(stack)-1]
			closed = len(stack) == 0
		}
	}
}

func junitCaseResult(d *xml.Decoder, start xml.StartElement, suite string) (testResult, error) {
	var item struct {
		Class  string                       `xml:"classname,attr"`
		Name   string                       `xml:"name,attr"`
		Status string                       `xml:"status,attr"`
		Tags   []struct{ XMLName xml.Name } `xml:",any"`
	}
	if err := d.DecodeElement(&item, &start); err != nil {
		return testResult{}, err
	}
	if !blank(item.Class) {
		suite = item.Class
	}
	r := testResult{suite, item.Name, "passed"}
	for _, tag := range item.Tags {
		var outcome string
		switch tag.XMLName.Local {
		case "failure":
			outcome = "failed"
		case "error":
			outcome = "error"
		case "skipped":
			outcome = "skipped"
		case "flakyFailure", "flakyError":
			outcome = "flaky"
		case "properties", "system-out", "system-err":
			continue
		default:
			return testResult{}, fmt.Errorf("unsupported JUnit case element %q", tag.XMLName.Local)
		}
		if r.Outcome != "passed" && outcome != r.Outcome {
			return testResult{}, fmt.Errorf("conflicting outcomes for %q", item.Name)
		}
		r.Outcome = outcome
	}
	if item.Status != "" && item.Status != "run" && item.Status != r.Outcome {
		return testResult{}, fmt.Errorf("ambiguous JUnit status %q", item.Status)
	}
	return r, nil
}
