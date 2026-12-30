package modules

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/childprocess"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/gradle"
)

// TestSelection lists the tests worth running after a change and the Gradle
// --tests patterns that select them.
type TestSelection struct {
	BasePackage string   `json:"basePackage"`
	Source      string   `json:"source"`
	Full        bool     `json:"full"`       // The diff touches files outside module code: run the whole suite.
	Changed     []string `json:"changed"`    // Top-level module names.
	Dependents  []string `json:"dependents"` // Transitive, without the changed modules.
	Unowned     []string `json:"unowned"`    // Package segments under the base without a module.
	Unmatched   []string `json:"unmatched"`  // Changed files under a source root, outside module code.
	Patterns    []string `json:"patterns"`
	Skipped     []string `json:"skipped"` // Selected packages without matching test classes.
}

// A top-level module owns the package tree of one --tests pattern.
func (d *Declaration) topLevel(m *module) *module {
	for ; m != nil && m.parent != nil && m.parent != d.root; m = m.parent {
	}
	return m
}

// RootNames lists the names of top-level modules for diagnostics.
func (d *Declaration) RootNames() []string {
	names := make([]string, 0, len(d.root.children))
	for _, child := range d.root.children {
		names = append(names, child.fullName)
	}
	slices.Sort(names)
	return names
}

func (d *Declaration) moduleByName() map[string]*module {
	names := make(map[string]*module, len(d.packages)+len(d.external))
	var visit func(*module)
	visit = func(m *module) {
		names[m.fullName] = m
		for _, child := range m.children {
			visit(child)
		}
	}
	for _, child := range d.root.children {
		visit(child)
	}
	return names
}

// reverseTopLevelGrants inverts resolved permissions to top-level granularity:
// the result maps a module to the top-level modules that declared access to it.
func (d *Declaration) reverseTopLevelGrants() map[*module][]*module {
	reverse := make(map[*module][]*module)
	seen := make(map[*module]map[*module]bool)
	var visit func(*module)
	visit = func(m *module) {
		for target := range m.grants {
			from, to := d.topLevel(m), d.topLevel(target)
			if from == nil || to == nil || from == to {
				continue
			}
			if seen[to] == nil {
				seen[to] = make(map[*module]bool)
			}
			if !seen[to][from] {
				seen[to][from] = true
				reverse[to] = append(reverse[to], from)
			}
		}
		for _, child := range m.children {
			visit(child)
		}
	}
	for _, child := range d.root.children {
		visit(child)
	}
	return reverse
}

// subtreeHasShared reports whether the module tree contains a shared module.
func subtreeHasShared(m *module) bool {
	if m.kind == shared {
		return true
	}
	for _, child := range m.children {
		if subtreeHasShared(child) {
			return true
		}
	}
	return false
}

// hasNonShared reports whether the module tree contains a consumer of shared
// APIs. Kind is inherited by submodules unless overridden per module.
func (d *Declaration) hasNonShared(m *module) bool {
	if m.kind != shared {
		return true
	}
	for _, child := range m.children {
		if d.hasNonShared(child) {
			return true
		}
	}
	return false
}

var sourceMarkers = []string{"src/main/kotlin/", "src/test/kotlin/", "src/main/java/", "src/test/java/"}

// sourcePackage extracts the JVM package of a source file path, or reports false
// for paths outside source roots.
func sourcePackage(path string) (string, bool) {
	path = strings.ReplaceAll(path, "\\", "/")
	for _, marker := range sourceMarkers {
		if idx := strings.Index(path, marker); idx >= 0 {
			rest := path[idx+len(marker):]
			last := strings.LastIndexByte(rest, '/')
			if last < 0 {
				return "", false // A file directly in the source root.
			}
			return strings.ReplaceAll(rest[:last], "/", "."), true
		}
	}
	return "", false
}

