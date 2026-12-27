package modules

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
)

type report struct {
	Status      string         `json:"status"`
	Check       string         `json:"check"`
	Statistics  lintStatistics `json:"statistics,omitempty"`
	Diagnostics []diagnostic   `json:"diagnostics"`
	Warnings    []diagnostic   `json:"warnings,omitempty"`
}

type lintStatistics interface {
	summary() string
}

func (s jvmStatistics) summary() string {
	return fmt.Sprintf("Проверено JVM-классов: %d (вне декларации: %d), прямых ссылок: %d", s.Classes, s.UncoveredClasses, s.Dependencies)
}

func (s goStatistics) summary() string {
	return fmt.Sprintf("Проверено пакетов Go: %d (вне декларации: %d), прямых импортов: %d", s.Packages, s.UncoveredPackages, s.Dependencies)
}

func (s pythonStatistics) summary() string {
	return fmt.Sprintf("Проверено файлов Python: %d (вне декларации: %d), исключено: %d, прямых импортов: %d", s.Files, s.UncoveredFiles, s.ExcludedFiles, s.Dependencies)
}

func (stack Stack) RunLint(_ string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sdd modules "+string(stack)+" lint", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintf(flags.Output(), "Usage: %s [options]\n", flags.Name())
		flags.PrintDefaults()
		fmt.Fprintf(flags.Output(), "Use sdd modules %s --instructions for the module rules and modules.yaml format.\n", stack)
	}
	file := flags.String("file", "modules.yaml", "path to modules.yaml")
	only := flags.Bool("model-only", false, "validate modules.yaml without collecting code dependencies")
	format := flags.String("format", "text", "text or json")
	projects := []string{}
	if stack == Kotlin {
		flags.Func("gradle-project", "select a JVM Gradle project by its full path (repeatable)", func(s string) error {
			if !strings.HasPrefix(s, ":") {
				return fmt.Errorf("ожидается полный путь Gradle, например :sales")
			}
			projects = append(projects, s)
			return nil
		})
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || filepath.Base(*file) != "modules.yaml" || (*format != "text" && *format != "json") {
		flags.Usage()
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	result, code := stack.lint(ctx, filepath.Dir(*file), *only, projects, stderr)
	if err := writeReport(stdout, *format, result); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return code
}

func (stack Stack) lint(ctx context.Context, root string, modelOnly bool, projects []string, logs io.Writer) (report, int) {
	check := map[Stack]string{Kotlin: "jvm-dependencies", Go: "go-imports", Python: "python-imports"}[stack]
	if modelOnly {
		check = "declaration"
	}
	result := report{Status: "passed", Check: check, Diagnostics: []diagnostic{}}
	incomplete := func(id string, err error) (report, int) {
		result.Status = "incomplete"
		result.Statistics = nil
		result.Diagnostics = []diagnostic{{RuleID: id, Message: err.Error()}}
		return result, 2
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return incomplete("PROJECT_ROOT", err)
	}
	raw, err := readDeclarationFile(abs)
	if err != nil {
		return incomplete("DECLARATION_READ", err)
	}
	d, issues := stack.parseDeclaration(raw)
	if d != nil {
		result.Warnings = d.Warnings
	}
	if len(issues) == 0 && stack == Go {
		if err := d.loadGoModule(abs); err != nil {
			return incomplete("GO_MODULE", err)
		}
	}
	if len(issues) == 0 && !modelOnly {
		switch stack {
		case Go:
			packages, err := collectGo(ctx, abs, logs)
			if err != nil {
				return incomplete("GO_COLLECTION", err)
			}
			issues, result.Statistics, err = d.checkGo(abs, packages)
			if err != nil {
				return incomplete("GO_FACTS", err)
			}
		case Python:
			var warnings []diagnostic
			issues, warnings, result.Statistics, err = d.checkPython(ctx, abs)
			if err != nil {
				return incomplete("PYTHON_COLLECTION", err)
			}
			result.Warnings = append(result.Warnings, warnings...)
		case Kotlin:
			facts, err := collect(ctx, abs, projects, sortedModuleNames(d.external), logs)
			if err != nil {
				return incomplete("JVM_COLLECTION", err)
			}
			defer facts.Close()
			issues, result.Statistics, err = d.checkFacts(facts)
			if err != nil {
				return incomplete("JVM_FACTS", err)
			}
		}
	}
	if len(issues) > 0 {
		result.Status = "violations"
		slices.SortStableFunc(issues, compareDiagnostics)
		result.Diagnostics = issues
		return result, 1
	}
	return result, 0
}

func (p location) String() string {
	s := p.File
	if p.Line > 0 {
		s += fmt.Sprintf(":%d", p.Line)
		if p.Column > 0 {
			s += fmt.Sprintf(":%d", p.Column)
		}
	}
	if p.Pointer != "" {
		s += " #" + p.Pointer
	}
	return s
}

func writeReport(out io.Writer, format string, result report) error {
	if format == "json" {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(result)
	}
	var text strings.Builder
	for _, w := range result.Warnings {
		fmt.Fprintf(&text, "Предупреждение [%s] %s\n%s\n", w.RuleID, w.Location, w.Message)
	}
	for _, d := range result.Diagnostics {
		fmt.Fprintf(&text, "[%s]", d.RuleID)
		if d.Location != nil {
			fmt.Fprintf(&text, " %s", d.Location.String())
		}
		fmt.Fprintf(&text, "\n%s\n", d.Message)
		if d.Source != "" {
			fmt.Fprintf(&text, "  %s → %s\n  %s\n", d.Source, d.Target, d.Evidence)
		}
		for _, related := range d.Related {
			fmt.Fprintf(&text, "  %s\n", related.String())
		}
	}
	if result.Statistics != nil {
		fmt.Fprintf(&text, "%s, нарушений: %d.\n", result.Statistics.summary(), len(result.Diagnostics))
	} else if result.Status == "passed" {
		fmt.Fprintln(&text, "modules.yaml прошёл проверку.")
	}
	_, err := io.WriteString(out, text.String())
	return err
}
