package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestPresentationInstructions(t *testing.T) {
	request := func(args ...string) string {
		t.Helper()
		var out, diagnostics bytes.Buffer
		if code := run(append([]string{"presentation"}, args...), &out, &diagnostics); code != 0 || diagnostics.Len() > 0 || out.Len() == 0 {
			t.Fatalf("%v: %d, %s", args, code, &diagnostics)
		}
		return out.String()
	}
	t.Setenv("PATH", "")
	overview := request("--instructions")
	if overview != request("--instructions", "overview") || !strings.Contains(overview, "presentation.json") {
		t.Fatal("expected the overview and a first deck")
	}
	states, diagram := request("--instructions", "states"), request("--instructions", "map")
	if actual := request("--instructions", "states", "map", "states"); actual != states+"\n"+diagram {
		t.Fatal("expected only the requested topics, in request order, once each")
	}
	if strings.Contains(overview, states) || strings.Contains(overview, diagram) || !strings.Contains(request("--help"), "sequence") {
		t.Fatal("expected progressive disclosure and topic discovery")
	}
	for _, topic := range []string{"decisionTable", "comparisonMatrix", "code", "diff", "entityDiagram", "reveal"} {
		if !strings.Contains(overview, "`"+topic+"`") || !strings.HasPrefix(request("--instructions", topic), "# "+topic+" ") {
			t.Fatalf("missing presentation topic %q", topic)
		}
	}
}

func TestPresentationUsage(t *testing.T) {
	for _, args := range [][]string{
		{}, {"open"}, {"check", "other.json"}, {"--instructions", "map", "unknown"}, {"--instructions", "../overview"},
	} {
		var out, diagnostics bytes.Buffer
		if code := run(append([]string{"presentation"}, args...), &out, &diagnostics); code != 2 || out.Len() != 0 || diagnostics.Len() == 0 {
			t.Errorf("%v: status %d, stdout %s, diagnostics %s", args, code, &out, &diagnostics)
		}
	}
}
