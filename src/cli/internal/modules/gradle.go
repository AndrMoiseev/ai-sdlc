package modules

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/gradle"
)

// The JAR can be rebuilt from collector/build.gradle. It includes ArchUnit and
// has a classpath independent of the project's test runtime.
//
//go:embed assets/archunit-collector.jar
var collectorJar []byte

//go:embed assets/modules.init.gradle
var initScript []byte

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Content-addressed locations allow different SDD versions and concurrent runs.
// Rename publishes a complete asset even if the process exits halfway through.
func installAsset(dir, name string, data []byte) (string, error) {
	path := filepath.Join(dir, digest(data), name)
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, data) {
		return path, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".install-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(data)
	closeErr := tmp.Close()
	if writeErr != nil {
		return "", writeErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return "", err
	}
	return path, nil
}

func gradleProblem(log string) string {
	log = strings.ReplaceAll(log, "\r\n", "\n")
	if _, reason, ok := strings.Cut(log, "* What went wrong:\n"); ok {
		log, _, _ = strings.Cut(reason, "\n\n")
	}
	return strings.TrimSpace(log)
}

// CollectorPath installs the embedded ArchUnit collector for Gradle-based CLI commands.
func CollectorPath() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return installAsset(filepath.Join(cache, "sdd", "modules"), "archunit-collector.jar", collectorJar)
}

func collect(ctx context.Context, root string, projects, external []string, logs io.Writer) (*os.File, error) {
	wrapper := filepath.Join(root, gradle.Wrapper)
	if st, err := os.Stat(wrapper); err != nil || !st.Mode().IsRegular() {
		return nil, fmt.Errorf("Gradle Wrapper %s отсутствует в %s", gradle.Wrapper, root)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	assets := filepath.Join(cache, "sdd", "modules")
	jar, err := CollectorPath()
	if err != nil {
		return nil, err
	}
	script, err := installAsset(assets, "modules.init.gradle", initScript)
	if err != nil {
		return nil, err
	}
	slices.Sort(projects)
	scope, err := json.Marshal(slices.Compact(projects))
	if err != nil {
		return nil, err
	}
	packages, err := json.Marshal(external)
	if err != nil {
		return nil, err
	}
	// Only the external package names affect collection, not access permissions.
	key := strings.Join([]string{filepath.Base(filepath.Dir(jar)), filepath.Base(filepath.Dir(script)), string(scope), string(packages)}, "\n")
	facts := filepath.Join(root, ".gradle", "sdd", "modules", digest([]byte(key)), "dependencies.csv")
	cmd := gradle.Command(ctx, root, script, ":sddCollectModuleDependencies")
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "SDD_MODULES_ROOT="+root, "SDD_MODULES_INIT="+script,
		"SDD_MODULES_COLLECTOR="+jar, "SDD_MODULES_FACTS="+facts, "SDD_MODULES_PROJECTS="+string(scope),
		"SDD_MODULES_EXTERNAL="+string(packages))
	cmd.WaitDelay = 2 * time.Second
	tail := gradle.LogTail{Limit: 8192}
	stream := io.MultiWriter(logs, &tail)
	cmd.Stdout, cmd.Stderr = stream, stream
	if err := cmd.Run(); err != nil {
		if reason := gradleProblem(tail.String()); reason != "" {
			return nil, fmt.Errorf("Gradle не завершил сбор JVM-зависимостей (%w).\n%s", err, reason)
		}
		return nil, fmt.Errorf("Gradle не завершил сбор JVM-зависимостей: %w", err)
	}
	return os.Open(facts)
}