// SelectTests maps named modules and changed files to the tests that cover
// them. Dependents are added transitively from allowedDependencies unless
// dependents is false. hasTests filters patterns without matching test
// classes. The second result lists unknown module names.
func (d *Declaration) SelectTests(source string, named, paths []string, dependents bool, hasTests func(pkg string) bool) (TestSelection, []string) {
	selection := TestSelection{BasePackage: d.base, Source: source,
		Changed: []string{}, Dependents: []string{}, Unowned: []string{}, Unmatched: []string{}, Patterns: []string{}, Skipped: []string{}}
	byName := d.moduleByName()
	changed := make(map[*module]bool)
	exact := make(map[*module]bool)
	var unknown []string
	for _, name := range named {
		m := byName[name]
		if m == nil {
			unknown = append(unknown, name)
			continue
		}
		changed[d.topLevel(m)] = true
		exact[m] = true
	}
	unowned := make(map[string]bool)
	unmatched := make(map[string]bool)
	for _, path := range paths {
		pkg, ok := sourcePackage(path)
		if !ok || pkg == d.base || !containsPackage(d.base, pkg) {
			// A file under a source root that no module owns — for example a
			// resource configuration — stays outside the selection. Report it
			// instead of failing silently: the caller decides whether to run
			// the full suite.
			if normalized := strings.ReplaceAll(path, "\\", "/"); strings.Contains(normalized, "/src/") {
				unmatched[normalized] = true
			}
			continue
		}
		if owner := packageOwner(d.packages, pkg); owner != nil {
			changed[d.topLevel(owner)] = true
			exact[owner] = true
			continue
		}
		segment, _, _ := strings.Cut(strings.TrimPrefix(pkg, d.base+"."), ".")
		if segment != "" {
			unowned[segment] = true
		}
	}
	if len(unknown) > 0 {
		return selection, unknown
	}

	dependent := make(map[*module]bool)
	if dependents {
		// Transitive dependents follow declared permissions only. When a
		// shared module changes, or a whole top level with one is named, the
		// selection fans out to every non-shared module: access to the
		// exported API of a shared module needs no declaration.
		reverse := d.reverseTopLevelGrants()
		queue := make([]*module, 0, len(changed))
		for m := range changed {
			queue = append(queue, m)
		}
		for len(queue) > 0 {
			current := queue[len(queue)-1]
			queue = queue[:len(queue)-1]
			for _, from := range reverse[current] {
				if !changed[from] && !dependent[from] {
					dependent[from] = true
					queue = append(queue, from)
				}
			}
		}
		fanOut := false
		for m := range exact {
			if m.kind == shared || (m.parent == d.root && subtreeHasShared(m)) {
				fanOut = true
				break
			}
		}
		if fanOut {
			for _, recipient := range d.root.children {
				if !recipient.external && d.hasNonShared(recipient) && !changed[recipient] && !dependent[recipient] {
					dependent[recipient] = true
				}
			}
		}
	}

	var pattern func(pkg, name string)
	pattern = func(pkg, name string) {
		if hasTests(pkg) {
			selection.Patterns = append(selection.Patterns, pkg+".*")
		} else {
			selection.Skipped = append(selection.Skipped, name)
		}
	}
	selected := make([]*module, 0, len(changed)+len(dependent))
	for m := range changed {
		selected = append(selected, m)
	}
	for m := range dependent {
		selected = append(selected, m)
	}
	slices.SortFunc(selected, func(a, b *module) int { return strings.Compare(a.fullName, b.fullName) })
	for _, m := range selected {
		if changed[m] {
			selection.Changed = append(selection.Changed, m.fullName)
		} else {
			selection.Dependents = append(selection.Dependents, m.fullName)
		}
		pattern(m.pkg, m.fullName)
	}
	segments := make([]string, 0, len(unowned))
	for segment := range unowned {
		segments = append(segments, segment)
	}
	slices.Sort(segments)
	for _, segment := range segments {
		selection.Unowned = append(selection.Unowned, segment)
		pattern(d.base+"."+segment, segment)
	}
	unmatchedPaths := make([]string, 0, len(unmatched))
	for path := range unmatched {
		unmatchedPaths = append(unmatchedPaths, path)
	}
	slices.Sort(unmatchedPaths)
	selection.Unmatched = unmatchedPaths
	// Files outside module code can affect anything — a resource configuration,
	// for example, belongs to no module. The whole suite runs instead of a
	// selection that would look verified without being one.
	if len(unmatchedPaths) > 0 {
		selection.Full = true
		selection.Patterns = []string{}
	}
	return selection, nil
}

const testSelectUsage = "Usage: sdd modules test-select [--file FILE] [--base REF] [--no-dependents] [--extra-tests PATTERN ...] [--task TASK] [--print-command] [--format text|json] [МОДУЛИ...]"

