package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModulesTestSelect(t *testing.T) {
	var out, diagnostics bytes.Buffer
	if code := run([]string{"modules", "test-select", "--help"}, &out, &diagnostics); code != 0 ||
		!strings.Contains(out.String(), "sdd modules test-select") || !strings.Contains(out.String(), "--task") {
		t.Fatalf("help: %d %s %s", code, &out, &diagnostics)
	}
	out.Reset()
	// Flags must precede module names.
	if code := run([]string{"modules", "test-select", "sales", "--no-dependents"}, &out, &diagnostics); code != 2 ||
		!strings.Contains(diagnostics.String(), "Флаги указываются до имён модулей") {
		t.Fatalf("flag order: %d %s %s", code, &out, &diagnostics)
	}
	out.Reset()
	diagnostics.Reset()
	if code := run([]string{"modules", "test-select", "--file", "other.yaml"}, &out, &diagnostics); code != 2 {
		t.Fatalf("accepted a different file: %d", code)
	}
	out.Reset()
	diagnostics.Reset()

	dir := t.TempDir()
	file := filepath.Join(dir, "modules.yaml")
	declaration := "basePackage: com.shop\nmodules:\n" +
		"  catalog: {exports: [api]}\n" +
		"  sales: {exports: [api], allowedDependencies: [catalog]}\n" +
		"  billing: {exports: [api], allowedDependencies: [sales]}\n"
	if err := os.WriteFile(file, []byte(declaration), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"modules", "test-select", "--file", file, "--format", "json", "sales"}, &out, &diagnostics); code != 0 {
		t.Fatalf("selection: %d %s %s", code, &out, &diagnostics)
	}
	var selection struct {
		Changed    []string
		Dependents []string
	}
	if err := json.Unmarshal(out.Bytes(), &selection); err != nil {
		t.Fatalf("json: %v %s", err, &out)
	}
	if strings.Join(selection.Changed, ",") != "sales" || strings.Join(selection.Dependents, ",") != "billing" {
		t.Fatalf("selection: %+v", selection)
	}

	out.Reset()
	diagnostics.Reset()
	if code := run([]string{"modules", "test-select", "--file", file, "--no-dependents", "sales"}, &out, &diagnostics); code != 0 ||
		!strings.Contains(out.String(), "изменено") || strings.Contains(out.String(), "зависимые") {
		t.Fatalf("no dependents: %d %s %s", code, &out, &diagnostics)
	}

	out.Reset()
	diagnostics.Reset()
	if code := run([]string{"modules", "test-select", "--file", file, "nope"}, &out, &diagnostics); code != 2 ||
		!strings.Contains(diagnostics.String(), "Нет таких модулей") {
		t.Fatalf("unknown: %d %s %s", code, &out, &diagnostics)
	}
}
