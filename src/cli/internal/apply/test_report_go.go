package apply

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type goTestPackage struct {
	tests map[string]string
	done  bool
}

// go test -json interleaves package streams. A package's pass or fail is
// an aggregate, never an observation about any particular named test.
func goTestReport(data []byte) ([]testResult, error) {
	packages := make(map[string]*goTestPackage)
	var tests []testResult
	for len(data) > 0 {
		var line []byte
		line, data, _ = bytes.Cut(data, []byte("\n"))
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		event, err := canonicalOutput(line)
		if err != nil {
			return nil, err
		}
		var action, pkg, name, output string
		for field, dst := range map[string]*string{"Action": &action, "Package": &pkg, "Test": &name, "Output": &output} {
			if raw, ok := event[field]; ok && (raw[0] != '"' || json.Unmarshal(raw, dst) != nil) {
				return nil, fmt.Errorf("expected string for %s", field)
			}
		}
		if action == "build-fail" || event["FailedBuild"] != nil {
			return nil, errors.New("Go build failed")
		}
		if action == "build-output" {
			continue
		}
		p := packages[pkg]
		if action == "start" && !blank(pkg) && p == nil && name == "" {
			packages[pkg] = &goTestPackage{tests: make(map[string]string)}
			continue
		}
		if p == nil || p.done {
			return nil, fmt.Errorf("unexpected %q outside active package %q", action, pkg)
		}
		if action == "output" {
			if strings.HasPrefix(output, "panic:") || strings.HasPrefix(output, "fatal error:") {
				return nil, fmt.Errorf("Go runtime failure in %q", pkg)
			}
			if name == "" && strings.HasPrefix(output, "ok ") && strings.Contains(output, "(cached)") {
				return nil, fmt.Errorf("cached results for %q, use go test -count=1", pkg)
			}
			continue
		}
		if name == "" {
			results, err := p.finish(pkg, action)
			if err != nil {
				return nil, err
			}
			tests = append(tests, results...)
			p.done = true
			continue
		}
		state := p.tests[name]
		switch {
		case action == "attr" && state == "run":
			continue
		case action == "run" && state == "", action == "cont" && state == "pause":
			p.tests[name] = "run"
		case action == "pause" && state == "run":
			p.tests[name] = "pause"
		case action == "pass" && state == "run":
			p.tests[name] = "passed"
		case action == "fail" && state == "run":
			p.tests[name] = "failed"
		case action == "skip" && state == "run":
			p.tests[name] = "skipped"
		default:
			return nil, fmt.Errorf("unexpected %q for %q in %q", action, name, pkg)
		}
	}
	for pkg, p := range packages {
		if !p.done {
			return nil, fmt.Errorf("missing final result for package %q", pkg)
		}
	}
	return tests, nil
}

func (p *goTestPackage) finish(pkg, action string) ([]testResult, error) {
	// A parent can pass even when every subtest was skipped, or fail
	// solely because one subtest failed. Keep the individual cases.
	parents := map[string]bool{}
	failed := false
	for name, outcome := range p.tests {
		if outcome == "run" || outcome == "pause" {
			return nil, fmt.Errorf("unfinished test %q in %q", name, pkg)
		}
		failed = failed || outcome == "failed"
		for i, r := range name {
			if r == '/' {
				parent := name[:i]
				if _, ok := p.tests[parent]; ok {
					parents[parent] = parents[parent] || outcome == "failed"
				}
			}
		}
	}
	if action == "skip" && len(p.tests) == 0 {
		return nil, nil
	}
	if action != "pass" && action != "fail" || (action == "fail") != failed {
		return nil, fmt.Errorf("inconsistent package result %q for %q", action, pkg)
	}
	var results []testResult
	for name, outcome := range p.tests {
		if childFailed, parent := parents[name]; parent {
			if (outcome == "failed") != childFailed {
				return nil, fmt.Errorf("inconsistent subtest results for %q in %q", name, pkg)
			}
			continue
		}
		results = append(results, testResult{pkg, name, outcome})
	}
	return results, nil
}