// TestSelectCommand implements `sdd modules test-select`.
func TestSelectCommand(_ string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(stdout, testSelectUsage)
		fmt.Fprintln(stdout, "Without arguments the changed modules come from git diff against --base (default: origin/master, origin/main, master, main, HEAD) plus untracked files.")
		fmt.Fprintln(stdout, "Dependents of every changed module are added transitively from allowedDependencies unless --no-dependents is set.")
		fmt.Fprintln(stdout, "A changed shared module selects every non-shared module: access to its exported API is automatic.")
		fmt.Fprintln(stdout, "--extra-tests adds patterns beyond modules, for example an architecture guard test package.")
		fmt.Fprintln(stdout, "With --task the Gradle task runs with the selected --tests patterns. --print-command prints the command instead of running it.")
		return 0
	}
	flags := flag.NewFlagSet("sdd modules test-select", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprintln(flags.Output(), testSelectUsage); flags.PrintDefaults() }
	file := flags.String("file", "modules.yaml", "path to modules.yaml")
	base := flags.String("base", "", "git ref compared against the working tree when no module names are given")
	noDependents := flags.Bool("no-dependents", false, "select only the changed modules without their dependents")
	var extraTests []string
	flags.Func("extra-tests", "add a --tests pattern to the selection, for example an architecture guard (repeatable)", func(pattern string) error {
		if pattern == "" {
			return fmt.Errorf("пустой паттерн --extra-tests")
		}
		extraTests = append(extraTests, pattern)
		return nil
	})
	task := flags.String("task", "", "Gradle test task to run with the selected patterns")
	printCommand := flags.Bool("print-command", false, "print the Gradle command instead of running it")
	format := flags.String("format", "text", "text or json")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	names := flags.Args()
	for _, name := range names {
		if strings.HasPrefix(name, "-") {
			fmt.Fprintln(stderr, "Флаги указываются до имён модулей.\n"+testSelectUsage)
			return 2
		}
	}
	if filepath.Base(*file) != "modules.yaml" || (*format != "text" && *format != "json") {
		flags.Usage()
		return 2
	}
	path, err := filepath.Abs(*file)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	root := filepath.Dir(path)
	declaration, _, err := ReadDeclaration(root)
	if err != nil {
		fmt.Fprintln(stderr, "sdd modules test-select:", err)
		return 1
	}

	source := "именованные модули"
	var paths []string
	if len(names) == 0 {
		ref, err := defaultBase(root, *base)
		if err != nil {
			fmt.Fprintln(stderr, "sdd modules test-select:", err)
			return 1
		}
		paths, err = gitChanges(root, ref)
		if err != nil {
			fmt.Fprintln(stderr, "sdd modules test-select:", err)
			return 1
		}
		source = "git diff против " + ref
	}
	testRoots := scanTestRoots(root)
	selection, unknown := declaration.SelectTests(source, names, paths, !*noDependents, func(pkg string) bool {
		return hasTestClasses(testRoots, pkg)
	})
	if len(unknown) > 0 {
		fmt.Fprintf(stderr, "Нет таких модулей в modules.yaml: %s. Верхний уровень: %s.\n",
			strings.Join(unknown, ", "), strings.Join(declaration.RootNames(), ", "))
		return 2
	}
	if selection.Full {
		fmt.Fprintln(stderr, "Внимание: дифф содержит файлы вне кода модулей (например, конфигурацию) — вместо выборки запускается полный прогон.")
	} else {
		// Explicit patterns are the policy of the calling side, not module facts.
		selection.Patterns = append(selection.Patterns, extraTests...)
	}

	if *task != "" {
		wrapper := filepath.Join(root, gradle.Wrapper)
		if _, err := os.Stat(wrapper); err != nil {
			fmt.Fprintf(stderr, "Gradle Wrapper %s отсутствует в %s\n", gradle.Wrapper, root)
			return 2
		}
		if !selection.Full && len(selection.Patterns) == 0 {
			fmt.Fprintf(stdout, "Нет паттернов для запуска задачи %s.\n", *task)
			return 0
		}
		argv := []string{"--console=plain", *task}
		var listed strings.Builder
		if !selection.Full {
			for _, pattern := range selection.Patterns {
				argv = append(argv, "--tests", pattern)
				fmt.Fprintf(&listed, " --tests '%s'", pattern)
			}
		}
		if *printCommand {
			fmt.Fprintf(stdout, "$ ./%s --console=plain %s%s\n", gradle.Wrapper, *task, listed.String())
			return 0
		}
		if *format == "text" {
			if err := selection.writeText(stdout); err != nil {
				fmt.Fprintln(stderr, err)
				return 2
			}
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		cmd := exec.CommandContext(ctx, wrapper, argv...)
		cmd.Dir = root
		childprocess.Configure(cmd)
		tail := gradle.LogTail{Limit: 8192}
		cmd.Stdout = io.MultiWriter(stdout, &tail)
		cmd.Stderr = io.MultiWriter(stderr, &tail)
		runErr := cmd.Run()
		if runErr != nil {
			fmt.Fprintf(stderr, "Gradle не выполнил задачу %s: %v\n", *task, runErr)
			if reason := gradleProblem(tail.String()); reason != "" {
				fmt.Fprintln(stderr, reason)
			}
		}
		if code := cmd.ProcessState.ExitCode(); code >= 0 {
			return code
		}
		return 1
	}

	if *format == "json" {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(selection); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		return 0
	}
	if err := selection.writeText(stdout); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}

