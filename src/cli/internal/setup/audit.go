package setup

import (
	_ "embed"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/mise"
)

//go:embed assets/required-tools.json
var requiredTools []byte

func audit(args arguments) (object, error) {
	project, err := projectDirectory(".", "Expected an existing project directory")
	if err != nil {
		return nil, err
	}
	jvm := args.has("jvm")
	if !jvm && (args.has("archunit") || args.has("junit") || args.has("jacoco-module") || args.has("jacoco")) {
		return nil, errors.New("JUnit, JaCoCo and ArchUnit observations require a JVM build")
	}
	if !jvm && args.has("build-root") {
		return nil, errors.New("--build-root requires a JVM build")
	}
	build, err := resolveBuild(project, args.value("build-root"))
	if err != nil {
		return nil, err
	}
	mise := checkMise(project)
	requirements := []object{mise}
	requirements = append(requirements, checkRequiredTools(project, miseReader(project, mise))...)
	if jvm && !slices.ContainsFunc(requirements, func(row object) bool { return row["status"] != "satisfied" }) {
		execute := miseReader(build, mise)
		requirements = append(requirements, checkJava(build, project, execute, args.value("jvm")), checkGradle(build, project, execute))
		junit, err := checkDependency("junit6", args["junit"])
		if err != nil {
			return nil, err
		}
		jacoco, err := checkJacoco(repeated(args, "jacoco-module"), args["jacoco"])
		if err != nil {
			return nil, err
		}
		archunit, err := checkDependency("archunit", args["archunit"])
		if err != nil {
			return nil, err
		}
		requirements = append(requirements, junit, jacoco, archunit)
	}
	for _, tool := range []string{"ktlint", "detekt"} {
		for _, observation := range args[tool] {
			scope, status, source := observation[0], observation[1], observation[2]
			if strings.TrimSpace(scope) == "" || !validStatus(status) || strings.TrimSpace(source) == "" {
				return nil, fmt.Errorf("Provide %s scope, satisfied/failed/unverified status and evidence", tool)
			}
			requirements = append(requirements, object{"id": tool, "scope": scope, "required": true,
				"title": "Project " + tool + " integration", "status": status, "evidence": object{"observation": source}})
		}
	}
	system, machine := platform()
	var buildRoot any
	if jvm {
		buildRoot = build
	}
	return object{"project_root": project, "build_root": buildRoot, "checked_at": time.Now().UTC().Format("2006-01-02T15:04:05.000000+00:00"),
		"system": system, "machine": machine, "requirements": requirements,
		"compliant": !slices.ContainsFunc(requirements, func(row object) bool { return row["status"] != "satisfied" })}, nil
}

func platform() (string, string) {
	system := runtime.GOOS
	system = strings.ToUpper(system[:1]) + system[1:]
	machine := runtime.GOARCH
	switch machine {
	case "amd64":
		machine = "x86_64"
	case "arm64":
		if runtime.GOOS != "darwin" {
			machine = "aarch64"
		}
	case "386":
		machine = "i686"
	}
	return system, machine
}

func resolveBuild(project, value string) (string, error) {
	if value == "" {
		return project, nil
	}
	build, err := projectDirectory(anchored(project, value), "--build-root must be a JVM build directory inside the project")
	if err != nil {
		return "", err
	}
	if !inside(project, build) {
		return "", errors.New("--build-root must be a JVM build directory inside the project")
	}
	return build, nil
}

func jvmStep(args arguments) (object, error) {
	project, err := projectDirectory(".", "Expected an existing project directory")
	if err != nil {
		return nil, err
	}
	build, err := resolveBuild(project, args.value("build-root"))
	if err != nil {
		return nil, err
	}
	switch step := args.value("step"); step {
	case "junit6", "archunit":
		return checkDependency(step, args["observation"])
	case "jacoco":
		return checkJacoco(repeated(args, "jacoco-module"), args["jacoco"])
	case "jdk":
		return checkJava(build, project, miseReader(build, checkMise(build)), args.value("jdk")), nil
	default:
		return checkGradle(build, project, miseReader(build, checkMise(build))), nil
	}
}

