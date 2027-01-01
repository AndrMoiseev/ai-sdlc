//go:build integration

package modules

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Only the real interpreter can verify that the embedded collector parses the
// application's syntax, ignores local stdlib lookalikes, and reports the same
// file and line across the JSON boundary. Keep policy combinations in MapFS.
func TestPythonModuleLint(t *testing.T) {
	root := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("modules.yaml", `sourceRoot: src
basePackage: shop
exclude: ["**/generated/**"]
modules:
  orders: {allowedDependencies: [catalog]}
  catalog: {exports: [".", api]}
`)
	ctx := context.Background()
	if r, code := Python.lint(ctx, root, true, nil, io.Discard); code != 0 || r.Check != "declaration" || r.Statistics != nil {
		t.Fatalf("model-only requires sources: %+v", r)
	}
	write("ast.py", "raise RuntimeError('loaded application code')\n")
	write("src/shop/catalog/__init__.py", "from .api import Product\n__all__ = ['Product']\n")
	write("src/shop/catalog/api.py", "from . import _private\n")
	write("src/shop/catalog/_private.py", "from shop.orders import service\n")
	write("src/shop/catalog/generated/client.py", "this would not parse (\n")
	write("src/shop/orders/service.py", `raise RuntimeError("must never run")
from typing import TYPE_CHECKING
from importlib import import_module as load
import importlib as il
if TYPE_CHECKING:
    import shop.catalog._private as types
from ..catalog import Product, Another, api
from ..catalog.api import *
def process():
    try:
        from ..catalog.generated import client
    except ImportError:
        __import__("shop.catalog._private")
il.import_module("..catalog._private", __package__)
load(name="shop.catalog._private")
load(chosen_at_runtime)
__import__(name)
`)
	result, code := Python.lint(ctx, root, false, nil, io.Discard)
	if code != 1 || result.Check != "python-imports" || result.Status != "violations" ||
		result.Statistics != (pythonStatistics{Files: 4, ExcludedFiles: 1, Dependencies: 11}) {
		t.Fatalf("unexpected result: %+v", result)
	}
	var lines []int
	for _, issue := range result.Diagnostics {
		if issue.Evidence == "" {
			t.Fatal(issue)
		}
		lines = append(lines, issue.Location.Line)
	}
	if !slices.Equal(lines, []int{1, 1, 6, 6, 11, 13, 14, 15}) ||
		result.Diagnostics[0].RuleID != "MISSING_DEPENDENCY" || result.Diagnostics[1].RuleID != "EXPORT_TO_INTERNAL" ||
		result.Diagnostics[2].RuleID != "CYCLIC_DEPENDENCY" || len(result.Diagnostics[2].Related) != 1 ||
		result.Diagnostics[4].Target != "shop.catalog.generated.client" {
		t.Fatalf("unexpected imports at %v: %+v", lines, result.Diagnostics)
	}
	for _, warning := range result.Warnings {
		if warning.RuleID != "DYNAMIC_IMPORT" || warning.Location.File != "src/shop/orders/service.py" {
			t.Fatal(warning)
		}
	}
	if len(result.Warnings) != 2 || result.Warnings[0].Location.Line != 16 || result.Warnings[1].Location.Line != 17 {
		t.Fatalf("unexpected dynamic imports: %+v", result.Warnings)
	}
}
