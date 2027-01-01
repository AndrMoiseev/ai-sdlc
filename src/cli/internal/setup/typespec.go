package setup

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/mise"
)

const typespecCompiler = "@typespec/compiler"

func typespec(args arguments) (object, error) {
	message := "Select a package directory inside the project"
	project, err := projectDirectory(".", message)
	if err != nil {
		return nil, err
	}
	dir, err := projectDirectory(anchored(project, args.value("package-dir")), message)
	if err != nil {
		return nil, err
	}
	if !inside(project, dir) {
		return nil, errors.New(message)
	}
	result := object{"project_root": project, "package_dir": dir, "package": typespecCompiler, "status": "node_unavailable"}
	installation := checkMise(dir)
	execute := miseReader(dir, installation)
	if execute == nil {
		result["error"] = asObject(installation["evidence"])["error"]
		return result, nil
	}
	err = func() error {
		tools, err := mise.ListProjectTools(project, execute.run)
		if err != nil {
			return err
		}
		node, err := tools.Binary("node")
		if err != nil {
			return err
		}
		runNode := func(args ...string) (string, error) {
			output, err := execute(append([]string{"mise", "exec", "--", node.Path}, args...))
			return strings.TrimSpace(output), err
		}
		version, err := runNode("--version")
		if err != nil {
			return err
		}
		if !exactVersion.MatchString(node.RequestedVersion) || node.RequestedVersion != node.Version || !reportsVersion(version, node.Version) {
			return errors.New("Node.js must report the exact version pinned in project mise")
		}
		result["node_version"], result["status"] = version, "unverified"
		installed, pnp := "", false
		for current := dir; ; current = filepath.Dir(current) {
			manifest := filepath.Join(current, "package.json")
			if isFile(manifest) && result["declaration"] == nil {
				value, err := readJSON(manifest)
				if err != nil {
					return err
				}
				for _, section := range []string{"devDependencies", "dependencies", "optionalDependencies", "peerDependencies"} {
					if observed, ok := asObject(asObject(value)[section])[typespecCompiler]; ok {
						result["declaration"] = object{"manifest": manifest, "section": section, "version": observed}
						break
					}
				}
			}
			if local := filepath.Join(current, "node_modules", "@typespec", "compiler", "package.json"); installed == "" && isFile(local) {
				installed = local
			}
			pnp = pnp || isFile(filepath.Join(current, ".pnp.cjs")) || isFile(filepath.Join(current, ".pnp.js"))
			if current == project || current == filepath.Dir(current) {
				break
			}
		}
		if pnp {
			result["status"] = "check_with_yarn"
			return nil
		}
		if installed == "" {
			result["status"] = "missing"
			if result["declaration"] != nil {
				result["status"] = "restore"
			}
			return nil
		}
		metadata, err := readJSON(installed)
		if err != nil {
			return err
		}
		if asObject(metadata)["name"] != typespecCompiler {
			return errors.New("Unexpected package in the local TypeSpec compiler directory")
		}
		bin := asObject(asObject(metadata)["bin"])
		if _, ok := bin["tsp"]; !ok {
			return errors.New("'tsp'")
		}
		cliPath := anchored(filepath.Dir(installed), asString(bin["tsp"]))
		cli, err := filepath.EvalSymlinks(cliPath)
		if err != nil {
			if _, statErr := os.Stat(cliPath); statErr != nil {
				return fileError(statErr)
			}
			return fileError(err)
		}
		if !inside(resolve(filepath.Dir(installed)), cli) {
			return errors.New("The tsp entry point is outside its installed package")
		}
		version, ok := asObject(metadata)["version"].(string)
		if !ok {
			return errors.New("'version'")
		}
		result["package_version"] = version
		output, err := runNode(cli, "--version")
		if err != nil {
			return err
		}
		if !reportsVersion(output, version) {
			return errors.New("Local tsp --version did not confirm the installed package version")
		}
		result["status"], result["version"] = "undeclared", version
		if result["declaration"] != nil {
			result["status"] = "installed"
		}
		return nil
	}()
	if err != nil {
		result["error"] = commandMessage(err)
	}
	return result, nil
}
