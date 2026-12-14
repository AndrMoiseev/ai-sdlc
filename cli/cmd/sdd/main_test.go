package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/AndrMoiseev/ai-sdlc/cli/formats"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/modules"
)

func TestModuleInstructionsExamples(t *testing.T) {
	var out, diagnostics bytes.Buffer
	if code := run([]string{"lint", "kotlin-modules", "--instructions"}, &out, &diagnostics); code != 0 || diagnostics.Len() != 0 {
		t.Fatalf("module instructions: %d, %s", code, &diagnostics)
	}
	if out.String() != formats.ModuleDeclaration {
		t.Fatal("expected the full module declaration reference on stdout")
	}
	blocks := strings.Split(out.String(), "```yaml\n")
	if len(blocks) < 2 {
		t.Fatal("module instructions are missing a modules.yaml example")
	}
	for _, block := range blocks[1:] {
		example, _, closed := strings.Cut(block, "\n```")
		if !closed {
			t.Fatal("unterminated modules.yaml example")
		}
		if _, err := modules.ParseDeclaration([]byte(example)); err != nil {
			t.Fatalf("invalid modules.yaml example: %v", err)
		}
	}
}

func TestSharedCheckStages(t *testing.T) {
	for _, stage := range []string{"documents", "plan"} {
		var out, diagnostics bytes.Buffer
		code := run([]string{"skill", "shared", "check-" + stage, "--change", "!"}, &out, &diagnostics)
		var report struct{ Stage string }
		if code != 1 || json.Unmarshal(out.Bytes(), &report) != nil || report.Stage != stage {
			t.Fatalf("%s: code %d, stdout %s, stderr %s", stage, code, &out, &diagnostics)
		}
	}
}

func TestSpec2Operations(t *testing.T) {
	for _, name := range []string{"append-event", "save-state", "check"} {
		var out, diagnostics bytes.Buffer
		code := run([]string{"skill", "spec2", name, "--help"}, &out, &diagnostics)
		if code != 0 || !strings.Contains(out.String(), "sdd skill spec2 "+name) {
			t.Errorf("%s: %d, stdout %s, stderr %s", name, code, &out, &diagnostics)
		}
	}
}

func TestApplyHelpMatchesDispatch(t *testing.T) {
	var out, diagnostics bytes.Buffer
	if code := run([]string{"skill", "apply", "help"}, &out, &diagnostics); code != 0 {
		t.Fatalf("help: %d, %s", code, &diagnostics)
	}
	var catalogue struct{ Result struct{ Operations []string } }
	if err := json.Unmarshal(out.Bytes(), &catalogue); err != nil || len(catalogue.Result.Operations) == 0 {
		t.Fatalf("invalid catalogue: %s", &out)
	}
	for _, name := range catalogue.Result.Operations {
		out.Reset()
		diagnostics.Reset()
		code := run([]string{"skill", "apply", name, "--help"}, &out, &diagnostics)
		if code != 0 || !strings.Contains(out.String(), "sdd skill apply "+name) {
			t.Errorf("%s: %d, stdout %s, stderr %s", name, code, &out, &diagnostics)
		}
	}
}
