//go:build integration

package architect

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Only the Gradle task graph can establish that fresh collection compiles
// the requested production classes without requiring any test or lint tasks.
func TestGradleMetricsCollection(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	binary := os.Getenv("SDD_INTEGRATION_BINARY")
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	jdk := os.Getenv("JAVA_HOME")
	if !filepath.IsAbs(binary) || !filepath.IsAbs(jdk) {
		t.Fatal("set SDD_INTEGRATION_BINARY and JAVA_HOME to absolute paths")
	}
	// Keep the real toolchain, but isolate the user audit directory.
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	for key, dir := range map[string]string{"MISE_CONFIG_DIR": ".config/mise", "MISE_DATA_DIR": ".local/share/mise", "GRADLE_USER_HOME": ".gradle"} {
		if os.Getenv(key) == "" {
			t.Setenv(key, filepath.Join(home, dir))
		}
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("MISE_TRUSTED_CONFIG_PATHS", root)
	put := func(name, body string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0755); err != nil {
			t.Fatal(err)
		}
	}
	run := func(tool string, args ...string) {
		t.Helper()
		cmd := exec.Command(tool, args...)
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", tool, args, err, out)
		}
	}
	for _, file := range []string{"gradlew", "gradle/wrapper/gradle-wrapper.jar", "gradle/wrapper/gradle-wrapper.properties"} {
		data, err := os.ReadFile(filepath.Join("..", "modules", "collector", file))
		if err != nil {
			t.Fatal(err)
		}
		put(file, string(data))
	}
	put("mise.toml", "[tools]\njava='path:"+filepath.ToSlash(jdk)+"'\n'conda:git'='latest'\n")
	put(".gitignore", ".gradle/\nbuild/\nmemory/\n")
	put("modules.yaml", "basePackage: shop\nmodules:\n  orders: {}\n")
	put("settings.gradle", "rootProject.name='shop'\ninclude 'lib'\n")
	put("build.gradle", "plugins { id 'org.jetbrains.kotlin.jvm' version '2.4.21' apply false }\nallprojects { repositories { mavenCentral() } }")
	put("lib/build.gradle", "plugins { id 'org.jetbrains.kotlin.jvm' }\ntest { doFirst { throw new GradleException('Unexpected test execution') } }")
	put("lib/src/main/kotlin/shop/orders/Order.kt", "package shop.orders\nclass Order(val rule: shop.rules.Rule)")
	put("lib/src/main/kotlin/shop/rules/Rule.kt", "package shop.rules\nclass Rule")
	put(".sdd/architect/analysis-policy.json", `{"runtime":{"command_timeout_seconds":180}}`)
	run(git, "init", "-q")
	run(git, "add", ".")
	run(git, "-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "-qm", "initial")
	paths, err := resolveAuditPaths(root, "2026-01-01T00-00-00Z")
	if err != nil {
		t.Fatal(err)
	}
	audit := paths.AuditDir
	put("candidate.json", `{"source_roots":["lib/src/main/kotlin"],"class_directories":["lib/build/classes/kotlin/main"],"package_prefixes":["shop"],"scope":{"gradle_projects":[":lib"]}}`)
	run(binary, "skill", "architect", "configure-collection", "--input", "candidate.json", "--output", audit+"/collection-input.json")
	run(binary, "skill", "architect", "collect-metrics", "--config", audit+"/collection-input.json", "--output", audit)
	var manifest struct {
		Status    string
		Artifacts map[string]struct{ Status, Path string }
	}
	data, err := os.ReadFile(filepath.Join(audit, "collection.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Status != "complete" || len(manifest.Artifacts) != 2 {
		t.Fatalf("incomplete collection: %s", data)
	}
	for _, name := range []string{"dependencies", "history"} {
		artifact := manifest.Artifacts[name]
		report, err := os.ReadFile(filepath.Join(audit, artifact.Path))
		if err != nil || artifact.Status != "complete" || len(report) == 0 {
			t.Fatalf("%s: %s, %v", name, artifact.Status, err)
		}
		if name == "dependencies" && !strings.Contains(string(report), "shop.orders.Order,shop.rules.Rule") {
			t.Fatalf("missing dependency: %s", report)
		}
	}
	for _, name := range []string{"memory", "build", ".gradle", ".kotlin", "lib/build", "lib/.gradle", "lib/.kotlin"} {
		if exists(filepath.Join(root, name)) {
			t.Errorf("audit left %s in the project", name)
		}
	}
	// An existing untracked file looks like any project file to a path check.
	// Use the fixture's real Git index to catch links to a local-only note.
	put("personal-notes.md", "private")
	draft := filepath.Join(audit, "report-draft.md")
	if err := os.WriteFile(draft, []byte("[notes](../../../../personal-notes.md)"), 0600); err != nil {
		t.Fatal(err)
	}
	publish := exec.Command(binary, "skill", "architect", "publish-report", "--report-dir", audit)
	publish.Dir = root
	if out, err := publish.CombinedOutput(); err == nil || !strings.Contains(string(out), "Git index") || exists(filepath.Join(root, "memory")) {
		t.Fatalf("expected rejection before publishing a local-only file link: %s, %v", out, err)
	}
	if err := os.WriteFile(draft, []byte("# [Module boundaries](../../../../modules.yaml)"), 0600); err != nil {
		t.Fatal(err)
	}
	run(binary, "skill", "architect", "publish-report", "--report-dir", audit)
	run(binary, "skill", "architect", "show-project-status", "--collection", audit+"/collection.json")
	if err := filepath.WalkDir(filepath.Join(root, "memory"), func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && path != paths.Report {
			t.Errorf("unexpected audit file in checkout: %s", path)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	status, err := os.ReadFile(filepath.Join(paths.StatusDir, "status.md"))
	if err != nil || !strings.Contains(string(status), "| orders | 0 | 0 | 1 |") || !strings.Contains(string(status), paths.ID+"/report.md") {
		t.Fatalf("unexpected status: %s, %v", status, err)
	}
}
