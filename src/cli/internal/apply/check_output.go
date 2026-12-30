package apply

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const checkOutputLimit = 16 << 20

type testReport struct {
	Format  string `json:"format"`
	Compare bool   `json:"compare,omitempty"`
}

// Inherited hook variables could redirect a test's Git operations to the
// primary worktree even while running in an isolated copy.
func withoutGitEnvironment(env []string) []string {
	filtered := make([]string, 0, len(env))
	for _, entry := range env {
		if !strings.HasPrefix(entry, "GIT_") {
			filtered = append(filtered, entry)
		}
	}
	return filtered
}

// Each invocation owns a fresh output directory. Existing reports in the
// checkout (including results of an earlier invocation) are never read.
type reportDirectory struct {
	path string
	info fs.FileInfo
}

func temporaryCheckDir(root, pattern string) (string, error) {
	temp, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(temp) || strings.Contains(temp+"/", "/skills/") || strings.HasPrefix(temp+"/", filepath.Clean(root)+"/") {
		return "", errors.New("use a temporary directory outside the checkout and skill collections")
	}
	return os.MkdirTemp(temp, pattern)
}

func prepareReports(p *exec.Cmd, root string) (reportDirectory, error) {
	dir, err := temporaryCheckDir(root, "sdd-reports-")
	if err != nil {
		return reportDirectory{}, err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		os.RemoveAll(dir)
		return reportDirectory{}, err
	}
	for i := 1; i < len(p.Args); i++ {
		p.Args[i] = strings.ReplaceAll(p.Args[i], "{report_dir}", dir)
	}
	p.Env = append(p.Environ(), "SDD_REPORT_DIR="+dir)
	return reportDirectory{dir, info}, nil
}

func (report testReport) read(ctx context.Context, stdout capture, dir reportDirectory) ([]testResult, error) {
	if report.Format != "junit-xml" {
		if stdout.truncated {
			return nil, errors.New("test report exceeds 16 MiB")
		}
		return parseTestReport(report.Format, stdout.data)
	}
	info, err := os.Lstat(dir.path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || !os.SameFile(dir.info, info) {
		return nil, errors.New("test report directory replaced during check")
	}
	// The directory and its files use the same filesystem clock. Some
	// reporters preserve only whole seconds when writing a new file.
	return readJUnitReports(ctx, os.DirFS(dir.path), dir.info.ModTime().Truncate(time.Second))
}

func readJUnitReports(ctx context.Context, files fs.FS, start time.Time) ([]testResult, error) {
	remaining := int64(checkOutputLimit)
	seen := map[testKey]bool{}
	var tests []testResult
	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("symlink in test reports: %s", path)
		}
		if entry.IsDir() || filepath.Ext(path) != ".xml" {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.ModTime().Before(start) {
			return fmt.Errorf("expected a fresh, regular test report: %s", path)
		}
		if info.Size() > remaining {
			return errors.New("test reports exceed 16 MiB")
		}
		f, err := files.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, info.Size()+1))
		if err != nil {
			return err
		}
		if int64(len(data)) != info.Size() {
			return fmt.Errorf("test report changed while reading: %s", path)
		}
		remaining -= info.Size()
		rows, err := parseTestReport("junit-xml", data)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		for _, row := range rows {
			key := testKey{row.Suite, row.Test}
			if seen[key] {
				return fmt.Errorf("ambiguous test in multiple reports: %s/%s", row.Suite, row.Test)
			}
			seen[key] = true
		}
		tests = append(tests, rows...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(tests) == 0 {
		return nil, errors.New("no JUnit test results in SDD_REPORT_DIR")
	}
	return tests, nil
}

// A failed test can be evidence in a mutation experiment. Keep valid outcomes
// separate from a missing or malformed report, even when the command failed.
func (r *commandResult) recordTests(tests []testResult, err error) error {
	if err != nil || len(tests) == 0 {
		r.ReportError = "empty test report"
		if err != nil {
			r.ReportError = err.Error()
			if len(r.ReportError) > 512 {
				r.ReportError = r.ReportError[:512]
			}
		}
		return errors.New(r.ReportError)
	}
	r.Tests = tests
	passed := false
	for _, row := range tests {
		switch row.Outcome {
		case "passed":
			passed = true
		case "skipped":
		default:
			return fmt.Errorf("test %s/%s: %s", row.Suite, row.Test, row.Outcome)
		}
	}
	if !passed {
		return errors.New("no test passed")
	}
	return nil
}
