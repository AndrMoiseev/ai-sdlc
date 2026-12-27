//go:build integration

package modules

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A mocked importer cannot catch a missing Kotlin output directory or Gradle
// reusing stale edges after a body-only edit. Exercise the packaged CLI and
// the same unmodified wrapper in two independent builds for these risks.
func TestGradleModuleLint(t *testing.T) {
	binary := os.Getenv("SDD_INTEGRATION_BINARY")
	if !filepath.IsAbs(binary) {
		t.Fatal("set SDD_INTEGRATION_BINARY to the absolute path of the built sdd executable")
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	type jvmReport struct {
		report
		Statistics *jvmStatistics `json:"statistics"`
	}
	run := func(root string, code int, args ...string) (jvmReport, string) {
		t.Helper()
		cmd := exec.Command(binary, append([]string{"modules", "kotlin", "lint", "--format", "json"}, args...)...)
		cmd.Dir = root
		var logs, out bytes.Buffer
		cmd.Stderr, cmd.Stdout = &logs, &out
		err := cmd.Run()
		actual := 0
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			actual = exit.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		var result jvmReport
		if json.Unmarshal(out.Bytes(), &result) != nil || actual != code {
			t.Fatalf("expected exit %d, got %d\n%s\n%s", code, actual, out.String(), logs.String())
		}
		return result, logs.String()
	}
	const build = "plugins { id 'org.jetbrains.kotlin.jvm' version '2.4.21' }\nrepositories { mavenCentral() }\n"
	for _, multi := range []bool{false, true} {
		name := "single project"
		if multi {
			name = "multiple projects"
		}
		t.Run(name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), name)
			settings := "rootProject.name = 'shop'\n"
			if os.Getenv("SDD_TEST_GRADLE_OFFLINE") != "" {
				settings += "gradle.startParameter.offline = true\n"
			}
			app, lib := root, root
			if multi {
				settings += "include 'app', 'lib'\n"
				app, lib = filepath.Join(root, "app"), filepath.Join(root, "lib")
				write(filepath.Join(app, "build.gradle"), build+"dependencies { implementation project(':lib') }\n")
				write(filepath.Join(lib, "build.gradle"), build)
			} else {
				write(filepath.Join(root, "build.gradle"), build)
			}
			write(filepath.Join(root, "settings.gradle"), settings)
			properties := "kotlin.compiler.execution.strategy=in-process\norg.gradle.configureondemand=true\n"
			if multi {
				properties += "org.gradle.configuration-cache=true\n"
			}
			write(filepath.Join(root, "gradle.properties"), properties)
			write(filepath.Join(lib, "src/main/kotlin/shop/catalog/api/PublicType.kt"), "package shop.catalog.api\nclass PublicType { fun number() = 1 }\n")
			write(filepath.Join(lib, "src/main/java/shop/catalog/hidden/Secret.java"), "package shop.catalog.hidden; public class Secret { public int number() { return 2; } }")
			call := filepath.Join(app, "src/main/kotlin/shop/sales/Order.kt")
			source := "package shop.sales\nfun order(): Int = shop.catalog.api.PublicType().number()\n"
			model := "basePackage: shop\nmodules:\n  catalog: {exports: [api]}\n  sales: "
			allowed := "catalog"
			if multi {
				// Only the real Gradle task verifies that the embedded collector receives
				// external package names with configuration caching enabled.
				model = "external: {java.time: {kind: service}}\n" + model
				source += "fun today() = java.time.LocalDate.now()\n"
				allowed += ", java.time"
			}
			write(call, source)
			yaml := filepath.Join(root, "modules.yaml")
			write(yaml, model+"{allowedDependencies: [typo]}\n")
			result, _ := run(root, 1) // A bad declaration is reported even before a wrapper exists.
			if result.Diagnostics[0].RuleID != "INVALID_DEPENDENCY" {
				t.Fatal(result)
			}
			write(yaml, model+"{}\n")
			result, _ = run(root, 0, "--model-only")
			if result.Check != "declaration" || result.Status != "passed" || result.Statistics != nil {
				t.Fatal(result)
			}
			for _, file := range []string{"gradlew", "gradle/wrapper/gradle-wrapper.jar", "gradle/wrapper/gradle-wrapper.properties"} {
				data, err := os.ReadFile(filepath.Join("collector", file))
				if err != nil {
					t.Fatal(err)
				}
				target := filepath.Join(root, file)
				if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(target, data, 0755); err != nil {
					t.Fatal(err)
				}
			}
			result, _ = run(root, 1)
			if result.Diagnostics[0].RuleID != "MISSING_DEPENDENCY" || result.Diagnostics[0].Location.File != "Order.kt" {
				t.Fatal(result)
			}
			if multi && !slices.ContainsFunc(result.Diagnostics, func(d diagnostic) bool {
				return d.RuleID == "MISSING_DEPENDENCY" && d.TargetModule == "java.time" && d.Target == "java.time.LocalDate"
			}) {
				t.Fatalf("missing external dependency: %+v", result)
			}
			write(yaml, model+"{allowedDependencies: ["+allowed+"]}\n")
			result, logs := run(root, 0)
			if result.Statistics == nil || result.Statistics.Classes != 3 || !strings.Contains(logs, ":sddCollectModuleDependencies UP-TO-DATE") {
				t.Fatalf("YAML-only change did not reuse the three compiled classes: %+v\n%s", result, logs)
			}
			write(call, strings.ReplaceAll(source, "api.PublicType", "hidden.Secret"))
			result, _ = run(root, 1)
			if result.Diagnostics[0].RuleID != "TARGET_NOT_EXPORTED" || result.Diagnostics[0].Target != "shop.catalog.hidden.Secret" {
				t.Fatal(result)
			}
			if multi {
				result, _ = run(root, 0, "--gradle-project", ":lib")
				if result.Statistics.Classes != 2 {
					t.Fatal(result)
				}
				result, _ = run(root, 2, "--gradle-project", ":missing")
				if result.Status != "incomplete" || len(result.Diagnostics) != 1 || !strings.Contains(result.Diagnostics[0].Message, ":missing") {
					t.Fatal(result)
				}
			}
		})
	}
}