func checkRequiredTools(project string, execute miseExecute) []object {
	order := fieldOrder{}
	value, _ := decodeJSON(requiredTools, order)
	requests := asObject(value)
	var tools mise.ProjectTools
	var listErr error
	if execute != nil {
		tools, listErr = mise.ListProjectTools(project, execute.run)
	}
	requirements := []object{}
	for _, binary := range order[""] {
		tool := asObject(requests[binary])
		if platforms := stringsIn(tool["os"]); len(platforms) > 0 && !slices.Contains(platforms, runtime.GOOS) {
			continue
		}
		versionArg := asString(tool["version_arg"])
		if versionArg == "" {
			versionArg = "--version"
		}
		switch tool["scope"] {
		case "system":
			requirements = append(requirements, checkSystemTool(binary))
		case "global":
			requirements = append(requirements, checkGlobalTool(binary, asString(tool["request"]), versionArg, execute))
		case "project":
			row := checkProjectTool(project, binary, tool, versionArg, execute, tools, listErr)
			requirements = append(requirements, row)
		}
	}
	checkToolUpdates(requirements, execute)
	return requirements
}

var exactVersion = regexp.MustCompile(`^\d+\.\d+\.\d+(?:[-+][\w.-]+)?$`)

func reportsVersion(output, version string) bool {
	match, _ := regexp.MatchString(`(?:^|[^\p{L}\p{N}_.+-])v?`+regexp.QuoteMeta(version)+`(?:$|[^\p{L}\p{N}_.+-])`, output)
	return match
}

func checkProjectTool(project, binary string, tool object, versionArg string, execute miseExecute, tools mise.ProjectTools, listErr error) object {
	request := asString(tool["request"])
	evidence := object{}
	row := object{"id": binary, "scope": "project", "title": "Project " + binary + " installed through mise", "required": true,
		"tool_request": request, "status": "unverified", "version": nil, "evidence": evidence}
	if execute == nil {
		evidence["error"] = "Verify mise on PATH first"
		return row
	}
	if listErr != nil {
		evidence["error"] = commandMessage(listErr)
		return row
	}
	managed, err := tools.Binary(binary)
	if err != nil {
		// A missing binary has no "which" result. Use the declaration only
		// to suggest a repair, never as evidence of a working installation.
		provider, _, _ := strings.Cut(request, "@")
		requested, requestErr := tools.RequestedVersion(provider)
		if requestErr != nil {
			evidence["error"] = commandMessage(requestErr)
			return row
		}
		managed = mise.Binary{Provider: provider, RequestedVersion: requested}
	}
	checkProjectVersion(row, project, managed, tool["pin"] == true, versionArg, execute, err)
	return row
}

func checkProjectVersion(row object, project string, managed mise.Binary, pin bool, versionArg string, execute miseExecute, lookupErr error) {
	evidence := asObject(row["evidence"])
	row["status"] = "failed"
	requested := managed.RequestedVersion
	row["requested_version"] = optionalText(requested)
	if pin {
		if !exactVersion.MatchString(requested) && exactVersion.MatchString(managed.Version) {
			row["suggested_request"] = managed.Version
			row["use_command"] = []string{"mise", "use", "--path", project, "--pin", managed.Provider + "@" + managed.Version}
		}
	} else if requested != "latest" {
		row["suggested_request"] = "latest"
		row["use_command"] = []string{"mise", "use", "--path", project, "--fuzzy", managed.Provider + "@latest"}
	}
	if lookupErr != nil {
		evidence["error"] = commandMessage(lookupErr)
		if requested == "latest" && !pin || pin && exactVersion.MatchString(requested) {
			row["install_command"] = []string{"mise", "install", managed.Provider}
		}
		return
	}
	row["version"] = managed.Version
	evidence["provider"], evidence["executable"] = managed.Provider, managed.Path
	output, err := execute([]string{"mise", "exec", "--", managed.Path, versionArg})
	output = strings.TrimSpace(output)
	evidence["output"] = output
	switch {
	case err != nil:
		evidence["error"] = commandMessage(err)
	case output == "":
		evidence["error"] = fmt.Sprintf("%s %s returned no output", row["id"], versionArg)
	case !reportsVersion(output, managed.Version):
		evidence["error"] = fmt.Sprintf("%s %s did not confirm mise version %s", row["id"], versionArg, managed.Version)
	case pin && (!exactVersion.MatchString(requested) || requested != managed.Version):
		evidence["error"] = "Pin the exact project version and verify the active version"
	case !pin && requested != "latest":
		evidence["error"] = "Request latest in the project mise configuration"
	default:
		row["status"] = "satisfied"
	}
}

