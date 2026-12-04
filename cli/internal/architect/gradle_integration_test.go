//go:build integration

package architect

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A real wrapper and CLI are needed to verify that the embedded Detekt adapter loads
// and JaCoCo includes library classes covered by tests in a different Gradle project.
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
	jdk, scc := os.Getenv("JAVA_HOME"), os.Getenv("SDD_TEST_SCC_HOME")
	if !filepath.IsAbs(binary) || !filepath.IsAbs(jdk) || !filepath.IsAbs(scc) {
		t.Fatal("set SDD_INTEGRATION_BINARY, JAVA_HOME and SDD_TEST_SCC_HOME to absolute paths")
	}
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
	for _, file := range []string{"gradlew", "gradlew.bat", "gradle/wrapper/gradle-wrapper.jar", "gradle/wrapper/gradle-wrapper.properties"} {
		data, err := os.ReadFile(filepath.Join("..", "modules", "collector", file))
		if err != nil {
			t.Fatal(err)
		}
		put(file, string(data))
	}
	gitHome := filepath.ToSlash(filepath.Dir(filepath.Dir(git)))
	put("mise.toml", "[tools]\n\"github:git-for-windows/git\"='path:"+gitHome+"'\njava='path:"+filepath.ToSlash(jdk)+"'\n\"github:boyter/scc\"='path:"+filepath.ToSlash(scc)+"'\n")
	put(".gitignore", ".gradle/\nbuild/\nmemory/\n")
	put("modules.yaml", "basePackage: shop\nmodules:\n  orders: {}\n")
	put("settings.gradle", "rootProject.name='shop'\ninclude 'lib','tests'\n")
	put("build.gradle", "plugins { id 'org.jetbrains.kotlin.jvm' version '2.4.21' apply false; id 'dev.detekt' version '2.0.0-alpha.6' }\nallprojects { repositories { mavenCentral() } }")
	put("lib/build.gradle", "plugins { id 'org.jetbrains.kotlin.jvm' }")
	put("lib/src/main/kotlin/shop/orders/Order.kt", "package shop.orders\nclass Order { fun total() = 3 }\nclass Unused { fun value() = 1 }")
	put("tests/build.gradle", "plugins { id 'java'; id 'jacoco' }\njacoco { toolVersion = '0.8.16' }\ndependencies { testImplementation project(':lib'); testImplementation 'junit:junit:4.13.2' }")
	put("tests/src/test/java/shop/OrderTest.java", "package shop; public class OrderTest { @org.junit.Test public void total(){ org.junit.Assert.assertEquals(3,new shop.orders.Order().total()); } }")
	put(".sdd/settings.json", `{"schema_version":1}`)
	put(".sdd/architect/analysis-policy.json", `{"runtime":{"command_timeout_seconds":180}}`)
	put("request.json", `{"scope":{"source_roots":["lib/src/main/kotlin"],"test_roots":["tests/src/test/java"],"class_directories":["lib/build/classes/kotlin/main"],"package_prefixes":["shop"],"scope":{"gradle_projects":[":lib"],"test_tasks":[":tests:test"]}}}`)
	run(git, "init", "-q")
	run(git, "add", ".")
	run(git, "-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "-qm", "initial")
	run(binary, "skill", "setup", "set-collection-scope", "--request", "request.json")
	audit := "memory/tech-debt/audits/2026-01-01T00-00-00Z"
	put(audit+"/collection-input.json", "{}")
	run(binary, "skill", "architect", "collect-metrics", "--config", audit+"/collection-input.json", "--output", audit)
	var manifest struct {
		Status    string
		Artifacts map[string]struct{ Status, Path string }
	}
	data, err := os.ReadFile(filepath.Join(root, audit, "collection.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Status != "complete" || len(manifest.Artifacts) != 6 {
		t.Fatalf("incomplete collection: %s", data)
	}
	for _, name := range []string{"dependencies", "history", "sizes", "complexity", "kotlin", "coverage"} {
		artifact := manifest.Artifacts[name]
		report, err := os.ReadFile(filepath.Join(root, audit, artifact.Path))
		if err != nil || artifact.Status != "complete" || len(report) == 0 {
			t.Fatalf("%s: %s, %v", name, artifact.Status, err)
		}
		if name == "coverage" {
			var coverage struct {
				Classes []struct {
					Name     string `xml:"name,attr"`
					Counters []struct {
						Type    string `xml:"type,attr"`
						Covered int    `xml:"covered,attr"`
					} `xml:"counter"`
				} `xml:"package>class"`
			}
			if err := xml.Unmarshal(report, &coverage); err != nil {
				t.Fatal(err)
			}
			lines := map[string]int{}
			for _, class := range coverage.Classes {
				for _, counter := range class.Counters {
					if counter.Type == "LINE" {
						lines[class.Name] = counter.Covered
					}
				}
			}
			unused, present := lines["shop/orders/Unused"]
			if lines["shop/orders/Order"] == 0 || !present || unused != 0 {
				t.Fatalf("unexpected cross-project line coverage: %v", lines)
			}
		}
	}
}
