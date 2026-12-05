package architect

import (
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/childprocess"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/gradle"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/mise"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/modules"
)

// Each invocation has its own provider outputs; only a successful run supplies reports.
func collectReports(root string, config, policy record) (record, map[string][]byte, error) {
	if err := ValidateCollectionScope(config, root); err != nil {
		return nil, nil, err
	}
	sources, err := inventory(config, root)
	if err != nil {
		return nil, nil, err
	}
	var kotlin []string
	for _, path := range keys(sources) {
		if sources[path]["language"] == ".kt" {
			kotlin = append(kotlin, path)
		}
	}
	if len(kotlin) == 0 {
		return nil, nil, fmt.Errorf("no production Kotlin sources in collection scope")
	}
	runtimePolicy := object(policy["runtime"])
	timeout := time.Duration(numeric(runtimePolicy["command_timeout_seconds"]) * float64(time.Second))
	tools := collectionTools{root: root, timeout: timeout}
	javaHome, err := tools.javaHome()
	if err != nil {
		return nil, nil, err
	}
	runMise := func(args ...string) (string, error) {
		out, err := tools.run("mise", args...)
		return string(out), err
	}
	git, err := mise.GlobalBinary("git", runMise)
	if err != nil {
		return nil, nil, err
	}
	scc, err := mise.GlobalBinary("scc", runMise)
	if err != nil {
		return nil, nil, err
	}
	params := object(object(policy["measurements"])["quality_indicators"])
	history, err := tools.history(git.Path, config, integer(params["history_days"]))
	if err != nil {
		return nil, nil, err
	}
	sizes, err := tools.run(scc.Path, "--by-file", "--format", "json", ".")
	if err != nil {
		return nil, nil, err
	}
	specs := record{
		"history":      record{"format": "git-history", "tool": "git"},
		"sizes":        record{"format": "scc", "tool": "scc"},
		"dependencies": record{"format": "class-csv", "tool": "ArchUnit"},
		"complexity":   record{"format": "detekt-sarif", "tool": "detekt"},
		"kotlin":       record{"format": "kotlin-measurements", "tool": "detekt"},
		"coverage":     record{"format": "jacoco", "tool": "JaCoCo", "complete": true, "test_result": "passed"},
	}
	reports, err := tools.gradleReports(config, kotlin, javaHome, integer(runtimePolicy["stderr_tail_characters"]), specs)
	if err != nil {
		return nil, nil, err
	}
	reports["history"] = history
	reports["sizes"] = sizes
	return specs, reports, nil
}

type collectionTools struct {
	root    string
	timeout time.Duration
}

func (r collectionTools) run(tool string, args ...string) ([]byte, error) {
	return r.runWithEnv(nil, tool, args...)
}

func (r collectionTools) runWithEnv(env []string, tool string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Dir = r.root
	cmd.Env = append(cmd.Environ(), "MISE_AUTO_INSTALL=false", "MISE_EXEC_AUTO_INSTALL=false")
	cmd.Env = append(cmd.Env, env...)
	childprocess.Configure(cmd)
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("%s %s: %w", tool, args[0], ctx.Err())
	}
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w: %s", tool, strings.Join(args, " "), err, processDiagnostic(err))
	}
	return out, nil
}

func (r collectionTools) javaHome() (string, error) {
	// Gradle uses the JDK selected by the project's mise configuration.
	listing, err := r.run("mise", "ls", "--current", "--json")
	if err != nil {
		return "", err
	}
	parsed, err := parseJSONValue(listing)
	if err != nil {
		return "", err
	}
	data, err := r.run("mise", "which", "java")
	if err != nil {
		return "", err
	}
	path := strings.TrimSpace(string(data))
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("mise which java returned a relative path")
	}
	path, err = resolve(path)
	if err != nil {
		return "", err
	}
	for _, versions := range object(parsed) {
		for _, v := range items(versions) {
			entry := object(v)
			source := str(object(entry["source"])["path"])
			base := str(entry["install_path"])
			if source == "" || base == "" || entry["active"] != true || entry["installed"] != true {
				continue
			}
			configPath, err := resolve(joinPath(r.root, source))
			if err != nil {
				return "", err
			}
			if within(configPath, r.root) {
				dir, err := resolve(base)
				if err != nil {
					return "", err
				}
				if within(path, dir) {
					return filepath.Dir(filepath.Dir(path)), nil
				}
			}
		}
	}
	return "", fmt.Errorf("java must be supplied by a project-configured mise tool")
}

