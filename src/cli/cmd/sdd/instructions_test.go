package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestCommonCommandRoutes(t *testing.T) {
	for _, command := range []string{
		"preflight", "release install-skills", "agent resolve", "agent validate-explorer-assignment",
		"documents check", "documents check-plan", "checkpoint inspect",
		"checkpoint initialize", "checkpoint accept", "checkpoint create",
	} {
		var out, diag bytes.Buffer
		code := run(strings.Fields(command+" --help"), &out, &diag)
		if code != 0 || !strings.Contains(out.String(), "sdd "+command) || diag.Len() != 0 {
			t.Errorf("%s: %d %q %q", command, code, out.String(), diag.String())
		}
	}
}

func TestDomainInstructions(t *testing.T) {
	t.Setenv("PATH", "")
	for command, heading := range map[string]string{
		"agent":       "# Worker coordination",
		"documents":   "# Форматы документов",
		"checkpoint":  "# Git checkpoint operations",
		"skill setup": "# Launch profiles",
	} {
		var out, diag bytes.Buffer
		code := run(strings.Fields(command+" --instructions"), &out, &diag)
		if code != 0 || !strings.HasPrefix(out.String(), heading) || diag.Len() != 0 {
			t.Errorf("%s: %d %q", command, code, diag.String())
		}
	}
	for _, command := range []string{
		"documents --instructions versions", "documents --instructions schema",
		"skill setup --instructions schema", "skill setup --instructions example",
	} {
		var out, diag bytes.Buffer
		if code := run(strings.Fields(command), &out, &diag); code != 0 || !json.Valid(out.Bytes()) || diag.Len() != 0 {
			t.Errorf("%s: %d %q", command, code, diag.String())
		}
	}
	var out, diag bytes.Buffer
	code := run(strings.Fields("agent --instructions sessions architect sessions"), &out, &diag)
	if code != 0 || !strings.HasPrefix(out.String(), "# Role profiles") || strings.Count(out.String(), "# Role profiles") != 1 ||
		!strings.Contains(out.String(), "\n\n# Архитектор") || diag.Len() != 0 {
		t.Fatalf("expected unique topics in requested order: %d %s", code, &diag)
	}
	for _, command := range []string{
		"agent --instructions sessions missing", "agent --instructions ../setup/profiles",
		"documents --instructions format schema", "skill setup --instructions example schema",
	} {
		var out, diag bytes.Buffer
		if code := run(strings.Fields(command), &out, &diag); code == 0 || out.Len() != 0 || diag.Len() == 0 {
			t.Errorf("expected failure without partial output: %s", command)
		}
	}
}