func checkGlobalTool(binary, request, versionArg string, execute miseExecute) object {
	evidence := object{}
	row := object{"id": binary, "required": true, "scope": "global", "title": binary + " installed through global mise",
		"tool_request": request, "use_command": []string{"mise", "use", "--global", request},
		"status": "failed", "version": nil, "evidence": evidence}
	if execute == nil {
		row["status"] = "unverified"
		evidence["error"] = "Verify mise on PATH first"
		return row
	}
	managed, err := mise.GlobalBinary(binary, execute.run)
	if err != nil {
		evidence["error"] = err.Error()
		return row
	}
	evidence["executable"], evidence["provider"] = managed.Path, managed.Provider
	argv := []string{managed.Path, versionArg}
	process, err := runProcess(os.TempDir(), 10*time.Second, nil, argv)
	switch {
	case err != nil:
		evidence["error"] = err.Error()
	case process.code != 0:
		evidence["error"] = commandMessage(commandExit{argv, process})
	case strings.TrimSpace(process.stdout) == "":
		evidence["error"] = binary + " " + versionArg + " returned no output"
	default:
		output := strings.TrimSpace(process.stdout)
		evidence["output"] = output
		row["version"] = managed.Version
		row["status"] = "satisfied"
	}
	return row
}

// Ask mise once per scope after checking installation for the full catalog.
func checkToolUpdates(rows []object, execute miseExecute) {
	for _, scope := range []string{"global", "project"} {
		flag := "--global"
		if scope == "project" {
			flag = "--no-global"
		}
		args := []string{"mise", "outdated", flag, "--bump", "--json"}
		selected := map[string]object{}
		for _, row := range rows {
			if row["scope"] == scope && row["status"] == "satisfied" {
				provider := asString(asObject(row["evidence"])["provider"])
				selected[provider] = row
				args = append(args, provider)
			}
		}
		if len(selected) == 0 {
			continue
		}
		raw, err := execute(args)
		var updates map[string]struct{ Current, Latest, Requested, Bump string }
		if err == nil {
			err = json.Unmarshal([]byte(raw), &updates)
			if err == nil && updates == nil {
				err = errors.New("expected an object from mise outdated")
			}
		}
		for provider, row := range selected {
			if err != nil {
				row["release_error"] = commandMessage(err)
				continue
			}
			if update, ok := updates[provider]; ok {
				if update.Current != row["version"] || update.Latest == "" {
					row["release_error"] = "mise outdated did not confirm the checked installation"
					continue
				}
				row["suggested_version"] = update.Latest
				if scope == "project" {
					if row["requested_version"] != "latest" {
						row["suggested_request"] = update.Latest
					}
				} else if update.Bump != "" {
					row["requested_version"], row["suggested_request"] = update.Requested, update.Bump
				}
			}
		}
	}
}

