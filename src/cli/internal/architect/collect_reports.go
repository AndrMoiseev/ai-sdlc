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

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/childprocess"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/gradle"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/mise"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/modules"
)

// Each invocation has its own provider outputs; only a successful run supplies reports.
func collectReports(root, work string, config, policy record, sources map[string]record) (record, map[string][]byte, error) {
	if err := validateCollectionScope(config); err != nil {
		return nil, nil, err
	}
	hasKotlin := false
	for _, source := range sources {
		if source["language"] == ".kt" {
			hasKotlin = true
			break
		}
	}
	if !hasKotlin {
		return nil, nil, fmt.Errorf("no production Kotlin sources in collection scope")
	}
	runtimePolicy := object(policy["runtime"])
	timeout := time.Duration(numeric(runtimePolicy["command_timeout_seconds"]) * float64(time.Second))
	tools := collectionTools{root: root, timeout: timeout}
	javaHome, err := tools.javaHome()
	if err != nil {
		return nil, nil, err
	}
	git, err := tools.git()
	if err != nil {
		return nil, nil, err
	}
	params := object(object(policy["measurements"])["history"])
	until := todayUTC()
	since := until.AddDate(0, 0, -integer(params["history_days"]))
	command := []string{"git", "log", "--first-parent", "--no-merges", "--find-renames", "--name-status", "-z", "--format=tformat:%x00%H%x00%cs",
		"--since=" + since.Format(time.DateOnly) + "T00:00:00Z", "--until=" + until.Format(time.DateOnly) + "T23:59:59Z"}
	history, err := tools.history(git.Path, command[1:], since, until)
	if err != nil {
		return nil, nil, err
	}
	specs := record{
		"history":      record{"format": "git-history", "tool": "git", "version": git.Version, "command": command},
		"dependencies": record{"format": "class-csv", "tool": "ArchUnit", "command": []string{"gradlew", ":sddCollectMetrics"}},
	}
	reports, err := tools.gradleReports(config, javaHome, work, integer(runtimePolicy["stderr_tail_characters"]))
	if err != nil {
		return nil, nil, err
	}
	reports["history"] = history
	return specs, reports, nil
}

type collectionTools struct {
	root    string
	timeout time.Duration
}

func (r collectionTools) run(tool string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Dir = r.root
	cmd.Env = append(cmd.Environ(), "MISE_AUTO_INSTALL=false", "MISE_EXEC_AUTO_INSTALL=false")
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

func (r collectionTools) git() (mise.Binary, error) {
	run := func(args ...string) (string, error) {
		out, err := r.run("mise", args...)
		return string(out), err
	}
	tools, err := mise.ListProjectTools(r.root, run)
	if err != nil {
		return mise.Binary{}, err
	}
	return tools.Binary("git")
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

func (r collectionTools) history(git string, args []string, since, until time.Time) ([]byte, error) {
	shallow, err := r.run(git, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(shallow)) != "false" {
		return nil, fmt.Errorf("full Git history required")
	}
	log, err := r.run(git, args...)
	if err != nil {
		return nil, err
	}
	return historyReport(log, since, until)
}

func (r collectionTools) gradleReports(config record, javaHome, work string, tailLength int) (map[string][]byte, error) {
	script, err := assets.ReadFile("assets/metrics.init.gradle")
	if err != nil {
		return nil, err
	}
	if err = os.WriteFile(filepath.Join(work, "metrics.init.gradle"), script, 0600); err != nil {
		return nil, err
	}
	if err = saveJSONTo(filepath.Join(work, "scope.json"), config); err != nil {
		return nil, err
	}
	collector, err := modules.CollectorPath()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()
	cmd := gradle.Command(ctx, r.root, filepath.Join(work, "metrics.init.gradle"), ":sddCollectMetrics")
	cmd.Args = append(cmd.Args, "--project-cache-dir", filepath.Join(work, "cache"), "-Pkotlin.project.persistent.dir="+filepath.Join(work, "kotlin"))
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
	facts, err := os.ReadFile(filepath.Join(work, "dependencies.csv"))
	if err != nil {
		return nil, fmt.Errorf("missing dependencies report: %w", err)
	}
	dependencies, err := modules.DependencyReport(facts)
	return map[string][]byte{"dependencies": dependencies}, err
}

func processDiagnostic(err error) string {
	if e, ok := err.(*exec.ExitError); ok {
		return strings.TrimSpace(string(e.Stderr))
	}
	return ""
}
