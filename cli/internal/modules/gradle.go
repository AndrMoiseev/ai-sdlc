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
		// Windows may have already opened the copy published by another invocation.
		if existing, readErr := os.ReadFile(path); readErr != nil || !bytes.Equal(existing, data) {
			return "", err
		}
	}
	return path, nil
}

// Gradle streams its full log to stderr. Keep its failure message for JSON consumers too.
type gradleLogTail []byte

func (tail *gradleLogTail) Write(p []byte) (int, error) {
	const limit = 8192
	n := len(p)
	if n >= limit {
		*tail = append((*tail)[:0], p[n-limit:]...)
	} else {
		keep := min(len(*tail), limit-n)
		*tail = append((*tail)[len(*tail)-keep:], p...)
	}
	return n, nil
}

func (tail gradleLogTail) problem() string {
	log := strings.ReplaceAll(string(tail), "\r\n", "\n")
	if _, reason, ok := strings.Cut(log, "* What went wrong:\n"); ok {
		log, _, _ = strings.Cut(reason, "\n\n")
	}
	return strings.TrimSpace(log)
}

func collect(ctx context.Context, root string, projects []string, logs io.Writer) (*os.File, error) {
	wrapper := filepath.Join(root, launcher)
	if st, err := os.Stat(wrapper); err != nil || !st.Mode().IsRegular() {
		return nil, fmt.Errorf("Gradle Wrapper %s отсутствует в %s", launcher, root)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	assets := filepath.Join(cache, "sdd", "modules")
	jar, err := installAsset(assets, "archunit-collector.jar", collectorJar)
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
	// Isolate simultaneous runs of different collectors or scopes in the same checkout.
	key := strings.Join([]string{filepath.Base(filepath.Dir(jar)), filepath.Base(filepath.Dir(script)), string(scope)}, "\n")
	facts := filepath.Join(root, ".gradle", "sdd", "modules", digest([]byte(key)), "dependencies.csv")
	cmd := gradleCommand(ctx, wrapper, script)
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "SDD_MODULES_ROOT="+root, "SDD_MODULES_INIT="+script,
		"SDD_MODULES_COLLECTOR="+jar, "SDD_MODULES_FACTS="+facts, "SDD_MODULES_PROJECTS="+string(scope))
	cmd.WaitDelay = 2 * time.Second
	var tail gradleLogTail
	stream := io.MultiWriter(logs, &tail)
	cmd.Stdout, cmd.Stderr = stream, stream
	if err := cmd.Run(); err != nil {
		if reason := tail.problem(); reason != "" {
			return nil, fmt.Errorf("Gradle не завершил сбор JVM-зависимостей (%w).\n%s", err, reason)
		}
		return nil, fmt.Errorf("Gradle не завершил сбор JVM-зависимостей: %w", err)
	}
	return os.Open(facts)
}