var jdkVersion = regexp.MustCompile(`^(?:[A-Za-z][A-Za-z0-9-]*-)?\d+(?:u\d+)?(?:[._+-][A-Za-z0-9]+)*$`)
var vendorPrefix = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]*?-(\d)`)

func checkJava(build, project string, execute miseExecute, requested string) object {
	evidence := object{}
	row := object{"id": "java", "required": true, "title": "Project JDK installed through mise",
		"requested_version": optionalText(requested), "version": nil, "status": "failed", "evidence": evidence}
	if !jdkVersion.MatchString(requested) {
		evidence["error"] = "Identify the JDK version from project sources"
		return row
	}
	row["use_command"] = []string{"mise", "use", "--path", build, "java@" + requested}
	if execute == nil {
		evidence["error"] = "Verify mise on PATH first"
		return row
	}
	if err := checkBinary(execute, project, "java", "java", "javac"); err != nil {
		evidence["error"] = commandMessage(err)
		return row
	}
	for _, binary := range []string{"java", "javac"} {
		output, err := execute([]string{"mise", "which", binary, "--version"})
		if err != nil {
			evidence["error"] = commandMessage(err)
			return row
		}
		evidence[binary] = strings.TrimSpace(output)
	}
	version := asString(evidence["java"])
	row["version"] = version
	observed := version
	if requested[0] >= '0' && requested[0] <= '9' {
		observed = vendorPrefix.ReplaceAllString(observed, "$1")
	}
	match, _ := regexp.MatchString("^"+regexp.QuoteMeta(requested)+`(?:$|[._+-]|u\d)`, observed)
	if evidence["javac"] == version && match {
		row["status"] = "satisfied"
	} else {
		evidence["error"] = "The active Java runtime and compiler must match the project JDK"
	}
	return row
}

func validStatus(value string) bool {
	return value == "satisfied" || value == "failed" || value == "unverified"
}

func checkJacoco(modules []string, observations [][]string) (object, error) {
	expected := sortedUnique(modules)
	if len(expected) != len(modules) || slices.ContainsFunc(expected, func(module string) bool { return strings.TrimSpace(module) == "" }) {
		return nil, errors.New("Provide distinct nonempty --jacoco-module paths from the build")
	}
	observed := object{}
	failed, satisfied := false, true
	for _, observation := range observations {
		module, status, source := observation[0], observation[1], observation[2]
		if !slices.Contains(expected, module) || observed[module] != nil {
			return nil, fmt.Errorf("Unexpected or repeated JaCoCo module: %s", module)
		}
		if !validStatus(status) || strings.TrimSpace(source) == "" {
			return nil, fmt.Errorf("Provide a JaCoCo check status and evidence for %s", module)
		}
		observed[module] = object{"status": status, "source": source}
		failed = failed || status == "failed"
		satisfied = satisfied && status == "satisfied"
	}
	missing := []string{}
	for _, module := range expected {
		if observed[module] == nil {
			missing = append(missing, module)
		}
	}
	status := "unverified"
	if failed {
		status = "failed"
	} else if len(missing) == 0 && len(observed) > 0 && satisfied {
		status = "satisfied"
	}
	return object{"id": "jacoco", "required": true, "title": "JaCoCo coverage of all JVM modules",
		"status": status, "evidence": object{"observations": observed, "missing_modules": missing}}, nil
}

const archunitMetadata = "https://repo.maven.apache.org/maven2/com/tngtech/archunit/archunit/maven-metadata.xml"

var junitVersion = regexp.MustCompile(`^6\.\d+\.\d+(?:[-+][\w.-]+)?$`)
var archunitVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

func checkDependency(step string, observations [][]string) (object, error) {
	id, name, title := "junit", "JUnit", "JVM tests use JUnit Jupiter 6"
	if step == "archunit" {
		id, name, title = "archunit", "ArchUnit", "Latest stable ArchUnit test dependency"
	}
	dependencies := []object{}
	for _, observation := range observations {
		version, source := observation[0], observation[1]
		if strings.TrimSpace(version) == "" || strings.TrimSpace(source) == "" {
			return nil, fmt.Errorf("Provide the observed %s version or 'missing', and its evidence", name)
		}
		dependencies = append(dependencies, object{"version": version, "source": source})
	}
	evidence := object{"dependencies": dependencies}
	result := object{"id": id, "required": true, "title": title, "status": "unverified", "evidence": evidence}
	matches := junitVersion.MatchString
	if step == "archunit" {
		evidence["release_source"], result["latest_stable"] = archunitMetadata, nil
		latest, err := latestArchunit()
		if err != nil {
			evidence["release_error"] = err.Error()
			if slices.ContainsFunc(dependencies, func(row object) bool { return row["version"] == "missing" }) {
				result["status"] = "failed"
			}
			return result, nil
		}
		result["latest_stable"] = latest
		matches = func(version string) bool { return version == latest }
	}
	if len(dependencies) > 0 {
		result["status"] = "satisfied"
	}
	for _, dependency := range dependencies {
		version := asString(dependency["version"])
		if version == "unverified" {
			result["status"] = "unverified"
		} else if !matches(version) {
			result["status"] = "failed"
			break
		}
	}
	return result, nil
}

func releaseMetadata(url string) ([]byte, error) {
	client := http.Client{Timeout: 5 * time.Second}
	response, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode >= 400 {
		status := strings.TrimPrefix(response.Status, strconv.Itoa(response.StatusCode)+" ")
		return nil, fmt.Errorf("HTTP Error %d: %s", response.StatusCode, status)
	}
	return io.ReadAll(io.LimitReader(response.Body, 4<<20))
}

func latestArchunit() (string, error) {
	raw, err := releaseMetadata(archunitMetadata)
	if err != nil {
		return "", err
	}
	var metadata struct {
		Group    string   `xml:"groupId"`
		Artifact string   `xml:"artifactId"`
		Versions []string `xml:"versioning>versions>version"`
	}
	if err := xml.Unmarshal(raw, &metadata); err != nil {
		return "", err
	}
	if metadata.Group != "com.tngtech.archunit" || metadata.Artifact != "archunit" {
		return "", errors.New("Unexpected ArchUnit Maven metadata")
	}
	latest := ""
	for _, version := range metadata.Versions {
		if archunitVersion.MatchString(version) && (latest == "" || compareVersions(version, latest) > 0) {
			latest = version
		}
	}
	if latest == "" {
		return "", errors.New("No stable ArchUnit version found in Maven Central")
	}
	return latest, nil
}

func compareVersions(left, right string) int {
	parts := func(version string) []int {
		values := []int{}
		for _, text := range strings.Split(version, ".") {
			value, _ := strconv.Atoi(text)
			values = append(values, value)
		}
		for len(values) > 1 && values[len(values)-1] == 0 {
			values = values[:len(values)-1]
		}
		return values
	}
	return slices.Compare(parts(left), parts(right))
}
