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

// Only a real Gradle build can catch a dependency on the Kotlin plugin in a
// Java project, missing class directories in a mixed build, or stale edges
// after a body-only edit. Reuse the same wrapper and checks for both stacks.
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
	run := func(t *testing.T, root string, stack Stack, code int, args ...string) (jvmReport, string) {
		t.Helper()
		cmd := exec.Command(binary, append([]string{"modules", string(stack), "lint", "--format", "json"}, args...)...)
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
	const kotlinBuild = "plugins { id 'org.jetbrains.kotlin.jvm' version '2.4.21' }\nrepositories { mavenCentral() }\n"
	for _, tc := range []struct {
		name  string
		stack Stack
		multi bool
	}{
		{"single Java project", Java, false},
		{"mixed JVM projects", Kotlin, true},
	} {
		name, stack, multi := tc.name, tc.stack, tc.multi
		t.Run(name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), name)
			settings := "rootProject.name = 'shop'\n"
			if os.Getenv("SDD_TEST_GRADLE_OFFLINE") != "" {
				settings += "gradle.startParameter.offline = true\n"
			}
			app, lib := root, root
			properties := "org.gradle.configureondemand=true\n"
			var call, source string
			if multi {
				settings += "include 'app', 'lib'\n"
				properties += "kotlin.compiler.execution.strategy=in-process\norg.gradle.configuration-cache=true\n"
				app, lib = filepath.Join(root, "app"), filepath.Join(root, "lib")
				write(filepath.Join(app, "build.gradle"), kotlinBuild+"dependencies { implementation project(':lib') }\n")
				write(filepath.Join(lib, "build.gradle"), kotlinBuild)
				write(filepath.Join(lib, "src/main/kotlin/shop/catalog/api/PublicType.kt"), "package shop.catalog.api\nclass PublicType { fun number() = 1 }\n")
				call = filepath.Join(app, "src/main/kotlin/shop/sales/Order.kt")
				source = "package shop.sales\nfun order(): Int = shop.catalog.api.PublicType().number()\n"
			} else {
				write(filepath.Join(root, "build.gradle"), "plugins { id 'java' }\n")
				write(filepath.Join(lib, "src/main/java/shop/catalog/api/PublicType.java"), "package shop.catalog.api; public class PublicType { public int number() { return 1; } }")
				call = filepath.Join(app, "src/main/java/shop/sales/Order.java")
				source = "package shop.sales; public class Order { int order() { return new shop.catalog.api.PublicType().number(); } }"
			}
			write(filepath.Join(root, "settings.gradle"), settings)
			write(filepath.Join(root, "gradle.properties"), properties)
			write(filepath.Join(lib, "src/main/java/shop/catalog/hidden/Secret.java"), "package shop.catalog.hidden; public class Secret { public int number() { return 2; } }")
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
			result, _ := run(t, root, stack, 1) // A bad declaration is reported even before a wrapper exists.
			if result.Diagnostics[0].RuleID != "INVALID_DEPENDENCY" {
				t.Fatal(result)
			}
			write(yaml, model+"{}\n")
			result, _ = run(t, root, stack, 0, "--model-only")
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
			result, _ = run(t, root, stack, 1)
			if result.Check != "jvm-dependencies" || len(result.Diagnostics) == 0 ||
				result.Diagnostics[0].RuleID != "MISSING_DEPENDENCY" || result.Diagnostics[0].Location.File != filepath.Base(call) {
				t.Fatal(result)
			}
			if multi && !slices.ContainsFunc(result.Diagnostics, func(d diagnostic) bool {
				return d.RuleID == "MISSING_DEPENDENCY" && d.TargetModule == "java.time" && d.Target == "java.time.LocalDate"
			}) {
				t.Fatalf("missing external dependency: %+v", result)
			}
			write(yaml, model+"{allowedDependencies: ["+allowed+"]}\n")
			// Switching the mixed build from Kotlin to Java lint must reuse the cached JVM facts.
			result, logs := run(t, root, Java, 0)
			if result.Check != "jvm-dependencies" || result.Statistics == nil || result.Statistics.Classes != 3 ||
				!strings.Contains(logs, ":sddCollectModuleDependencies UP-TO-DATE") {
				t.Fatalf("expected reuse of the three compiled classes: %+v\n%s", result, logs)
			}
			write(call, strings.ReplaceAll(source, "api.PublicType", "hidden.Secret"))
			result, _ = run(t, root, stack, 1)
			if result.Diagnostics[0].RuleID != "TARGET_NOT_EXPORTED" || result.Diagnostics[0].Target != "shop.catalog.hidden.Secret" {
				t.Fatal(result)
			}
			if multi {
				result, _ = run(t, root, Java, 0, "--gradle-project", ":lib")
				if result.Statistics.Classes != 2 {
					t.Fatal(result)
				}
				result, _ = run(t, root, stack, 2, "--gradle-project", ":missing")
				if result.Status != "incomplete" || len(result.Diagnostics) != 1 || !strings.Contains(result.Diagnostics[0].Message, ":missing") {
					t.Fatal(result)
				}
			}
		})
	}
}
