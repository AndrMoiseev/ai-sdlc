package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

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
