package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/formats"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/modules"
)

func TestHookCommands(t *testing.T) {
	for _, op := range []string{"codex", "status", "install", "uninstall"} {
		var out, diagnostics bytes.Buffer
		if code := run([]string{"hook", op, "--help"}, &out, &diagnostics); code != 0 ||
			!strings.Contains(out.String(), "sdd hook "+op+" ") || diagnostics.Len() > 0 {
			t.Fatalf("%s: %d %s %s", op, code, &out, &diagnostics)
		}
	}
	for _, args := range []string{"install", "uninstall", "status other", "install other", "status codex extra", "uninstall codex --if-present"} {
		var out, diagnostics bytes.Buffer
		if code := run(strings.Fields("hook "+args), &out, &diagnostics); code != 2 || out.Len() != 0 {
			t.Fatalf("%s: %d %s %s", args, code, &out, &diagnostics)
		}
	}
}

func TestHerdrCommands(t *testing.T) {
	var out, diagnostics bytes.Buffer
	if code := run([]string{"herdr", "--help"}, &out, &diagnostics); code != 0 ||
		out.String() != "Usage: sdd herdr <feedback|install|status|uninstall>\n" || diagnostics.Len() > 0 {
		t.Fatalf("help: %d %s %s", code, &out, &diagnostics)
	}
	out.Reset()
	if code := run([]string{"herdr", "feedback", "--help"}, &out, &diagnostics); code != 0 ||
		!strings.Contains(out.String(), "prepare [FILE]") || !strings.Contains(out.String(), "publish") {
		t.Fatalf("feedback: %d %s %s", code, &out, &diagnostics)
	}
	for _, name := range []string{"install", "status", "uninstall"} {
		out.Reset()
		if code := run([]string{"herdr", name, "--help"}, &out, &diagnostics); code != 0 ||
			out.String() != "Usage: sdd herdr "+name+"\n" || diagnostics.Len() > 0 {
			t.Fatalf("%s: %d %s %s", name, code, &out, &diagnostics)
		}
	}
}

func TestModulesUsage(t *testing.T) {
	for _, stack := range []string{"java", "kotlin", "go", "python"} {
		for _, command := range []string{"read", "open", "lint"} {
			var out, diagnostics bytes.Buffer
			if code := run([]string{"modules", stack, command, "--help"}, &out, &diagnostics); code != 0 ||
				!strings.Contains(out.String(), "sdd modules "+stack+" "+command) || !strings.Contains(out.String(), "modules.yaml") {
				t.Fatalf("%s: %d %s %s", command, code, &out, &diagnostics)
			}
			if strings.Contains(out.String(), "gradle-project") != ((stack == "java" || stack == "kotlin") && command == "lint") {
				t.Errorf("unexpected Gradle option for %s %s: %s", stack, command, &out)
			}
			if code := run([]string{"modules", stack, command, "--file", "other.yaml"}, &out, &diagnostics); code != 2 {
				t.Fatalf("%s accepted a different file: %d", command, code)
			}
		}
	}
}

func TestInterviewInstructions(t *testing.T) {
	const usage = "Usage: sdd interview --instructions\n"
	if strings.TrimSpace(formats.InterviewInstructions) == "" {
		t.Fatal("missing interview instructions")
	}
	for _, test := range []struct {
		args        []string
		code        int
		out, stderr string
	}{
		{[]string{"--instructions"}, 0, formats.InterviewInstructions, ""},
		{[]string{"--help"}, 0, usage, ""},
		{[]string{"-h"}, 0, usage, ""},
		{nil, 2, "", usage},
		{[]string{"start"}, 2, "", usage},
		{[]string{"--instructions", "extra"}, 2, "", usage},
	} {
		var out, diagnostics bytes.Buffer
		code := run(append([]string{"interview"}, test.args...), &out, &diagnostics)
		if code != test.code || out.String() != test.out || diagnostics.String() != test.stderr {
			t.Errorf("interview %q: code %d, stdout %q, stderr %q", test.args, code, &out, &diagnostics)
		}
	}
}

