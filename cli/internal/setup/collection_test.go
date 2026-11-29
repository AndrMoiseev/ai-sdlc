package setup

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/gradle"
)

// Exercise the settings file on a clean checkout: Gradle outputs and external
// tools are absent, and an invalid replacement must leave the saved scope intact.
func TestCollectionSavesScopeBeforeBuild(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	workDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(workDir); err != nil {
			t.Error(err)
		}
	})
	t.Setenv("PATH", t.TempDir())
	if err := os.Mkdir("src", 0755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"modules.yaml": "basePackage: shop\nmodules:\n  orders: {}\n",
		gradle.Wrapper: "",
	} {
		if err := os.WriteFile(name, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	request := filepath.Join(t.TempDir(), "request.json")
	scope := object{
		"source_roots": []string{"src"}, "class_directories": []string{"build/classes"},
		"package_prefixes": []string{"shop"},
		"scope":            object{"gradle_projects": []string{":"}, "test_tasks": []string{":test"}},
	}
	save := func() (object, error) {
		t.Helper()
		if err := os.WriteFile(request, []byte(jsonText(object{"scope": scope}, false, nil)), 0600); err != nil {
			t.Fatal(err)
		}
		return collection(arguments{"request": {{request}}})
	}
	for _, changed := range []bool{true, false} {
		result, err := save()
		if err != nil || !equal(result, object{"scope": scope, "changed": changed}) {
			t.Fatalf("save scope: %v, %v", result, err)
		}
	}
	_, before, settings, _, err := settingsFile(root)
	if err != nil || !equal(asObject(settings["architect"])["collection"], scope) {
		t.Fatal(settings, err)
	}
	scope["source_roots"] = []string{"missing"}
	if _, err := save(); err == nil {
		t.Fatal("accepted a missing source directory")
	}
	_, after, _, _, err := settingsFile(root)
	if err != nil || string(before) != string(after) {
		t.Fatal("invalid request changed settings", err)
	}
}
