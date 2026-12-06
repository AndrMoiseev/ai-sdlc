package setup

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func checkSystemTool(binary string) object {
	evidence := object{}
	row := object{"id": binary, "title": binary, "scope": "system", "required": true, "status": "failed", "evidence": evidence}
	// Search distribution binary directories independently of mise shims and the user's PATH.
	path, err := exec.LookPath("/usr/bin/" + binary)
	if err != nil {
		path, err = exec.LookPath("/usr/sbin/" + binary)
	}
	if err == nil {
		var result processResult
		result, err = runProcess(os.TempDir(), 10*time.Second, nil, []string{path, "--version"})
		output := strings.TrimSpace(result.stdout)
		if err == nil && result.code == 0 && output != "" {
			row["status"], evidence["output"], evidence["executable"] = "satisfied", output, path
			return row
		}
		if err == nil {
			err = fmt.Errorf("%s --version (exit %d): %s", path, result.code, result.stderr)
		}
	}
	evidence["error"] = err.Error()
	evidence["remedy"] = "Install Docker Engine and its runtime dependencies with the distribution package manager"
	return row
}

func checkDockerCLI(row object, execute miseExecute) {
	evidence := asObject(row["evidence"])
	if execute == nil {
		row["status"], evidence["error"] = "unverified", "Verify mise on PATH first"
		return
	}
	command := []string{"mise", "exec", "--", "docker", "--version"}
	evidence["command"] = command
	output, err := execute(command)
	switch {
	case err != nil:
		row["status"], evidence["error"] = "failed", commandMessage(err)
	case strings.TrimSpace(output) == "":
		row["status"], evidence["error"] = "failed", "mise exec -- docker --version returned no output"
	default:
		row["status"], evidence["docker_cli"] = "satisfied", strings.TrimSpace(output)
	}
}