func (s TestSelection) writeText(out io.Writer) error {
	var text strings.Builder
	if len(s.Changed) == 0 && len(s.Unowned) == 0 {
		fmt.Fprintf(&text, "Изменений в коде модулей нет (%s).\n", s.Source)
	} else {
		fmt.Fprintf(&text, "изменено (%s): %s\n", s.Source, strings.Join(s.Changed, ", "))
		if len(s.Dependents) > 0 {
			fmt.Fprintf(&text, "+ зависимые: %s\n", strings.Join(s.Dependents, ", "))
		}
		if len(s.Unowned) > 0 {
			fmt.Fprintf(&text, "+ пакеты вне декларации: %s\n", strings.Join(s.Unowned, ", "))
		}
		if len(s.Skipped) > 0 {
			fmt.Fprintf(&text, "без тестов, пропущено: %s\n", strings.Join(s.Skipped, ", "))
		}
	}
	if len(s.Unmatched) > 0 {
		shown := s.Unmatched
		if len(shown) > 8 {
			fmt.Fprintf(&text, "вне кода модулей: %s (+%d ещё)\n", strings.Join(shown[:8], ", "), len(shown)-8)
		} else {
			fmt.Fprintf(&text, "вне кода модулей: %s\n", strings.Join(shown, ", "))
		}
	}
	var listed strings.Builder
	for _, pattern := range s.Patterns {
		fmt.Fprintf(&listed, " --tests '%s'", pattern)
	}
	if listed.Len() > 0 {
		fmt.Fprintf(&text, "gradle --tests:%s\n", listed.String())
	}
	_, err := io.WriteString(out, text.String())
	return err
}

// defaultBase picks the ref for the auto mode: the explicit one, or the first
// present candidate ref in the repository.
func defaultBase(root, explicit string) (string, error) {
	if explicit != "" {
		if err := gitRevExists(root, explicit); err != nil {
			return "", fmt.Errorf("в %s нет ref %s", root, explicit)
		}
		return explicit, nil
	}
	for _, ref := range []string{"origin/master", "origin/main", "master", "main", "HEAD"} {
		if err := gitRevExists(root, ref); err == nil {
			return ref, nil
		}
	}
	return "", fmt.Errorf("в %s не найден базовый ref (origin/master, origin/main, master, main, HEAD); укажите --base", root)
}

func gitRevExists(root, ref string) error {
	return exec.Command("git", "-C", root, "rev-parse", "--verify", "--quiet", ref+"^{commit}").Run()
}

// gitChanges lists tracked files changed against ref plus untracked files.
func gitChanges(root, ref string) ([]string, error) {
	paths, err := gitLines(root, "diff", "--name-only", ref)
	if err != nil {
		return nil, fmt.Errorf("git diff --name-only %s: %w", ref, err)
	}
	untracked, err := gitLines(root, "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return nil, fmt.Errorf("git ls-files --others --exclude-standard: %w", err)
	}
	return append(paths, untracked...), nil
}

func gitLines(root string, arguments ...string) ([]string, error) {
	var out, problem strings.Builder
	cmd := exec.Command("git", append([]string{"-C", root}, arguments...)...)
	cmd.Stdout = &out
	cmd.Stderr = &problem
	if err := cmd.Run(); err != nil {
		return nil, errors.Join(err, errors.New(strings.TrimSpace(problem.String())))
	}
	var lines []string
	for _, line := range strings.Split(out.String(), "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

var skippedDirs = map[string]bool{"build": true, "node_modules": true}

// scanTestRoots finds src/test/kotlin and src/test/java directories.
func scanTestRoots(root string) []string {
	var roots []string
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return nil
		}
		name := entry.Name()
		if path != root && (strings.HasPrefix(name, ".") || skippedDirs[name]) {
			return fs.SkipDir
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if rel == "src/test/kotlin" || rel == "src/test/java" ||
			strings.HasSuffix(rel, "/src/test/kotlin") || strings.HasSuffix(rel, "/src/test/java") {
			roots = append(roots, path)
			return fs.SkipDir
		}
		return nil
	})
	return roots
}

var testSuffixes = []string{"Test.kt", "Tests.kt", "Test.java", "Tests.java"}

// hasTestClasses reports whether the package has test classes in the scanned
// roots. A pattern without tests fails the Gradle task with "No tests found".
func hasTestClasses(roots []string, pkg string) bool {
	dir := filepath.FromSlash(strings.ReplaceAll(pkg, ".", "/"))
	for _, root := range roots {
		base := filepath.Join(root, dir)
		if _, err := os.Stat(base); err != nil {
			continue
		}
		found := false
		_ = filepath.WalkDir(base, func(_ string, entry fs.DirEntry, err error) error {
			if err != nil || found {
				return nil
			}
			if entry.IsDir() {
				return nil
			}
			for _, suffix := range testSuffixes {
				if strings.HasSuffix(entry.Name(), suffix) {
					found = true
					return fs.SkipAll
				}
			}
			return nil
		})
		if found {
			return true
		}
	}
	return false
}