func (r collectionTools) history(git string, config record, days int) ([]byte, error) {
	shallow, err := r.run(git, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(shallow)) != "false" {
		return nil, fmt.Errorf("full Git history required")
	}
	until := todayUTC()
	since := until.AddDate(0, 0, -days)
	// The Windows mise git.cmd wrapper expands percent signs in command arguments.
	log, err := r.runWithEnv([]string{"SDD_GIT_HISTORY_FORMAT=tformat:%x00%H%x00%cs"}, git,
		"--config-env=pretty.sdd-history=SDD_GIT_HISTORY_FORMAT", "log", "--first-parent", "--no-merges",
		"--find-renames", "--numstat", "-z", "--format=sdd-history",
		"--since="+since.Format(time.DateOnly)+"T00:00:00Z", "--until="+until.Format(time.DateOnly)+"T23:59:59Z")
	if err != nil {
		return nil, err
	}
	return historyReport(log, config, since, until)
}

func (r collectionTools) gradleReports(config record, kotlin []string, javaHome string, tailLength int, specs record) (map[string][]byte, error) {
	work, err := os.MkdirTemp("", "sdd-metrics-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	for _, name := range []string{"metrics.init.gradle", "detekt-plugins.json", "detekt-measurements-1.jar", "detekt-measurements-2.jar"} {
		raw, err := assets.ReadFile("assets/" + name)
		if err != nil {
			return nil, err
		}
		if err = os.WriteFile(filepath.Join(work, name), raw, 0600); err != nil {
			return nil, err
		}
	}
	if err = saveJSONTo(filepath.Join(work, "scope.json"), config); err != nil {
		return nil, err
	}
	if err = os.WriteFile(filepath.Join(work, "sources.txt"), []byte(strings.Join(kotlin, "\n")), 0600); err != nil {
		return nil, err
	}
	collector, err := modules.CollectorPath()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()
	cmd := gradle.Command(ctx, r.root, filepath.Join(work, "metrics.init.gradle"), ":sddCollectMetrics")
	cmd.Env = append(cmd.Environ(), "JAVA_HOME="+javaHome, "SDD_METRICS_DIR="+work, "SDD_METRICS_ROOT="+r.root, "SDD_METRICS_COLLECTOR="+collector)
	cmd.WaitDelay = 2 * time.Second
	tail := gradle.LogTail{Limit: min(tailLength, math.MaxInt/utf8.UTFMax) * utf8.UTFMax}
	cmd.Stdout, cmd.Stderr = &tail, &tail
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("Gradle metrics: %w", ctx.Err())
		}
		log := []rune(tail.String())
		return nil, fmt.Errorf("Gradle metrics: %w\n%s", err, string(log[max(0, len(log)-tailLength):]))
	}
	reports := map[string][]byte{}
	for _, name := range []string{"dependencies", "kotlin", "complexity", "coverage"} {
		file := name + artifactExtensions[str(object(specs[name])["format"])]
		reports[name], err = os.ReadFile(filepath.Join(work, file))
		if err != nil {
			return nil, fmt.Errorf("missing %s report: %w", name, err)
		}
	}
	reports["dependencies"], err = modules.DependencyReport(reports["dependencies"])
	return reports, err
}

func processDiagnostic(err error) string {
	if e, ok := err.(*exec.ExitError); ok {
		return strings.TrimSpace(string(e.Stderr))
	}
	return ""
}