func TestModuleInstructionsExamples(t *testing.T) {
	for stack, reference := range map[modules.Stack]string{
		modules.Java:   formats.JavaModuleDeclaration,
		modules.Kotlin: formats.KotlinModuleDeclaration,
		modules.Go:     formats.GoModuleDeclaration,
		modules.Python: formats.PythonModuleDeclaration,
	} {
		t.Run(string(stack), func(t *testing.T) {
			var out, diagnostics bytes.Buffer
			if code := run([]string{"modules", string(stack), "--instructions"}, &out, &diagnostics); code != 0 || diagnostics.Len() != 0 {
				t.Fatalf("module instructions: %d, %s", code, &diagnostics)
			}
			if out.String() != reference || !strings.Contains(reference, "### Флейвор модуля") || !strings.Contains(reference, "### Виды модулей") {
				t.Fatal("expected the full module declaration reference on stdout")
			}
			if !strings.Contains(reference, "sdd modules "+string(stack)+" --instructions") || strings.Contains(reference, "sdd modules <стек>") {
				t.Fatalf("expected commands for %s in the reference", stack)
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
				declaration, err := stack.ParseDeclaration([]byte(example))
				if err != nil {
					t.Fatalf("invalid modules.yaml example: %v", err)
				}
				if len(declaration.Warnings) != 0 {
					t.Fatalf("unknown fields in modules.yaml example: %+v", declaration.Warnings)
				}
				if actual := declaration.Diagram().Stack; actual != stack {
					t.Errorf("diagram stack: got %s, want %s", actual, stack)
				}
			}
		})
	}
}

func TestDocumentCheckStages(t *testing.T) {
	for command, stage := range map[string]string{"check": "documents", "check-plan": "plan"} {
		var out, diagnostics bytes.Buffer
		code := run([]string{"documents", command, "--change", "!"}, &out, &diagnostics)
		var report struct{ Stage string }
		if code != 1 || json.Unmarshal(out.Bytes(), &report) != nil || report.Stage != stage {
			t.Fatalf("%s: code %d, stdout %s, stderr %s", stage, code, &out, &diagnostics)
		}
	}
}

func TestSpecOperations(t *testing.T) {
	operations := []string{"ask", "check", "decide", "finish", "open", "progress", "read", "report", "review", "start"}
	var out, diagnostics bytes.Buffer
	want := "Usage: sdd skill spec <" + strings.Join(operations, "|") + ">\n"
	if code := run([]string{"skill", "spec", "--help"}, &out, &diagnostics); code != 0 || out.String() != want {
		t.Fatalf("help: %d, stdout %s, stderr %s", code, &out, &diagnostics)
	}
	for _, name := range append(operations, "review start", "review finish") {
		out.Reset()
		diagnostics.Reset()
		code := run(strings.Fields("skill spec "+name+" --help"), &out, &diagnostics)
		stdin := name != "check" && name != "open" && name != "read"
		if code != 0 || !strings.Contains(out.String(), "sdd skill spec "+name) || strings.Contains(out.String(), "< request.json") != stdin {
			t.Errorf("%s: %d, stdout %s, stderr %s", name, code, &out, &diagnostics)
		}
	}
}

func TestLegacyApplyHelpMatchesDispatch(t *testing.T) {
	var out, diagnostics bytes.Buffer
	if code := run([]string{"skill", "apply", "help"}, &out, &diagnostics); code != 2 || out.Len() != 0 {
		t.Fatalf("unexpected legacy route under skill: %d, %s", code, &out)
	}
	diagnostics.Reset()
	if code := run([]string{"legacy", "apply", "help"}, &out, &diagnostics); code != 0 {
		t.Fatalf("help: %d, %s", code, &diagnostics)
	}
	var catalogue struct {
		Result struct {
			Operations []string
			Usage      string
		}
	}
	if err := json.Unmarshal(out.Bytes(), &catalogue); err != nil || len(catalogue.Result.Operations) == 0 ||
		!strings.HasPrefix(catalogue.Result.Usage, "sdd legacy apply help ") {
		t.Fatalf("invalid catalogue: %s", &out)
	}
	for _, name := range catalogue.Result.Operations {
		out.Reset()
		diagnostics.Reset()
		code := run([]string{"legacy", "apply", name, "--help"}, &out, &diagnostics)
		if code != 0 || !strings.Contains(out.String(), "sdd legacy apply "+name) {
			t.Errorf("%s: %d, stdout %s, stderr %s", name, code, &out, &diagnostics)
		}
	}
}
