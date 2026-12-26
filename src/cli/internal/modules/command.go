package modules

import (
	"cmp"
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

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/formats"
)

type report struct {
	Status      string       `json:"status"`
	Check       string       `json:"check"`
	Statistics  *statistics  `json:"statistics,omitempty"`
	Diagnostics []diagnostic `json:"diagnostics"`
}

const kotlinUsage = "Usage: sdd lint kotlin-modules [--instructions] [--model-only] [--gradle-project :path ...] [--format text|json]"

func Run(command string, args []string, stdout, stderr io.Writer) int {
	goLint := command == "go-modules"
	usage, reference := kotlinUsage, formats.ModuleDeclaration
	if goLint {
		usage = "Usage: sdd lint go-modules [--instructions] [--model-only] [--format text|json]"
		reference = formats.GoModuleDeclaration
	}
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(stdout, usage)
		fmt.Fprintln(stdout, "Use --instructions to read the module rules and modules.yaml format.")
		return 0
	}
	flags := flag.NewFlagSet("sdd lint "+command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprintln(flags.Output(), usage); flags.PrintDefaults() }
	instructions := flags.Bool("instructions", false, "print the module rules and modules.yaml format and exit")
	only := flags.Bool("model-only", false, "validate modules.yaml without building the application")
	format := flags.String("format", "text", "text or json")
	projects := []string{}
	if !goLint {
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
	if flags.NArg() != 0 || (*format != "text" && *format != "json") {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if *instructions {
		if _, err := io.WriteString(stdout, reference); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		return 0
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	result, code := lint(ctx, ".", goLint, *only, projects, stderr)
	if err := writeReport(stdout, *format, result); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return code
}

func lint(ctx context.Context, root string, goLint, modelOnly bool, projects []string, logs io.Writer) (report, int) {
	check := "jvm-dependencies"
	if goLint {
		check = "go-imports"
	}
	if modelOnly {
		check = "declaration"
	}
	result := report{Status: "passed", Check: check, Diagnostics: []diagnostic{}}
	incomplete := func(id string, err error) (report, int) {
		result.Status = "incomplete"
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
	d, issues := parseDeclaration(raw)
	if d != nil && d.IsGo() != goLint && (len(issues) == 0 || goLint) {
		issues = []diagnostic{{RuleID: "STACK_MISMATCH", Location: &d.root.at, Message: "Для stack: go используйте sdd lint go-modules, для декларации с basePackage используйте sdd lint kotlin-modules."}}
	}
	if len(issues) == 0 && goLint {
		if err := d.loadGoModule(abs); err != nil {
			return incomplete("GO_MODULE", err)
		}
		if !modelOnly {
			packages, err := collectGo(ctx, abs, logs)
			if err != nil {
				return incomplete("GO_COLLECTION", err)
			}
			var stats goStatistics
			issues, stats, err = d.checkGo(abs, packages)
			if err != nil {
				return incomplete("GO_FACTS", err)
			}
			result.Statistics = &statistics{goStats: &stats}
		}
	} else if len(issues) == 0 && !modelOnly {
		facts, err := collect(ctx, abs, projects, sortedModuleNames(d.external), logs)
		if err != nil {
			return incomplete("JVM_COLLECTION", err)
		}
		defer facts.Close()
		var stats statistics
		issues, stats, err = d.checkFacts(facts)
		if err != nil {
			return incomplete("JVM_FACTS", err)
		}
		result.Statistics = &stats
	}
	if len(issues) > 0 {
		result.Status = "violations"
		slices.SortStableFunc(issues, func(a, b diagnostic) int {
			return cmp.Or(
				cmp.Compare(a.Location.File, b.Location.File),
				cmp.Compare(a.Location.Line, b.Location.Line),
				cmp.Compare(a.Location.Column, b.Location.Column),
				cmp.Compare(a.Source, b.Source),
				cmp.Compare(a.Target, b.Target),
				cmp.Compare(a.RuleID, b.RuleID),
			)
		})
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
	if stats := result.Statistics; stats != nil {
		if g := stats.goStats; g != nil {
			fmt.Fprintf(&text, "Проверено пакетов Go: %d (вне декларации: %d), прямых импортов: %d, нарушений: %d.\n", g.Packages, g.UncoveredPackages, g.Dependencies, len(result.Diagnostics))
		} else {
			fmt.Fprintf(&text, "Проверено JVM-классов: %d (вне декларации: %d), прямых ссылок: %d, нарушений: %d.\n",
				stats.Classes, stats.UncoveredClasses, stats.Dependencies, len(result.Diagnostics))
		}
	} else if result.Status == "passed" {
		fmt.Fprintln(&text, "modules.yaml прошёл проверку.")
	}
	_, err := io.WriteString(out, text.String())
	return err
}
